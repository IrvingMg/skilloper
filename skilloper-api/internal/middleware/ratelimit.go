package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
	sredis "github.com/ulule/limiter/v3/drivers/store/redis"
	"go.uber.org/zap"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const (
	redisConnectTimeout = 5 * time.Second
	ipRateMultiplier    = 3 // IP-only limits are 3x the per-user limits
	loginFailureWindow  = 15 * time.Minute
)

type RateLimiters struct {
	Login    gin.HandlerFunc
	Register gin.HandlerFunc
	API      gin.HandlerFunc
	// LoginFailures counts failed password checks in the same store.
	LoginFailures *LoginFailures
	redisClient   *redis.Client
}

func (r *RateLimiters) Close() {
	if r.redisClient != nil {
		_ = r.redisClient.Close()
	}
}

// newStore keeps limits in Redis when REDIS_URL is set, refusing to start if it can't be reached,
// and in memory otherwise.
func newStore(redisCfg config.RedisConfig, log *zap.Logger) (limiter.Store, *redis.Client, error) {
	storeOptions := limiter.StoreOptions{Prefix: redisCfg.KeyPrefix, CleanUpInterval: limiter.DefaultCleanUpInterval}
	if redisCfg.URL == "" {
		log.Warn("REDIS_URL not set: rate limits are kept in memory, per instance. Hosts that run several instances need Redis")
		return memory.NewStoreWithOptions(storeOptions), nil, nil
	}

	opt, err := redis.ParseURL(redisCfg.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid REDIS_URL: %w", err)
	}
	client := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), redisConnectTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	store, err := sredis.NewStoreWithOptions(client, storeOptions)
	if err != nil {
		_ = client.Close()
		return nil, nil, fmt.Errorf("failed to create Redis rate limit store: %w", err)
	}
	return store, client, nil
}

