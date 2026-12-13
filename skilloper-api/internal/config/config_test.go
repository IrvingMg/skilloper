package config

import (
	"strings"
	"testing"
	"time"
)

func TestParseJWTExpiry(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     time.Duration
	}{
		{"default when empty", "", 1 * time.Hour},
		{"valid hours", "48", 48 * time.Hour},
		{"single hour", "1", 1 * time.Hour},
		{"invalid string", "invalid", 1 * time.Hour},
		{"zero fallback", "0", 1 * time.Hour},
		{"negative fallback", "-5", 1 * time.Hour},
		// Duration string formats
		{"duration hours", "2h", 2 * time.Hour},
		{"duration minutes", "30m", 30 * time.Minute},
		{"duration seconds", "60s", 60 * time.Second},
		{"duration combined", "1h30m", 90 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("JWT_EXPIRY", tt.envValue)

			got := parseJWTExpiry()
			if got != tt.want {
				t.Errorf("parseJWTExpiry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseRefreshTokenExpiry(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     time.Duration
	}{
		{"default when empty", "", 168 * time.Hour},
		{"valid hours", "336", 336 * time.Hour},
		{"single hour", "1", 1 * time.Hour},
		{"invalid string", "invalid", 168 * time.Hour},
		{"zero fallback", "0", 168 * time.Hour},
		{"negative fallback", "-5", 168 * time.Hour},
		// Duration string formats
		{"duration hours", "72h", 72 * time.Hour},
		{"duration minutes", "30m", 30 * time.Minute},
		{"duration days as hours", "168h", 168 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("REFRESH_TOKEN_EXPIRY", tt.envValue)

			got := parseRefreshTokenExpiry()
			if got != tt.want {
				t.Errorf("parseRefreshTokenExpiry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseAllowedOrigins(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     []string
	}{
		{
			name:     "default when empty",
			envValue: "",
			want: []string{
				"http://localhost:3000",
				"http://localhost:3001",
				"http://127.0.0.1:3000",
				"http://127.0.0.1:3001",
			},
		},
		{
			name:     "single origin",
			envValue: "https://example.com",
			want:     []string{"https://example.com"},
		},
		{
			name:     "multiple origins",
			envValue: "https://a.com,https://b.com,https://c.com",
			want:     []string{"https://a.com", "https://b.com", "https://c.com"},
		},
		{
			name:     "trims whitespace",
			envValue: " https://a.com , https://b.com ",
			want:     []string{"https://a.com", "https://b.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ALLOWED_ORIGINS", tt.envValue)

			got := parseAllowedOrigins()
			if len(got) != len(tt.want) {
				t.Errorf("parseAllowedOrigins() len = %d, want %d", len(got), len(tt.want))
				return
			}
			for i, origin := range got {
				if origin != tt.want[i] {
					t.Errorf("parseAllowedOrigins()[%d] = %q, want %q", i, origin, tt.want[i])
				}
			}
		})
	}
}

func TestNormalizeDBDriver(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"sqlite", DBDriverSQLite},
		{"SQLITE", DBDriverSQLite},
		{"SQLite", DBDriverSQLite},
		{"sqlite3", DBDriverSQLite},
		{"SQLITE3", DBDriverSQLite},
		{"postgres", DBDriverPostgres},
		{"POSTGRES", DBDriverPostgres},
		{"postgresql", DBDriverPostgres},
		{"PostgreSQL", DBDriverPostgres},
		{"unknown", "unknown"},
		{"MYSQL", "mysql"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeDBDriver(tt.input)
			if got != tt.want {
				t.Errorf("normalizeDBDriver(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTLSConfig_Enabled(t *testing.T) {
	tests := []struct {
		name     string
		certFile string
		keyFile  string
		want     bool
	}{
		{"both set", "/path/to/cert.pem", "/path/to/key.pem", true},
		{"cert only", "/path/to/cert.pem", "", false},
		{"key only", "", "/path/to/key.pem", false},
		{"neither set", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tls := TLSConfig{
				CertFile: tt.certFile,
				KeyFile:  tt.keyFile,
			}
			if got := tls.Enabled(); got != tt.want {
				t.Errorf("TLSConfig.Enabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		envSet       bool
		defaultValue string
		want         string
	}{
		{"returns env value", "custom", true, "default", "custom"},
		{"returns default when not set", "", false, "default", "default"},
		{"returns default when empty", "", true, "default", "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envSet {
				t.Setenv("TEST_VAR", tt.envValue)
			}

			got := getEnv("TEST_VAR", tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		appEnv string
		want   bool
	}{
		{EnvProduction, true},
		{EnvDevelopment, false},
		{"", false},
		{"staging", false},
	}

	for _, tt := range tests {
		t.Run(tt.appEnv, func(t *testing.T) {
			cfg := &Config{DatabaseConfig: DatabaseConfig{AppEnv: tt.appEnv}}
			if got := cfg.IsProduction(); got != tt.want {
				t.Errorf("IsProduction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	tests := []struct {
		appEnv string
		want   bool
	}{
		{EnvDevelopment, true},
		{EnvProduction, false},
		{"", false},
		{"staging", false},
	}

	for _, tt := range tests {
		t.Run(tt.appEnv, func(t *testing.T) {
			cfg := &Config{DatabaseConfig: DatabaseConfig{AppEnv: tt.appEnv}}
			if got := cfg.IsDevelopment(); got != tt.want {
				t.Errorf("IsDevelopment() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_StaticServing(t *testing.T) {
	tests := []struct {
		staticMode string
		want       bool
	}{
		{StaticModeEmbed, true},
		{StaticModeDir, true},
		{StaticModeNone, false},
	}

	for _, tt := range tests {
		t.Run(tt.staticMode, func(t *testing.T) {
			cfg := &Config{StaticMode: tt.staticMode}
			if got := cfg.StaticServing(); got != tt.want {
				t.Errorf("StaticServing() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerationConfigValidate(t *testing.T) {
	cases := map[string]struct {
		cfg     GenerationConfig
		env     map[string]string
		wantErr string
	}{
		"valid":                    {cfg: GenerationConfig{Provider: ProviderAnthropic, APIKey: "k"}},
		"no key":                   {cfg: GenerationConfig{Provider: "gemini"}},
		"unknown provider":         {cfg: GenerationConfig{Provider: "gemini", APIKey: "k"}, wantErr: "GENERATION_PROVIDER"},
		"old key":                  {cfg: GenerationConfig{}, env: map[string]string{"OPENAI_API_KEY": "sk"}, wantErr: "OPENAI_API_KEY was renamed to GENERATION_API_KEY"},
		"removed vars don't block": {cfg: GenerationConfig{}, env: map[string]string{"GENERATION_ENABLED": "true", "GENERATION_MODEL": "gpt"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			err := tc.cfg.validate()
			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestGenerationIsAvailableExactlyWhenAKeyIsSet(t *testing.T) {
	t.Setenv("GENERATION_PROVIDER", "")
	t.Setenv("GENERATION_API_KEY", "")
	t.Setenv("GENERATION_ENABLED", "true")
	cfg := parseGenerationConfig()
	if cfg.Available() || cfg.ProviderName() != "" {
		t.Errorf("no key, no Generation, even with GENERATION_ENABLED=true: %+v", cfg)
	}

	t.Setenv("GENERATION_API_KEY", "sk-test")
	t.Setenv("GENERATION_ENABLED", "")
	cfg = parseGenerationConfig()
	if !cfg.Available() || cfg.Provider != ProviderAnthropic || cfg.ProviderName() != "Anthropic" {
		t.Errorf("a key makes Generation available with the default Provider: %+v", cfg)
	}
}

func TestDefaultModelFollowsTheProvider(t *testing.T) {
	for provider, want := range map[string]string{ProviderOpenAI: "gpt-4.1-mini", ProviderAnthropic: "claude-opus-5-5"} {
		if got := (GenerationConfig{Provider: provider}).DefaultModel(); got != want {
			t.Errorf("%s: expected %s, got %s", provider, want, got)
		}
	}
}

func TestEachRemovedVarStillSetGetsOneWarningWithoutItsValue(t *testing.T) {
	removed := map[string]string{
		"GENERATION_ENABLED":              "true",
		"GENERATION_MODEL":                "secret-model-value",
		"GENERATION_DAILY_QUESTION_QUOTA": "4242",
		"GENERATION_MAX_QUESTIONS":        "17",
		"GENERATION_MAX_NOTES_BYTES":      "99999",
		"GENERATION_MAX_INPUT_BYTES":      "88888",
		"REGISTRATION_MODE":               "open",
		"INVITE_EXPIRY":                   "72h",
	}
	for name := range removed {
		t.Setenv(name, "")
	}
	if got := RemovedVarWarnings(); len(got) != 0 {
		t.Fatalf("nothing set, nothing to warn about: %v", got)
	}

	for name, value := range removed {
		t.Setenv(name, value)
	}
	warnings := RemovedVarWarnings()
	if len(warnings) != len(removed) {
		t.Fatalf("expected %d warnings, got %d: %v", len(removed), len(warnings), warnings)
	}
	for name, value := range removed {
		count := 0
		for _, w := range warnings {
			if strings.Contains(w, name+" ") {
				count++
				if !strings.Contains(w, "Server settings") {
					t.Errorf("the warning should say where the setting lives now: %s", w)
				}
			}
			if strings.Contains(w, value) {
				t.Errorf("warnings never include values, found %q in %s", value, w)
			}
		}
		if count != 1 {
			t.Errorf("expected one warning for %s, got %d", name, count)
		}
	}
}
