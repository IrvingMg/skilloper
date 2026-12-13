package models

import "time"

// FeedbackLogEntry keeps what a thumbs down said once its question was fixed, without the question.
type FeedbackLogEntry struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null;index"`
	Reasons   string // JSON []string of reason codes
	Note      string
	CreatedAt time.Time
}
