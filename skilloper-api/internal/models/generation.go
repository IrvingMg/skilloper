package models

import "time"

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
	QuizID         *uint
	StudyNotes     string `gorm:"type:text"` // snapshot, for kind "new" only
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
	Provider  string `gorm:"not null;default:'openai'"`
	Model     string
	CreatedAt time.Time `gorm:"index"`
	UpdatedAt time.Time
}

type CreateGenerationRequest struct {
	// Details of a new quiz, kept in the Draft so Resume can restore them.
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`

	StudyNotes    *string          `json:"study_notes,omitempty"`
	QuizID        *uint            `json:"quiz_id,omitempty"`
	QuestionCount int              `json:"question_count"`
	Focus         string           `json:"focus,omitempty"`
	MaxOptions    int              `json:"max_options,omitempty"`
	Question      *QuestionRequest `json:"question,omitempty"`
	Reason        string           `json:"reason,omitempty"`
}

type GenerationResponse struct {
	ID             uint               `json:"id"`
	Kind           string             `json:"kind"`
	QuizID         *uint              `json:"quiz_id,omitempty"`
	Status         string             `json:"status"`
	Error          string             `json:"error,omitempty"`
	Draft          *DraftQuizResponse `json:"draft,omitempty"`
	QuestionCount  int                `json:"question_count"`
	DroppedCount   int                `json:"dropped_count"`
	ImagesStripped bool               `json:"images_stripped"`
	Saved          bool               `json:"saved"`
	CreatedAt      time.Time          `json:"created_at"`
}

type GenerationFilter struct {
	Kind   string `form:"kind"`
	Status string `form:"status"`
	Saved  *bool  `form:"saved"`
}
