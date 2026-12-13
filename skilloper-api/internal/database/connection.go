package database

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// Open connects to the database without migrating it or bootstrapping the Admin.
func Open(cfg *config.DatabaseConfig, log *zap.Logger) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.DBDriver {
	case config.DBDriverPostgres:
		log.Info("Connecting to PostgreSQL database")
		dialector = postgres.Open(cfg.DatabaseURL)
	case config.DBDriverSQLite:
		log.Info("Connecting to SQLite database", zap.String("path", cfg.DatabasePath))
		dialector = sqlite.Open(cfg.DatabasePath + "?_foreign_keys=on&_busy_timeout=5000")
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.DBDriver)
	}

	gormLogLevel := gormlogger.Silent
	if cfg.IsDevelopment() {
		gormLogLevel = gormlogger.Info
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		log.Error("Failed to connect to database", zap.Error(err))
		return nil, err
	}

	if cfg.DBDriver == config.DBDriverPostgres {
		sqlDB, err := db.DB()
		if err != nil {
			log.Error("Failed to get underlying DB connection", zap.Error(err))
			return nil, err
		}
		sqlDB.SetMaxOpenConns(cfg.DBPool.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.DBPool.MaxIdleConns)
		sqlDB.SetConnMaxLifetime(cfg.DBPool.ConnMaxLifetime)
		sqlDB.SetConnMaxIdleTime(cfg.DBPool.ConnMaxIdleTime)
		log.Info("PostgreSQL connection pool configured",
			zap.Int("max_open", cfg.DBPool.MaxOpenConns),
			zap.Int("max_idle", cfg.DBPool.MaxIdleConns))
	}

	return db, nil
}

func New(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	db, err := Open(&cfg.DatabaseConfig, log)
	if err != nil {
		return nil, err
	}

	log.Info("Running database migrations")
	// A Rating's free-text reason became its note.
	if m := db.Migrator(); m.HasColumn(&models.Question{}, "rating_reason") && !m.HasColumn(&models.Question{}, "rating_note") {
		if err := m.RenameColumn(&models.Question{}, "rating_reason", "rating_note"); err != nil {
			log.Error("Failed to rename rating_reason", zap.Error(err))
			return nil, err
		}
	}
	err = db.AutoMigrate(
		&models.User{},
		&models.TokenBlacklist{},
		&models.RefreshToken{},
		&models.Collection{},
		&models.Quiz{},
		&models.Question{},
		&models.QuizAttempt{},
		&models.AttemptAnswer{},
		&models.Generation{},
		&models.Invite{},
		&models.FeedbackLogEntry{},
		&models.ServerSettings{},
	)
	if err != nil {
		log.Error("Failed to migrate database", zap.Error(err))
		return nil, err
	}

	if err := bootstrapAdmin(db, cfg, log); err != nil {
		log.Error("Failed to bootstrap the Admin", zap.Error(err))
		return nil, err
	}

	log.Info("Database initialized successfully")
	return db, nil
}

// bootstrapAdmin creates the first Admin from the Admin vars while no Admin exists, and otherwise ignores them.
func bootstrapAdmin(db *gorm.DB, cfg *config.Config, log *zap.Logger) error {
	var admins int64
	if err := db.Model(&models.User{}).Where("is_admin = ?", true).Count(&admins).Error; err != nil {
		return err
	}
	if admins > 0 {
		if len(cfg.AdminVarsSet) > 0 {
			log.Warn("Admin vars are ignored because an Admin exists; remove them from the config",
				zap.Strings("vars", cfg.AdminVarsSet))
		}
		return nil
	}

	var missing []string
	if cfg.AdminUsername == "" {
		missing = append(missing, "ADMIN_USERNAME")
	}
	if cfg.AdminPassword == "" {
		missing = append(missing, "ADMIN_PASSWORD or ADMIN_PASSWORD_FILE")
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w (missing %s)", apperrors.ErrAdminVarsMissing, strings.Join(missing, ", "))
	}
	if !models.ValidateUsername(cfg.AdminUsername) {
		return apperrors.ErrInvalidAdminUsername
	}
	if err := models.CheckNewPassword(cfg.AdminPassword, cfg.AdminUsername); err != nil {
		return fmt.Errorf("%w: %w", apperrors.ErrInvalidAdminPassword, err)
	}

	username := models.NormalizeUsername(cfg.AdminUsername)
	var taken int64
	if err := db.Model(&models.User{}).Where("username = ?", username).Count(&taken).Error; err != nil {
		return err
	}
	if taken > 0 {
		return apperrors.ErrAdminUsernameTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), models.BcryptCost)
	if err != nil {
		return err
	}
	if err := db.Create(&models.User{Username: username, PasswordHash: string(hash), IsAdmin: true}).Error; err != nil {
		return err
	}
	log.Info("Created the first Admin")
	return nil
}
