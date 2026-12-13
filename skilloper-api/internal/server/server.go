package server

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/generator"
	"github.com/irvingmg/skilloper/skilloper-api/internal/handlers"
	"github.com/irvingmg/skilloper/skilloper-api/internal/middleware"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

const (
	shutdownTimeout   = 5 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 120 * time.Second

	msgNotFound = "Not found"
)

type Server struct {
	config     *config.Config
	db         *gorm.DB
	log        *zap.Logger
	router     *gin.Engine
	httpServer *http.Server
	embeddedFS embed.FS

	quizGenerator generator.QuizGenerator

	rateLimiters      *middleware.RateLimiters
	authService       *services.AuthService
	authHandler       *handlers.AuthHandler
	quizHandler       *handlers.QuizHandler
	collectionHandler *handlers.CollectionHandler
	attemptHandler    *handlers.AttemptHandler
	answerHandler     *handlers.AnswerHandler
	userHandler       *handlers.UserHandler
	generationHandler *handlers.GenerationHandler
	settingsHandler   *handlers.SettingsHandler
	settingsService   *services.SettingsService
	generationService *services.GenerationService
	healthHandler     *handlers.HealthHandler
}

func (s *Server) SetStaticFS(fs embed.FS) {
	s.embeddedFS = fs
}

// SetQuizGenerator overrides the LLM provider built from configuration.
func (s *Server) SetQuizGenerator(g generator.QuizGenerator) {
	s.quizGenerator = g
}

// WaitForGenerations blocks until running Generations finish.
func (s *Server) WaitForGenerations() {
	if s.generationService != nil {
		s.generationService.Wait()
	}
}

func New(cfg *config.Config, db *gorm.DB, log *zap.Logger) *Server {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// With no trusted proxies the client IP is the direct connection's, and forwarded headers are ignored.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("Invalid TRUSTED_PROXIES", zap.Error(err))
	}
	if cfg.ClientIPHeader != "" {
		router.RemoteIPHeaders = []string{cfg.ClientIPHeader}
	}

	return &Server{
		config: cfg,
		db:     db,
		log:    log,
		router: router,
	}
}

func (s *Server) Initialize() error {
	s.setupMiddleware()
	if err := s.setupRateLimiters(); err != nil {
		return err
	}
	if err := s.setupServices(); err != nil {
		return err
	}
	s.setupRoutes()
	if err := s.setupStaticFiles(); err != nil {
		return err
	}
	return nil
}

func (s *Server) setupMiddleware() {
	s.log.Info("Setting up middleware")

	s.router.Use(gin.Recovery())
	s.router.Use(middleware.ClientIPDebug(s.log))
	s.router.Use(s.maxBodySizeMiddleware())

	// CSRF not needed: using Authorization headers, not cookies
	corsConfig := cors.Config{
		AllowOrigins:     s.config.AllowedOrigins,
		AllowMethods:     s.config.AllowedMethods,
		AllowHeaders:     s.config.AllowedHeaders,
		AllowCredentials: false,
		MaxAge:           24 * time.Hour,
	}

	s.router.Use(cors.New(corsConfig))

	s.log.Info("CORS middleware configured",
		zap.Strings("allowed_origins", s.config.AllowedOrigins),
		zap.Strings("allowed_methods", s.config.AllowedMethods),
	)
}

func (s *Server) setupRateLimiters() error {
	rateLimiters, err := middleware.NewRateLimiters(s.config.RateLimit, s.config.Redis, s.config.LoginMaxFailures, s.log)
	if err != nil {
		return err
	}
	s.rateLimiters = rateLimiters
	return nil
}