func NewRateLimiters(cfg config.RateLimitConfig, redisCfg config.RedisConfig, loginMaxFailures int, log *zap.Logger) (*RateLimiters, error) {
	loginRate, err := limiter.NewRateFromFormatted(cfg.LoginRate)
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_LOGIN %q: %w", cfg.LoginRate, err)
	}
	registerRate, err := limiter.NewRateFromFormatted(cfg.RegisterRate)
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_REGISTER %q: %w", cfg.RegisterRate, err)
	}
	apiRate, err := limiter.NewRateFromFormatted(cfg.APIRate)
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_API %q: %w", cfg.APIRate, err)
	}

	store, client, err := newStore(redisCfg, log)
	if err != nil {
		return nil, err
	}

	limitReachedHandler := func(c *gin.Context) {
		resetTime := c.Writer.Header().Get("X-RateLimit-Reset")
		if resetTime != "" {
			if resetUnix, err := strconv.ParseInt(resetTime, 10, 64); err == nil {
				retryAfter := resetUnix - time.Now().Unix()
				if retryAfter < 1 {
					retryAfter = 1
				}
				c.Header("Retry-After", strconv.FormatInt(retryAfter, 10))
			}
		}
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "Too many requests. Please try again later.",
			"code":  "RATE_LIMIT_EXCEEDED",
		})
	}

	loginLimiter := limiter.New(store, loginRate)
	registerLimiter := limiter.New(store, registerRate)
	apiLimiter := limiter.New(store, apiRate)

	// IP-only limiters (multiplied from per-user limits) to prevent username rotation attacks
	loginIPRate := limiter.Rate{
		Limit:  loginRate.Limit * ipRateMultiplier,
		Period: loginRate.Period,
	}
	registerIPRate := limiter.Rate{
		Limit:  registerRate.Limit * ipRateMultiplier,
		Period: registerRate.Period,
	}
	loginIPLimiter := limiter.New(store, loginIPRate)
	registerIPLimiter := limiter.New(store, registerIPRate)

	loginIPKeyGetter := func(c *gin.Context) string {
		return fmt.Sprintf("login:ip:%s", c.ClientIP())
	}

	loginUserKeyGetter := func(c *gin.Context) string {
		var req struct {
			Username string `json:"username"`
		}
		if err := c.ShouldBindBodyWith(&req, binding.JSON); err == nil && req.Username != "" {
			return fmt.Sprintf("login:user:%s:%s", c.ClientIP(), models.NormalizeUsername(req.Username))
		}
		return fmt.Sprintf("login:ip:%s", c.ClientIP())
	}

	registerIPKeyGetter := func(c *gin.Context) string {
		return fmt.Sprintf("register:ip:%s", c.ClientIP())
	}

	registerUserKeyGetter := func(c *gin.Context) string {
		var req struct {
			Username string `json:"username"`
		}
		if err := c.ShouldBindBodyWith(&req, binding.JSON); err == nil && req.Username != "" {
			return fmt.Sprintf("register:user:%s:%s", c.ClientIP(), models.NormalizeUsername(req.Username))
		}
		return fmt.Sprintf("register:ip:%s", c.ClientIP())
	}

	apiKeyGetter := func(c *gin.Context) string {
		if userID, exists := c.Get(UserIDKey); exists {
			if id, ok := userID.(uint); ok && id > 0 {
				return fmt.Sprintf("api:user:%d", id)
			}
		}
		return fmt.Sprintf("api:%s", c.ClientIP())
	}

	checkLimit := func(c *gin.Context, lim *limiter.Limiter, keyGetter func(*gin.Context) string) bool {
		key := keyGetter(c)
		ctx, err := lim.Get(c, key)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Rate limit check failed",
				"code":  "RATE_LIMIT_ERROR",
			})
			c.Abort()
			return false
		}

		c.Header("X-RateLimit-Limit", strconv.FormatInt(ctx.Limit, 10))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(ctx.Remaining, 10))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(ctx.Reset, 10))

		if ctx.Reached {
			limitReachedHandler(c)
			c.Abort()
			return false
		}
		return true
	}

	loginComposite := func(c *gin.Context) {
		if !checkLimit(c, loginIPLimiter, loginIPKeyGetter) {
			return
		}
		if !checkLimit(c, loginLimiter, loginUserKeyGetter) {
			return
		}
		c.Next()
	}

	registerComposite := func(c *gin.Context) {
		if !checkLimit(c, registerIPLimiter, registerIPKeyGetter) {
			return
		}
		if !checkLimit(c, registerLimiter, registerUserKeyGetter) {
			return
		}
		c.Next()
	}

	log.Info("Rate limiters initialized",
		zap.String("login_rate", cfg.LoginRate),
		zap.String("register_rate", cfg.RegisterRate),
		zap.String("api_rate", cfg.APIRate),
		zap.Int64("ip_multiplier", ipRateMultiplier),
		zap.Int("login_max_failures", loginMaxFailures),
		zap.Bool("redis", client != nil),
	)

	return &RateLimiters{
		Login:    loginComposite,
		Register: registerComposite,
		API:      mgin.NewMiddleware(apiLimiter, mgin.WithLimitReachedHandler(limitReachedHandler), mgin.WithKeyGetter(apiKeyGetter)),
		LoginFailures: &LoginFailures{
			limiter: limiter.New(store, limiter.Rate{Limit: int64(loginMaxFailures), Period: loginFailureWindow}),
		},
		redisClient: client,
	}, nil
}

// LoginFailures counts failed password checks per client IP and username, so that
// guessing blocks only the IP doing it and never locks the account itself.
type LoginFailures struct {
	limiter *limiter.Limiter
}

func loginFailureKey(ip, username string) string {
	return fmt.Sprintf("loginfail:%s:%s", ip, models.NormalizeUsername(username))
}

// Blocked reports whether the IP has reached the failed-login limit for the username in the current window.
func (f *LoginFailures) Blocked(ip, username string) (bool, error) {
	lc, err := f.limiter.Peek(context.Background(), loginFailureKey(ip, username))
	return lc.Remaining <= 0, err
}

func (f *LoginFailures) Record(ip, username string) error {
	_, err := f.limiter.Get(context.Background(), loginFailureKey(ip, username))
	return err
}

func (f *LoginFailures) Clear(ip, username string) error {
	_, err := f.limiter.Reset(context.Background(), loginFailureKey(ip, username))
	return err
}
