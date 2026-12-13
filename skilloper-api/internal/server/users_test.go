package server

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
)

func plan(t *testing.T, c *client) any {
	t.Helper()
	return c.do(http.MethodGet, "/api/v1/users/me", nil).expect(http.StatusOK).json()["plan"]
}

func TestCurrentUserReportsEffectivePlan(t *testing.T) {
	api := newTestAPI(t)
	if got := plan(t, api.admin()); got != "premium" {
		t.Errorf("admins are always Premium, got %v", got)
	}
	if got := plan(t, api.createUser("plain_user", false)); got != "free" {
		t.Errorf("expected free, got %v", got)
	}
	if got := plan(t, api.createUser("granted_user", true)); got != "premium" {
		t.Errorf("expected premium, got %v", got)
	}
}

func TestCurrentUserNamesProviderWhenAllowedToGenerate(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.Generation.Provider = config.ProviderAnthropic })
	me := func(c *client) any {
		return c.do(http.MethodGet, "/api/v1/users/me", nil).expect(http.StatusOK).json()["generation_provider"]
	}
	if got := me(api.createUser("granted_user", true)); got != "Anthropic" {
		t.Errorf("expected Anthropic, got %v", got)
	}
	if got := me(api.createUser("plain_user", false)); got != nil {
		t.Errorf("users who cannot generate get no provider, got %v", got)
	}

	off := newTestAPI(t, func(cfg *config.Config) { cfg.Generation.Enabled = false })
	if got := me(off.admin()); got != nil {
		t.Errorf("no provider while generation is off, got %v", got)
	}
}

func TestLoginNamesProviderWhenAllowedToGenerate(t *testing.T) {
	api := newTestAPI(t, func(cfg *config.Config) { cfg.Generation.Provider = config.ProviderAnthropic })
	api.createUser("granted_user", true)
	api.createUser("plain_user", false)
	provider := func(username string) any {
		user := loginWith(api, username, testPassword).expect(http.StatusCreated).json()["user"].(map[string]any)
		return user["generation_provider"]
	}
	if got := provider("granted_user"); got != "Anthropic" {
		t.Errorf("expected Anthropic, got %v", got)
	}
	if got := provider("plain_user"); got != nil {
		t.Errorf("users who cannot generate get no provider, got %v", got)
	}
}

func TestAdminSetsPlan(t *testing.T) {
	api := newTestAPI(t)
	admin := api.admin()
	alice := api.createUser("alice_user", false)

	users := admin.do(http.MethodGet, "/api/v1/users", nil).expect(http.StatusOK).list()
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %v", users)
	}
	var aliceID any
	for _, u := range users {
		m := u.(map[string]any)
		if m["username"] == "alice_user" {
			aliceID = m["id"]
			if m["is_admin"] != false || m["plan"] != "free" {
				t.Errorf("unexpected alice entry: %v", m)
			}
		}
		if m["username"] == testAdminUsername && m["plan"] != "premium" {
			t.Errorf("the list reports the admin's effective Plan: %v", m)
		}
		if _, leaks := m["password_hash"]; leaks {
			t.Errorf("user list leaks password hash")
		}
	}

	alicePath := fmt.Sprintf("/api/v1/users/%v", aliceID)
	res := admin.do(http.MethodPatch, alicePath, map[string]any{"plan": "premium"}).expect(http.StatusOK)
	if res.json()["plan"] != "premium" {
		t.Errorf("expected updated user, got %s", res.Body)
	}
	if got := plan(t, alice); got != "premium" {
		t.Errorf("alice should now be Premium, got %v", got)
	}
	alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK)

	admin.do(http.MethodPatch, alicePath, map[string]any{"plan": "free"}).expect(http.StatusOK)
	alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expectError(http.StatusForbidden, "PREMIUM_REQUIRED")

	admin.do(http.MethodPatch, alicePath, map[string]any{"plan": "gold"}).expectError(http.StatusBadRequest, "INVALID_PLAN")
	admin.do(http.MethodPatch, "/api/v1/users/9999", map[string]any{"plan": "premium"}).expectError(http.StatusNotFound, "USER_NOT_FOUND")
}

func TestNonAdminCannotManageUsers(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	alice.do(http.MethodGet, "/api/v1/users", nil).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	alice.do(http.MethodPatch, "/api/v1/users/1", map[string]any{"plan": "premium"}).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
}