func (s *Server) setupServices() error {
	s.log.Info("Setting up services and handlers")

	if s.quizGenerator == nil && s.config.Generation.Available() {
		s.quizGenerator = newQuizGenerator(s.config.Generation)
	}
	var checker services.ModelChecker
	if s.quizGenerator != nil {
		checker = s.quizGenerator
	}
	settingsService, err := services.NewSettingsService(s.db, s.log, s.config.Generation, checker)
	if err != nil {
		return err
	}
	s.settingsService = settingsService

	s.authService = services.NewAuthService(s.db, s.config.JWTSecret, s.config.JWTExpiry, s.config.RefreshTokenExpiry, s.settingsService, s.rateLimiters.LoginFailures, s.log)
	collectionService := services.NewCollectionService(s.db, s.log)
	quizService := services.NewQuizService(s.db, s.log, collectionService)
	attemptService := services.NewAttemptService(s.db, s.log)
	answerService := services.NewAnswerService(s.db, s.log)
	healthService := services.NewHealthService()

	errHandler := handlers.NewErrorHandler(s.log)
	s.authHandler = handlers.NewAuthHandler(s.authService, s.settingsService, errHandler, s.log)
	s.quizHandler = handlers.NewQuizHandler(quizService, errHandler, s.log)
	s.collectionHandler = handlers.NewCollectionHandler(collectionService, errHandler, s.log)
	s.attemptHandler = handlers.NewAttemptHandler(attemptService, errHandler, s.log)
	s.answerHandler = handlers.NewAnswerHandler(answerService, errHandler, s.log)
	s.healthHandler = handlers.NewHealthHandler(healthService, s.log)
	s.userHandler = handlers.NewUserHandler(services.NewUserService(s.db), services.NewInviteService(s.db, s.settingsService), errHandler)

	s.generationService = services.NewGenerationService(s.db, s.log, s.config.Generation, s.settingsService, s.quizGenerator, quizService)
	s.generationService.RecoverAndCleanup()
	s.generationHandler = handlers.NewGenerationHandler(s.generationService, errHandler)
	s.settingsHandler = handlers.NewSettingsHandler(s.settingsService, errHandler)
	return nil
}

func (s *Server) setupRoutes() {
	s.log.Info("Setting up routes")

	api := s.router.Group("/api/v1")

	api.GET("/health", s.healthHandler.HealthCheck)
	api.GET("/registration", s.authHandler.GetRegistration)
	api.POST("/users", s.rateLimiters.Register, s.authHandler.Register)
	api.POST("/sessions", s.rateLimiters.Login, s.authHandler.Login)
	api.POST("/sessions/refresh", s.rateLimiters.Login, s.authHandler.RefreshToken)

	// All other routes require authentication
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(s.authService))
	protected.Use(s.rateLimiters.API)
	{
		// Auth routes
		protected.GET("/users/me", s.authHandler.GetCurrentUser)
		protected.PUT("/users/me/password", s.authHandler.UpdatePassword)
		protected.POST("/users/me/history-clearance", s.authHandler.ResetHistory)
		protected.POST("/users/me/deletion", s.authHandler.DeleteAccount)
		protected.GET("/users/me/generation-preferences", s.generationHandler.GetPreferences)
		protected.PUT("/users/me/generation-preferences", s.generationHandler.UpdatePreferences)
		protected.DELETE("/users/me/feedback-log", s.generationHandler.ClearFeedbackLog)
		protected.DELETE("/sessions", s.authHandler.Logout)

		// Admin routes
		protected.GET("/users", middleware.RequireAdmin(), s.userHandler.ListUsers)
		protected.PATCH("/users/:id", middleware.RequireAdmin(), s.userHandler.UpdateUser)
		protected.POST("/invites", middleware.RequireAdmin(), s.userHandler.CreateInvite)
		protected.GET("/invites", middleware.RequireAdmin(), s.userHandler.ListInvites)
		protected.POST("/invites/:id/revocation", middleware.RequireAdmin(), s.userHandler.RevokeInvite)
		protected.GET("/settings", middleware.RequireAdmin(), s.settingsHandler.GetSettings)
		protected.PATCH("/settings", middleware.RequireAdmin(), s.settingsHandler.UpdateSettings)

		// Quiz routes
		protected.GET("/quizzes/summaries", s.quizHandler.GetQuizSummaries)
		protected.GET("/quizzes/:id", s.quizHandler.GetQuiz)
		protected.POST("/quizzes", s.quizHandler.CreateQuiz)
		protected.PUT("/quizzes/:id", s.quizHandler.UpdateQuiz)
		protected.DELETE("/quizzes/:id", s.quizHandler.DeleteQuiz)
		protected.PATCH("/quizzes/:id/collection", s.quizHandler.UpdateQuizCollection)
		protected.POST("/quizzes/bulk-collection", s.quizHandler.BulkUpdateQuizCollection)
		protected.POST("/quizzes/bulk-delete", s.quizHandler.BulkDeleteQuizzes)
		protected.PUT("/quizzes/:id/questions/:qid/rating", s.quizHandler.SetRating)
		protected.DELETE("/quizzes/:id/questions/:qid/rating", s.quizHandler.ClearRating)

		// Collection routes
		protected.GET("/collections", s.collectionHandler.GetCollections)
		protected.GET("/collections/flat", s.collectionHandler.GetCollectionsFlat)
		protected.GET("/collections/:id", s.collectionHandler.GetCollection)
		protected.POST("/collections", s.collectionHandler.CreateCollection)
		protected.PUT("/collections/:id", s.collectionHandler.UpdateCollection)
		protected.DELETE("/collections/:id", s.collectionHandler.DeleteCollection)

		// Attempt routes
		protected.POST("/attempts", s.attemptHandler.CreateAttempt)
		protected.PATCH("/attempts/:id", s.attemptHandler.UpdateAttempt)
		protected.GET("/attempts", s.attemptHandler.GetAttempts)
		protected.GET("/attempts/:id", s.attemptHandler.GetAttempt)

		// Generation routes
		protected.POST("/generations", s.generationHandler.CreateGeneration)
		protected.GET("/generations", s.generationHandler.ListGenerations)
		protected.GET("/generations/quota", s.generationHandler.GetQuota)
		protected.GET("/generations/:id", s.generationHandler.GetGeneration)
		protected.DELETE("/generations/:id", s.generationHandler.DeleteGeneration)

		// Answer routes
		protected.POST("/answers", s.answerHandler.CreateAnswer)
	}

	s.log.Info("Routes configured successfully")
}

