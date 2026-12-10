package models

import (
	"regexp"
	"strings"
	"time"
	"unicode"
)

type User struct {
	ID                  uint       `json:"id" gorm:"primaryKey"`
	Username            string     `json:"username" gorm:"uniqueIndex;not null;size:30"`
	PasswordHash        string     `json:"-" gorm:"not null;size:60"` // bcrypt hash is always 60 chars
	IsAdmin             bool       `json:"is_admin" gorm:"default:false"`
	Plan                string     `json:"plan" gorm:"not null;default:'free';size:10"`
	FailedAttempts      int        `json:"-" gorm:"default:0"`
	LockedUntil         *time.Time `json:"-"`
	TokensInvalidatedAt *time.Time `json:"-" gorm:"index"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// IsLocked returns true if the user account is currently locked
func (u *User) IsLocked() bool {
	return u.LockedUntil != nil && time.Now().Before(*u.LockedUntil)
}

// TokenBlacklist stores invalidated tokens for logout
type TokenBlacklist struct {
	ID        uint      `gorm:"primaryKey"`
	TokenHash string    `gorm:"uniqueIndex;not null;size:64"`
	ExpiresAt time.Time `gorm:"index;not null"`
	CreatedAt time.Time
}

type RegisterRequest struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	InviteCode string `json:"invite_code"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
	Plan     string `json:"plan"`
	// GenerationProvider names the Provider in GET /users/me, so the app can say where Study Notes go.
	GenerationProvider string    `json:"generation_provider,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

const (
	PlanFree    = "free"
	PlanPremium = "premium"
)

func ValidPlan(plan string) bool {
	return plan == PlanFree || plan == PlanPremium
}

// EffectivePlan is the stored Plan, except that admins are always Premium.
func (u *User) EffectivePlan() string {
	if u.IsAdmin {
		return PlanPremium
	}
	if u.Plan == "" {
		return PlanFree
	}
	return u.Plan
}

func (u *User) IsPremium() bool {
	return u.EffectivePlan() == PlanPremium
}

func NewUserResponse(u User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		IsAdmin:   u.IsAdmin,
		Plan:      u.EffectivePlan(),
		CreatedAt: u.CreatedAt,
	}
}

type UpdateUserRequest struct {
	Plan *string `json:"plan"`
}

type LoginResponse struct {
	Token                 string       `json:"token"`
	RefreshToken          string       `json:"refresh_token"`
	ExpiresIn             int          `json:"expires_in"`               // Seconds until access token expires
	RefreshTokenExpiresIn int          `json:"refresh_token_expires_in"` // Seconds until refresh token expires
	User                  UserResponse `json:"user"`
}

const (
	MinUsernameLength = 6
	MaxUsernameLength = 30
	MinPasswordLength = 8
	MaxPasswordLength = 72

	// Account lockout settings
	MaxFailedAttempts = 5
	LockoutDuration   = 15 * time.Minute

	// Password hashing - OWASP recommends cost 13+ for new systems
	BcryptCost = 13
)

// UsernameRegex validates username format: alphanumeric and underscore only
var UsernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// NormalizeUsername returns lowercase username
func NormalizeUsername(username string) string {
	return strings.ToLower(username)
}

// ValidateUsername checks if username meets requirements
func ValidateUsername(username string) bool {
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return false
	}
	return UsernameRegex.MatchString(username)
}

// ValidatePassword checks if password meets length and strength requirements
func ValidatePassword(password string) bool {
	if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return false
	}
	return ValidatePasswordStrength(password)
}

// ValidatePasswordStrength checks if password has uppercase, lowercase, and digit
func ValidatePasswordStrength(password string) bool {
	var hasUpper, hasLower, hasDigit bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		}
	}
	return hasUpper && hasLower && hasDigit
}

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type PasswordConfirmRequest struct {
	Password string `json:"password" binding:"required"`
}
