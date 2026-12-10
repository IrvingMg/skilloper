package models

import "time"

// Invite is a single-use, expiring code that lets someone create an account while signup needs one.
// Used, expired and revoked Invites are kept, so it is always known how an account got in.
type Invite struct {
	ID          uint   `gorm:"primaryKey"`
	Code        string `gorm:"uniqueIndex;not null;size:12"` // normalized: upper case, no dashes
	Plan        string `gorm:"not null;size:10"`
	CreatedByID uint   `gorm:"not null"`
	CreatedAt   time.Time
	ExpiresAt   time.Time `gorm:"not null"`
	UsedAt      *time.Time
	// UsedByID is cleared when that account is deleted.
	UsedByID  *uint `gorm:"index"`
	RevokedAt *time.Time
}

type CreateInviteRequest struct {
	Plan string `json:"plan"`
}

type InviteResponse struct {
	ID        uint      `json:"id"`
	Code      string    `json:"code"`
	Plan      string    `json:"plan"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
