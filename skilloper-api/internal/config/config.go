package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	DBDriverSQLite   = "sqlite"
	DBDriverPostgres = "postgres"
)

const (
	EnvProduction  = "production"
	EnvDevelopment = "development"
)

const (
	StaticModeEmbed = "embed"
	StaticModeDir   = "dir"
	StaticModeNone  = "none"
)

const MinJWTSecretLength = 32

const (
	RegistrationInvite = "invite"
	RegistrationOpen   = "open"
	RegistrationClosed = "closed"
)

var DefaultStaticMode = StaticModeEmbed

func init() {
	if os.Getenv("APP_ENV") == EnvDevelopment {
		godotenv.Load()
	}
}

type Config struct {
	DatabaseConfig
	Port               string
	AllowedOrigins     []string
	AllowedMethods     []string
	AllowedHeaders     []string
	JWTSecret          string
	JWTExpiry          time.Duration
	RefreshTokenExpiry time.Duration
	// AdminUsername and AdminPassword create the first Admin; they're ignored once an Admin exists.
	AdminUsername string
	AdminPassword string
	// AdminVarsSet names the Admin vars found in the environment, for the warning to remove them.
	AdminVarsSet     []string
	RateLimit        RateLimitConfig
	Redis            RedisConfig
	TLS              TLSConfig
	StaticMode       string
	StaticDir        string
	Generation       GenerationConfig
	RegistrationMode string
	InviteExpiry     time.Duration
	// TrustedProxies are the proxies whose client-IP headers are believed; none by default.
	TrustedProxies []string
	// ClientIPHeader replaces X-Forwarded-For / X-Real-IP as the header read from trusted proxies.
	ClientIPHeader string
	// LoginMaxFailures is how many failed password checks an IP may make for one username in 15 minutes.
	LoginMaxFailures int
}

const (
	ProviderOpenAI    = "openai"
	ProviderAnthropic = "anthropic"
)

var defaultGenerationModels = map[string]string{
	ProviderOpenAI:    "gpt-4.1-mini",
	ProviderAnthropic: "claude-opus-5-5",
}

var providerNames = map[string]string{
	ProviderOpenAI:    "OpenAI",
	ProviderAnthropic: "Anthropic",
}

type GenerationConfig struct {
	Enabled            bool
	Provider           string
	APIKey             string
	Model              string
	DailyQuestionQuota int
	MaxNotesBytes      int
	MaxInputBytes      int
	MaxQuestions       int
}

// DatabaseConfig is the part of the config needed to open the database, loadable on its own.
type DatabaseConfig struct {
	AppEnv       string
	DBDriver     string
	DatabasePath string
	DatabaseURL  string
	DBPool       DBPoolConfig
}

type DBPoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func (c *Config) StaticServing() bool {
	return c.StaticMode != StaticModeNone
}

type RateLimitConfig struct {
	LoginRate    string
	RegisterRate string
	APIRate      string
}

type RedisConfig struct {
	URL       string
	KeyPrefix string
}

type TLSConfig struct {
	CertFile string
	KeyFile  string
}

func (t TLSConfig) Enabled() bool {
	return t.CertFile != "" && t.KeyFile != ""
}

// IsProduction returns true if running in production environment
func (c *DatabaseConfig) IsProduction() bool {
	return c.AppEnv == EnvProduction
}

