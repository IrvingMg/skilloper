package models

import (
	"errors"
	"strings"
	"testing"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		want     bool
	}{
		{"valid alphanumeric", "user123", true},
		{"valid with underscore", "user_123", true},
		{"valid min length", "abcdef", true},
		{"valid max length", strings.Repeat("a", 30), true},
		{"too short", "abc", false},
		{"empty", "", false},
		{"too long", strings.Repeat("a", 31), false},
		{"contains space", "user name", false},
		{"contains @", "user@name", false},
		{"contains dash", "user-name", false},
		{"contains dot", "user.name", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateUsername(tt.username); got != tt.want {
				t.Errorf("ValidateUsername(%q) = %v, want %v", tt.username, got, tt.want)
			}
		})
	}
}

func TestCheckNewPassword(t *testing.T) {
	const username = "alice_user"
	tests := []struct {
		name     string
		password string
		want     error
	}{
		{"14 bytes", strings.Repeat("a", 14), apperrors.ErrInvalidPassword},
		{"15 bytes", "plum orchard la", nil},
		{"72 bytes", strings.Repeat("plum orchard ", 5) + "lantern", nil},
		{"73 bytes", strings.Repeat("plum orchard ", 5) + "lanterns", apperrors.ErrInvalidPassword},
		{"multi-byte over 72 bytes under 72 characters", strings.Repeat("ñ", 37), apperrors.ErrInvalidPassword},
		{"empty", "", apperrors.ErrInvalidPassword},
		{"lowercase passphrase", "plum orchard lantern quietly", nil},
		{"spaces accents and symbols", "café au lait, s'il vous plaît!", nil},
		{"common password", "manchesterunited", apperrors.ErrCommonPassword},
		{"common password upper case", "MANCHESTERUNITED", apperrors.ErrCommonPassword},
		{"common password mixed case", "ManchesterUnited", apperrors.ErrCommonPassword},
		{"site word is refused by length first", "SKILLOPER", apperrors.ErrInvalidPassword},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckNewPassword(tt.password, username); !errors.Is(got, tt.want) && got != tt.want {
				t.Errorf("CheckNewPassword(%q) = %v, want %v", tt.password, got, tt.want)
			}
		})
	}
}

func TestCheckNewPasswordRefusesTheUsername(t *testing.T) {
	for _, password := range []string{"quiz_master_of_2026", "QUIZ_Master_of_2026"} {
		if got := CheckNewPassword(password, "Quiz_Master_Of_2026"); !errors.Is(got, apperrors.ErrCommonPassword) {
			t.Errorf("CheckNewPassword(%q) = %v, want %v", password, got, apperrors.ErrCommonPassword)
		}
	}
}
