package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

// SettingsService owns the Server settings. It keeps them in memory and replaces them after each
// save, which holds only while one instance runs (ADR 0006).
type SettingsService struct {
	db      *gorm.DB
	log     *zap.Logger
	gen     config.GenerationConfig
	checker ModelChecker
	// saving lets one Update run at a time, so the model check sees the model it replaces.
	saving  sync.Mutex
	mu      sync.RWMutex
	current models.ServerSettings
}

// ModelChecker asks the Provider whether it accepts a model; nil when no API key is set.
type ModelChecker interface {
	CheckModel(ctx context.Context, model string) error
}

// NewSettingsService loads the Server settings, creating them with the defaults on a new server.
func NewSettingsService(db *gorm.DB, log *zap.Logger, gen config.GenerationConfig, checker ModelChecker) (*SettingsService, error) {
	var stored models.ServerSettings
	err := db.First(&stored).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		stored = models.DefaultServerSettings()
		err = db.Create(&stored).Error
	}
	if err != nil {
		return nil, apperrors.NewDatabaseError("SETTINGS_LOAD_FAILED", "failed to load server settings", err)
	}
	return &SettingsService{db: db, log: log, gen: gen, checker: checker, current: stored}, nil
}

func (s *SettingsService) Current() models.ServerSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *SettingsService) Model() string {
	return s.ModelIn(s.Current())
}

// ModelIn is the model settings select: the Provider's default when none is set.
func (s *SettingsService) ModelIn(settings models.ServerSettings) string {
	if settings.Model == "" {
		return s.gen.DefaultModel()
	}
	return settings.Model
}

// DescribeGeneration adds what the app shows about Generation to a user payload: the limits, and
// for Premium users the Provider while Generation is available. The server enforces the limits itself.
func (s *SettingsService) DescribeGeneration(user *models.UserResponse) {
	settings := s.Current()
	user.MaxGenerationQuestions = settings.MaxGenerationQuestions
	user.MaxStudyNotesKB = settings.MaxStudyNotesKB
	if user.Plan == models.PlanPremium && s.gen.Available() {
		user.GenerationProvider = s.gen.ProviderName()
	}
}

func (s *SettingsService) Response() models.ServerSettingsResponse {
	return s.toResponse(s.Current())
}

func (s *SettingsService) toResponse(settings models.ServerSettings) models.ServerSettingsResponse {
	return models.ServerSettingsResponse{
		Provider:               s.gen.ProviderName(),
		Model:                  s.ModelIn(settings),
		DailyQuestionQuota:     settings.DailyQuestionQuota,
		MaxGenerationQuestions: settings.MaxGenerationQuestions,
		MaxStudyNotesKB:        settings.MaxStudyNotesKB,
		RegistrationMode:       settings.RegistrationMode,
		InviteExpiryHours:      settings.InviteExpiryHours,
		GenerationAvailable:    s.gen.Available(),
	}
}

const (
	minDailyQuestionQuota = 0
	maxDailyQuestionQuota = 10000
	minStudyNotesKB       = 1
	maxStudyNotesKB       = 500
	minInviteExpiryHours  = 1
	maxInviteExpiryHours  = 30 * 24
	maxModelLength        = 100
	modelCheckTimeout     = 15 * time.Second
)

func invalidSetting(message string) error {
	return apperrors.NewValidationError("INVALID_SETTING", message)
}

func checkRange(field string, value *int, low, high int) error {
	if value != nil && (*value < low || *value > high) {
		return invalidSetting(fmt.Sprintf("%s must be between %d and %d", field, low, high))
	}
	return nil
}

// Update checks every given field before saving any, then saves them all and logs each change.
func (s *SettingsService) Update(ctx context.Context, adminUsername string, req models.UpdateServerSettingsRequest) (*models.ServerSettingsResponse, error) {
	for _, err := range []error{
		checkRange("daily_question_quota", req.DailyQuestionQuota, minDailyQuestionQuota, maxDailyQuestionQuota),
		checkRange("max_generation_questions", req.MaxGenerationQuestions, 1, models.MaxQuestionsPerQuiz),
		checkRange("max_study_notes_kb", req.MaxStudyNotesKB, minStudyNotesKB, maxStudyNotesKB),
		checkRange("invite_expiry_hours", req.InviteExpiryHours, minInviteExpiryHours, maxInviteExpiryHours),
	} {
		if err != nil {
			return nil, err
		}
	}
	if req.RegistrationMode != nil {
		switch *req.RegistrationMode {
		case models.RegistrationInvite, models.RegistrationOpen, models.RegistrationClosed:
		default:
			return nil, invalidSetting("registration_mode must be invite, open or closed")
		}
	}

	s.saving.Lock()
	defer s.saving.Unlock()
	if req.Model != nil {
		if err := s.checkModel(ctx, *req.Model); err != nil {
			return nil, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.current
	updated := old
	if req.Model != nil {
		updated.Model = strings.TrimSpace(*req.Model)
	}
	setInt(&updated.DailyQuestionQuota, req.DailyQuestionQuota)
	setInt(&updated.MaxGenerationQuestions, req.MaxGenerationQuestions)
	setInt(&updated.MaxStudyNotesKB, req.MaxStudyNotesKB)
	setInt(&updated.InviteExpiryHours, req.InviteExpiryHours)
	if req.RegistrationMode != nil {
		updated.RegistrationMode = *req.RegistrationMode
	}

	if err := s.db.Save(&updated).Error; err != nil {
		return nil, apperrors.NewDatabaseError("SETTINGS_SAVE_FAILED", "failed to save server settings", err)
	}
	s.current = updated
	s.logChanges(adminUsername, s.toResponse(old), s.toResponse(updated))
	response := s.toResponse(updated)
	return &response, nil
}

// checkModel asks the Provider about a model other than the one in force; empty means its default.
func (s *SettingsService) checkModel(ctx context.Context, model string) error {
	model = strings.TrimSpace(model)
	if model == "" || model == s.Model() {
		return nil
	}
	if len(model) > maxModelLength {
		return invalidSetting(fmt.Sprintf("model must be at most %d characters", maxModelLength))
	}
	if s.checker == nil {
		return apperrors.NewValidationError("INVALID_MODEL", "the model can't be checked while no Provider API key is set")
	}
	ctx, cancel := context.WithTimeout(ctx, modelCheckTimeout)
	defer cancel()
	if err := s.checker.CheckModel(ctx, model); err != nil {
		return apperrors.NewValidationError("INVALID_MODEL", fmt.Sprintf("%s refused the model %s: %s", s.gen.ProviderName(), model, err))
	}
	return nil
}

func setInt(field *int, value *int) {
	if value != nil {
		*field = *value
	}
}

func (s *SettingsService) logChanges(adminUsername string, old, updated models.ServerSettingsResponse) {
	changes := []struct {
		field    string
		old, new any
	}{
		{"model", old.Model, updated.Model},
		{"daily_question_quota", old.DailyQuestionQuota, updated.DailyQuestionQuota},
		{"max_generation_questions", old.MaxGenerationQuestions, updated.MaxGenerationQuestions},
		{"max_study_notes_kb", old.MaxStudyNotesKB, updated.MaxStudyNotesKB},
		{"registration_mode", old.RegistrationMode, updated.RegistrationMode},
		{"invite_expiry_hours", old.InviteExpiryHours, updated.InviteExpiryHours},
	}
	for _, c := range changes {
		if c.old != c.new {
			s.log.Info("Server setting changed",
				zap.String("admin", adminUsername),
				zap.String("field", c.field),
				zap.Any("old", c.old),
				zap.Any("new", c.new))
		}
	}
}