// IsDevelopment returns true if running in development environment
func (c *DatabaseConfig) IsDevelopment() bool {
	return c.AppEnv == EnvDevelopment
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	database, err := LoadDatabase()
	if err != nil {
		log.Fatal(err)
	}

	jwtSecret := mustSecret("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("Required environment variable JWT_SECRET (or JWT_SECRET_FILE) is not set")
	}

	cfg := &Config{
		DatabaseConfig:     *database,
		Port:               getEnv("PORT", "8080"),
		AllowedOrigins:     parseAllowedOrigins(),
		AllowedMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		JWTSecret:          jwtSecret,
		JWTExpiry:          parseJWTExpiry(),
		RefreshTokenExpiry: parseRefreshTokenExpiry(),
		AdminUsername:      os.Getenv("ADMIN_USERNAME"),
		AdminPassword:      mustSecret("ADMIN_PASSWORD"),
		AdminVarsSet:       setVars("ADMIN_USERNAME", "ADMIN_PASSWORD", "ADMIN_PASSWORD_FILE"),
		RateLimit:          parseRateLimitConfig(),
		Redis:              parseRedisConfig(),
		TLS:                parseTLSConfig(),
		StaticMode:         getEnv("STATIC_MODE", DefaultStaticMode),
		StaticDir:          getEnv("STATIC_DIR", ""),
		Generation:         parseGenerationConfig(),
		RegistrationMode:   getEnv("REGISTRATION_MODE", RegistrationInvite),
		InviteExpiry:       parseInviteExpiry(),
		TrustedProxies:     parseList(getEnv("TRUSTED_PROXIES", "")),
		ClientIPHeader:     getEnv("CLIENT_IP_HEADER", ""),
		LoginMaxFailures:   getEnvInt("LOGIN_MAX_FAILURES", 5),
	}

	if cfg.StaticMode != StaticModeEmbed && cfg.StaticMode != StaticModeDir && cfg.StaticMode != StaticModeNone {
		log.Fatalf("Invalid STATIC_MODE: %s (must be 'embed', 'dir', or 'none')", cfg.StaticMode)
	}
	if cfg.StaticMode == StaticModeDir && cfg.StaticDir == "" {
		log.Fatal("STATIC_DIR is required when STATIC_MODE=dir")
	}
	for _, removed := range []string{"RATE_LIMIT_ENABLED", "RATE_LIMIT_GRACEFUL_FALLBACK"} {
		if os.Getenv(removed) != "" {
			log.Printf("%s was removed and is ignored: rate limiting is always on (in Redis when REDIS_URL is set, otherwise in memory)", removed)
		}
	}
	if cfg.LoginMaxFailures < 1 {
		log.Fatal("LOGIN_MAX_FAILURES must be at least 1")
	}
	switch cfg.RegistrationMode {
	case RegistrationInvite, RegistrationOpen, RegistrationClosed:
	default:
		log.Fatalf("Invalid REGISTRATION_MODE: %s (must be 'invite', 'open' or 'closed')", cfg.RegistrationMode)
	}
	if err := cfg.Generation.validate(); err != nil {
		log.Fatal(err)
	}
	if len(cfg.JWTSecret) < MinJWTSecretLength {
		log.Fatalf("JWT_SECRET must be at least %d characters long for security", MinJWTSecretLength)
	}

	if cfg.IsProduction() {
		for _, origin := range cfg.AllowedOrigins {
			if origin == "*" {
				log.Fatal("Wildcard CORS origin (*) is not allowed in production")
			}
		}
	}

	return cfg
}

// LoadDatabase loads only the database settings, as the server reads them.
func LoadDatabase() (*DatabaseConfig, error) {
	databaseURL, err := readSecret("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	cfg := &DatabaseConfig{
		AppEnv:       getEnv("APP_ENV", ""),
		DBDriver:     normalizeDBDriver(getEnv("DB_DRIVER", DBDriverSQLite)),
		DatabasePath: getEnv("DATABASE_PATH", "skilloper.db"),
		DatabaseURL:  databaseURL,
		DBPool:       parseDBPoolConfig(),
	}
	if cfg.DBDriver != DBDriverSQLite && cfg.DBDriver != DBDriverPostgres {
		return nil, fmt.Errorf("unsupported DB_DRIVER: %s (must be 'sqlite' or 'postgres')", cfg.DBDriver)
	}
	if cfg.DBDriver == DBDriverPostgres && cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL (or DATABASE_URL_FILE) is required when DB_DRIVER=postgres")
	}
	return cfg, nil
}

// mustSecret is readSecret for config loading, where a bad secret stops the start.
func mustSecret(name string) string {
	value, err := readSecret(name)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

// parseJWTExpiry parses the JWT_EXPIRY environment variable
// Supports formats: "1" (hours), "1h" (hours), "30m" (minutes), "60s" (seconds)
func parseJWTExpiry() time.Duration {
	expiryStr := getEnv("JWT_EXPIRY", "1")

	// Try parsing as duration string first (e.g., "1h", "30m", "60s")
	if d, err := time.ParseDuration(expiryStr); err == nil && d > 0 {
		return d
	}

	// Fall back to integer hours for backwards compatibility
	hours, err := strconv.Atoi(expiryStr)
	if err != nil || hours <= 0 {
		hours = 1
	}
	return time.Duration(hours) * time.Hour
}

// parseRefreshTokenExpiry parses the REFRESH_TOKEN_EXPIRY environment variable
// Supports formats: "168" (hours), "168h" (hours), "30m" (minutes)
func parseRefreshTokenExpiry() time.Duration {
	expiryStr := getEnv("REFRESH_TOKEN_EXPIRY", "168") // 168 hours = 7 days

	// Try parsing as duration string first (e.g., "168h", "30m")
	if d, err := time.ParseDuration(expiryStr); err == nil && d > 0 {
		return d
	}

	// Fall back to integer hours for backwards compatibility
	hours, err := strconv.Atoi(expiryStr)
	if err != nil || hours <= 0 {
		hours = 168
	}
	return time.Duration(hours) * time.Hour
}

// parseList splits a comma-separated value, dropping blanks.
func parseList(value string) []string {
	var items []string
	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

func parseInviteExpiry() time.Duration {
	value := getEnv("INVITE_EXPIRY", "48h")
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		log.Fatalf("Invalid INVITE_EXPIRY: %s (use a duration such as 48h)", value)
	}
	return d
}

// parseAllowedOrigins parses the ALLOWED_ORIGINS environment variable
func parseAllowedOrigins() []string {
	originsStr := getEnv("ALLOWED_ORIGINS", "")

	if originsStr == "" {
		return []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:3001",
		}
	}

	origins := strings.Split(originsStr, ",")
	for i, origin := range origins {
		origins[i] = strings.TrimSpace(origin)
	}

	return origins
}