func (s *Server) Start() error {
	s.httpServer = &http.Server{
		Addr:              ":" + s.config.Port,
		Handler:           s.router,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	if s.config.TLS.Enabled() {
		s.log.Info("Server starting with TLS",
			zap.String("port", s.config.Port),
			zap.String("cert_file", s.config.TLS.CertFile),
		)
		if err := s.httpServer.ListenAndServeTLS(s.config.TLS.CertFile, s.config.TLS.KeyFile); err != nil && err != http.ErrServerClosed {
			return err
		}
	} else {
		s.log.Info("Server starting",
			zap.String("port", s.config.Port),
			zap.String("health_check", "/api/v1/health"),
		)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return err
		}
	}
	return nil
}

func (s *Server) setupStaticFiles() error {
	switch s.config.StaticMode {
	case config.StaticModeNone:
		s.log.Info("Static file serving disabled")
		return nil
	case config.StaticModeDir:
		return s.setupDirStaticFiles()
	case config.StaticModeEmbed:
		return s.setupEmbedStaticFiles()
	default:
		return fmt.Errorf("unknown STATIC_MODE: %s", s.config.StaticMode)
	}
}

func (s *Server) setupEmbedStaticFiles() error {
	staticFS, err := fs.Sub(s.embeddedFS, "static")
	if err != nil {
		return fmt.Errorf("no embedded static files (use STATIC_MODE=none for API-only or build with 'make build'): %w", err)
	}

	if _, err := staticFS.Open("index.html"); err != nil {
		return fmt.Errorf("no index.html in embedded files (use STATIC_MODE=none for API-only or build with 'make build')")
	}

	s.log.Info("Serving embedded static files")
	s.router.NoRoute(s.embeddedFileHandler(staticFS))
	return nil
}

