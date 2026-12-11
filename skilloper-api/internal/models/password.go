package models

import (
	_ "embed"
	"strings"
	"sync"

	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
)

// siteWord is refused as a password, like the username.
const siteWord = "skilloper"

//go:embed common_passwords.txt
var commonPasswordsText string

var commonPasswords = sync.OnceValue(func() map[string]struct{} {
	set := make(map[string]struct{})
	for line := range strings.Lines(commonPasswordsText) {
		if line = strings.TrimSuffix(line, "\n"); line != "" {
			set[strings.ToLower(line)] = struct{}{}
		}
	}
	return set
})

// CheckNewPassword applies the password rules to a password being set for the account named username.
// Login never checks them, so passwords set under older rules keep working.
func CheckNewPassword(password, username string) error {
	if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return apperrors.ErrInvalidPassword
	}
	lower := strings.ToLower(password)
	if _, common := commonPasswords()[lower]; common || lower == NormalizeUsername(username) || lower == siteWord {
		return apperrors.ErrCommonPassword
	}
	return nil
}
