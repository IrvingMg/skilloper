package models

import "time"

const (
	RegistrationInvite = "invite"
	RegistrationOpen   = "open"
	RegistrationClosed = "closed"
)

// ServerSettings is the single row of choices an Admin changes while the server runs (ADR 0006).
type ServerSettings struct {
	ID uint `gorm:"primaryKey"`
	// Model is empty for the Provider's default model.
	Model                  string `gorm:"not null;default:''"`
	DailyQuestionQuota     int    `gorm:"not null"`
	MaxGenerationQuestions int    `gorm:"not null"`
	MaxStudyNotesKB        int    `gorm:"not null"`
	RegistrationMode       string `gorm:"not null;size:10"`
	InviteExpiryHours      int    `gorm:"not null"`
	UpdatedAt              time.Time
}

func DefaultServerSettings() ServerSettings {
	return ServerSettings{
		DailyQuestionQuota:     100,
		MaxGenerationQuestions: 30,
		MaxStudyNotesKB:        100,
		RegistrationMode:       RegistrationInvite,
		InviteExpiryHours:      48,
	}
}

func (s ServerSettings) MaxStudyNotesBytes() int {
	return s.MaxStudyNotesKB * 1024
}

func (s ServerSettings) InviteExpiry() time.Duration {
	return time.Duration(s.InviteExpiryHours) * time.Hour
}

type ServerSettingsResponse struct {
	Provider               string `json:"provider"`
	Model                  string `json:"model"`
	DailyQuestionQuota     int    `json:"daily_question_quota"`
	MaxGenerationQuestions int    `json:"max_generation_questions"`
	MaxStudyNotesKB        int    `json:"max_study_notes_kb"`
	RegistrationMode       string `json:"registration_mode"`
	InviteExpiryHours      int    `json:"invite_expiry_hours"`
	// GenerationAvailable is false while no Provider API key is set.
	GenerationAvailable bool `json:"generation_available"`
}

// UpdateServerSettingsRequest changes only the fields given.
type UpdateServerSettingsRequest struct {
	Model                  *string `json:"model"`
	DailyQuestionQuota     *int    `json:"daily_question_quota"`
	MaxGenerationQuestions *int    `json:"max_generation_questions"`
	MaxStudyNotesKB        *int    `json:"max_study_notes_kb"`
	RegistrationMode       *string `json:"registration_mode"`
	InviteExpiryHours      *int    `json:"invite_expiry_hours"`
}