func (s *Server) setupDirStaticFiles() error {
	absStaticDir, err := filepath.Abs(s.config.StaticDir)
	if err != nil {
		return fmt.Errorf("failed to resolve static directory path: %w", err)
	}

	if _, err := os.Stat(absStaticDir); os.IsNotExist(err) {
		return fmt.Errorf("static directory not found: %s", absStaticDir)
	}

	if _, err := os.Stat(filepath.Join(absStaticDir, "index.html")); err != nil {
		return fmt.Errorf("no index.html in static directory: %s", absStaticDir)
	}

	s.log.Info("Serving static files from directory", zap.String("path", absStaticDir))
	s.router.NoRoute(s.dirFileHandler(absStaticDir))
	return nil
}

func (s *Server) embeddedFileHandler(staticFS fs.FS) gin.HandlerFunc {
	var etags sync.Map

	etagFor := func(name string) (string, error) {
		if etag, ok := etags.Load(name); ok {
			return etag.(string), nil
		}
		file, err := staticFS.Open(name)
		if err != nil {
			return "", err
		}
		defer func() { _ = file.Close() }()
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		etag := `"` + hex.EncodeToString(hash.Sum(nil)[:16]) + `"`
		etags.Store(name, etag)
		return etag, nil
	}

	// The build stores a gzipped copy next to each compressible file, so serving
	// it costs no CPU at runtime.
	serveFile := func(c *gin.Context, name string) {
		served := name
		if strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
			if _, err := fs.Stat(staticFS, name+".gz"); err == nil {
				served = name + ".gz"
			}
		}

		etag, err := etagFor(served)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}
		file, err := staticFS.Open(served)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}
		defer func() {
			if err := file.Close(); err != nil {
				s.log.Warn("Failed to close embedded file", zap.Error(err))
			}
		}()
		content, ok := file.(io.ReadSeeker)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}

		c.Header("Vary", "Accept-Encoding")
		c.Header("ETag", etag)
		if served != name {
			c.Header("Content-Encoding", "gzip")
		}
		http.ServeContent(c.Writer, c.Request, name, time.Time{}, content)
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		// Prevent directory traversal attacks
		cleanPath = filepath.Clean(cleanPath)
		if strings.HasPrefix(cleanPath, "..") || strings.HasPrefix(cleanPath, "/") {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}

		if info, err := fs.Stat(staticFS, cleanPath); err == nil && !info.IsDir() {
			s.setCacheHeaders(c, path)
			serveFile(c, cleanPath)
			return
		}

		if !strings.Contains(filepath.Base(path), ".") {
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			serveFile(c, "index.html")
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
	}
}

func (s *Server) dirFileHandler(absStaticDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if strings.HasPrefix(path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		cleanPath = filepath.Clean(cleanPath)
		filePath := filepath.Join(absStaticDir, cleanPath)

		relPath, err := filepath.Rel(absStaticDir, filePath)
		if err != nil || strings.HasPrefix(relPath, "..") {
			c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
			return
		}

		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			s.setCacheHeaders(c, path)
			c.File(filePath)
			return
		}

		if !strings.Contains(filepath.Base(path), ".") {
			indexPath := filepath.Join(absStaticDir, "index.html")
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.File(indexPath)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": msgNotFound})
	}
}

// Flutter's build output keeps the same file names across releases, so nothing
// may be cached without checking; ETags or Last-Modified make the check cheap.
func (s *Server) setCacheHeaders(c *gin.Context, path string) {
	if path == "/" || path == "/index.html" {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		return
	}
	c.Header("Cache-Control", "no-cache")
}

func (s *Server) maxBodySizeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		maxSize := int64(models.MaxRequestBodySize)
		if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
			maxSize = models.MaxImportFileSize
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	}
}

func (s *Server) Shutdown() {
	s.log.Info("Shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			s.log.Error("HTTP server shutdown error", zap.Error(err))
		}
	}

	if s.rateLimiters != nil {
		s.rateLimiters.Close()
	}

	s.log.Info("Server shutdown complete")
}

func newQuizGenerator(cfg config.GenerationConfig) generator.QuizGenerator {
	if cfg.Provider == config.ProviderAnthropic {
		return generator.NewAnthropic(cfg.APIKey)
	}
	return generator.NewOpenAI(cfg.APIKey)
}
