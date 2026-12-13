package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	GenerationKindNew        = "new"
	GenerationKindMore       = "more"
	GenerationKindRegenerate = "regenerate"

	GenerationStatusPending   = "pending"
	GenerationStatusCompleted = "completed"
	GenerationStatusFailed    = "failed"
)

// Generation is one request to an LLM to produce Questions from Study Notes.
type Generation struct {
	ID             uint   `gorm:"primaryKey"`
	UserID         uint   `gorm:"not null;index"`
	Kind           string `gorm:"not null"`
	QuestionCount  int    `gorm:"not null"`
	MaxOptions     int    `gorm:"not null"`
	Focus          string
	Reason         string
	Status         string `gorm:"not null;index"`
	Error          string
	Draft          string `gorm:"type:text"` // JSON DraftQuizResponse
	DroppedCount   int    `gorm:"not null;default:0"`
	ImagesStripped bool   `gorm:"not null;default:false"`
	Saved          bool   `gorm:"not null;default:false"`
	// Generations from before Providers were recorded could only have used OpenAI.
	Provider string `gorm:"not null;default:'openai'"`
	Model    string
	// Counted marks a failed Generation that still counts against the Quota because the Provider replied.
	Counted      bool      `gorm:"not null;default:false"`
	InputTokens  int       `gorm:"not null;default:0"`
	OutputTokens int       `gorm:"not null;default:0"`
	CreatedAt    time.Time `gorm:"index"`
	UpdatedAt    time.Time
	// DeletedAt marks a discarded Generation, kept until cleanup so it still counts against the quota.
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type CreateGenerationRequest struct {
	// Details of a new quiz, kept in the Draft so Resume can restore them.
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`

	Kind          string            `json:"kind"`
	StudyNotes    *string           `json:"study_notes,omitempty"`
	QuestionCount int               `json:"question_count"`
	Focus         string            `json:"focus,omitempty"`
	MaxOptions    int               `json:"max_options,omitempty"`
	Questions     []QuestionRequest `json:"questions,omitempty"`
	Question      *QuestionRequest  `json:"question,omitempty"`
	Reason        string            `json:"reason,omitempty"`
	// QuizID names the saved quiz being edited, CollectionID a new Draft's collection:
	// they decide which Ratings come from other quizzes.
	QuizID       *uint `json:"quiz_id,omitempty"`
	CollectionID *uint `json:"collection_id,omitempty"`
}

type GenerationResponse struct {
	ID             uint               `json:"id"`
	Kind           string             `json:"kind"`
	Status         string             `json:"status"`
	Error          string             `json:"error,omitempty"`
	Draft          *DraftQuizResponse `json:"draft,omitempty"`
	QuestionCount  int                `json:"question_count"`
	DroppedCount   int                `json:"dropped_count"`
	ImagesStripped bool               `json:"images_stripped"`
	Saved          bool               `json:"saved"`
	CreatedAt      time.Time          `json:"created_at"`
}

// GenerationQuotaResponse is the caller's daily question quota; admins are unlimited.
type GenerationQuotaResponse struct {
	Unlimited bool `json:"unlimited"`
	Limit     *int `json:"limit,omitempty"`
	Used      *int `json:"used,omitempty"`
	Remaining *int `json:"remaining,omitempty"`
	// NextAvailableAt is when the oldest counted Generation leaves the 24-hour window.
	NextAvailableAt *time.Time `json:"next_available_at,omitempty"`
}

type GenerationFilter struct {
	Kind   string `form:"kind"`
	Status string `form:"status"`
	Saved  *bool  `form:"saved"`
}

type GenerationPreferencesRequest struct {
	Instructions     string `json:"instructions"`
	LearnFromRatings bool   `json:"learn_from_ratings"`
}

type GenerationPreferencesResponse struct {
	Instructions     string `json:"instructions"`
	LearnFromRatings bool   `json:"learn_from_ratings"`
	// Preview is the text the user's Ratings add to the prompt.
	Preview string `json:"preview"`
}