// normalizeDBDriver normalizes database driver name to handle case and aliases
func normalizeDBDriver(driver string) string {
	switch strings.ToLower(driver) {
	case "postgres", "postgresql":
		return DBDriverPostgres
	case "sqlite", "sqlite3":
		return DBDriverSQLite
	default:
		return strings.ToLower(driver)
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// setVars returns the names among keys that are set and not empty.
func setVars(keys ...string) []string {
	var set []string
	for _, key := range keys {
		if os.Getenv(key) != "" {
			set = append(set, key)
		}
	}
	return set
}

// getEnvBool gets an environment variable as boolean
func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.ToLower(value) == "true" || value == "1"
}

// parseRateLimitConfig parses rate limiting configuration
func parseRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		LoginRate:    getEnv("RATE_LIMIT_LOGIN", "5-M"),
		RegisterRate: getEnv("RATE_LIMIT_REGISTER", "3-M"),
		APIRate:      getEnv("RATE_LIMIT_API", "120-M"),
	}
}

// parseRedisConfig parses Redis configuration
func parseRedisConfig() RedisConfig {
	return RedisConfig{
		URL:       mustSecret("REDIS_URL"),
		KeyPrefix: getEnv("REDIS_KEY_PREFIX", "skilloper"),
	}
}

// parseDBPoolConfig parses database connection pool configuration
func parseDBPoolConfig() DBPoolConfig {
	maxOpenConns := getEnvInt("DB_MAX_OPEN_CONNS", 25)
	maxIdleConns := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	connMaxLifetimeMins := getEnvInt("DB_CONN_MAX_LIFETIME_MINS", 30)
	connMaxIdleTimeMins := getEnvInt("DB_CONN_MAX_IDLE_TIME_MINS", 5)

	return DBPoolConfig{
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnMaxLifetime: time.Duration(connMaxLifetimeMins) * time.Minute,
		ConnMaxIdleTime: time.Duration(connMaxIdleTimeMins) * time.Minute,
	}
}

// getEnvInt gets an environment variable as a non-negative integer with a default value
func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intVal, err := strconv.Atoi(value)
	if err != nil || intVal < 0 {
		return defaultValue
	}
	return intVal
}

// parseTLSConfig parses TLS configuration
func parseTLSConfig() TLSConfig {
	certFile := getEnv("TLS_CERT_FILE", "")
	keyFile := getEnv("TLS_KEY_FILE", "")

	if (certFile != "" && keyFile == "") || (certFile == "" && keyFile != "") {
		log.Fatal("Both TLS_CERT_FILE and TLS_KEY_FILE must be set together, or neither")
	}

	if certFile != "" && keyFile != "" {
		if _, err := os.Stat(certFile); os.IsNotExist(err) {
			log.Fatalf("TLS certificate file not found: %s", certFile)
		}
		if _, err := os.Stat(keyFile); os.IsNotExist(err) {
			log.Fatalf("TLS key file not found: %s", keyFile)
		}
	}

	return TLSConfig{
		CertFile: certFile,
		KeyFile:  keyFile,
	}
}

func parseGenerationConfig() GenerationConfig {
	provider := getEnv("GENERATION_PROVIDER", ProviderAnthropic)
	return GenerationConfig{
		Enabled:            getEnvBool("GENERATION_ENABLED", false),
		Provider:           provider,
		APIKey:             mustSecret("GENERATION_API_KEY"),
		Model:              getEnv("GENERATION_MODEL", defaultGenerationModels[provider]),
		DailyQuestionQuota: getEnvInt("GENERATION_DAILY_QUESTION_QUOTA", 100),
		MaxNotesBytes:      getEnvInt("GENERATION_MAX_NOTES_BYTES", 100*1024),
		MaxInputBytes:      getEnvInt("GENERATION_MAX_INPUT_BYTES", 150*1024),
		MaxQuestions:       getEnvInt("GENERATION_MAX_QUESTIONS", 30),
	}
}

func (g GenerationConfig) validate() error {
	for old, replacement := range map[string]string{"OPENAI_API_KEY": "GENERATION_API_KEY", "OPENAI_MODEL": "GENERATION_MODEL"} {
		if os.Getenv(old) != "" {
			return fmt.Errorf("%s was renamed to %s", old, replacement)
		}
	}
	if !g.Enabled {
		return nil
	}
	if _, ok := providerNames[g.Provider]; !ok {
		return fmt.Errorf("invalid GENERATION_PROVIDER: %s (must be 'openai' or 'anthropic')", g.Provider)
	}
	if g.APIKey == "" {
		return errors.New("GENERATION_API_KEY (or GENERATION_API_KEY_FILE) is required when GENERATION_ENABLED=true")
	}
	return nil
}

// ProviderName is the Provider's display name, or empty when generation is off.
func (g GenerationConfig) ProviderName() string {
	if !g.Enabled {
		return ""
	}
	return providerNames[g.Provider]
}
