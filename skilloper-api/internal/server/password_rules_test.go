package server

import (
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const ruleTestUsername = "rule_checking_user"

var refusedPasswords = map[string]struct{ password, code string }{
	"too short":         {strings.Repeat("a", 14), "INVALID_PASSWORD"},
	"too long":          {strings.Repeat("a", 73), "INVALID_PASSWORD"},
	"common":            {"ManchesterUnited", "COMMON_PASSWORD"},
	"equal to username": {"Rule_Checking_User", "COMMON_PASSWORD"},
}

func TestSignupAppliesPasswordRules(t *testing.T) {
	api := newTestAPI(t)
	code := createInvite(t, api.admin(), "")["code"].(string)
	visitor := &client{api: api}
	signupWith := func(password string) *response {
		return visitor.do(http.MethodPost, "/api/v1/users", map[string]any{"username": ruleTestUsername, "password": password, "invite_code": code})
	}

	for name, tc := range refusedPasswords {
		t.Run(name, func(t *testing.T) {
			signupWith(tc.password).expectError(http.StatusBadRequest, tc.code)
		})
	}
	signupWith("correct horse battery staple").expect(http.StatusCreated)
}

func TestPasswordChangeAppliesPasswordRules(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser(ruleTestUsername, false)
	change := func(password string) *response {
		return user.do(http.MethodPut, "/api/v1/users/me/password", map[string]any{"current_password": testPassword, "new_password": password})
	}

	for name, tc := range refusedPasswords {
		t.Run(name, func(t *testing.T) {
			change(tc.password).expectError(http.StatusBadRequest, tc.code)
		})
	}
	change("correct horse battery staple").expect(http.StatusOK)
	loginWith(api, ruleTestUsername, "correct horse battery staple").expect(http.StatusCreated)
}

func TestPasswordsFromOlderRulesStillLogIn(t *testing.T) {
	api := newTestAPI(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("Abcdef12"), bcrypt.MinCost)
	if err := api.db.Create(&models.User{Username: "old_rules_user", PasswordHash: string(hash)}).Error; err != nil {
		t.Fatal(err)
	}
	loginWith(api, "old_rules_user", "Abcdef12").expect(http.StatusCreated)
}
