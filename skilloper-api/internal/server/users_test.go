package server

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
)

func canGenerate(t *testing.T, c *client) any {
	t.Helper()
	return c.do(http.MethodGet, "/api/v1/users/me", nil).expect(http.StatusOK).json()["can_generate"]
}

func TestCurrentUserReportsCanGenerate(t *testing.T) {
	api := newTestAPI(t)
	if got := canGenerate(t, api.admin()); got != true {
		t.Errorf("admins can always generate, got %v", got)
	}
	if got := canGenerate(t, api.createUser("plain_user", false)); got != false {
		t.Errorf("expected false, got %v", got)
	}
	if got := canGenerate(t, api.createUser("granted_user", true)); got != true {
		t.Errorf("expected true, got %v", got)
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

func TestAdminManagesGenerationAccess(t *testing.T) {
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
			if m["is_admin"] != false || m["can_generate"] != false {
				t.Errorf("unexpected alice entry: %v", m)
			}
		}
		if _, leaks := m["password_hash"]; leaks {
			t.Errorf("user list leaks password hash")
		}
	}

	res := admin.do(http.MethodPatch, fmt.Sprintf("/api/v1/users/%v", aliceID), map[string]any{"can_generate": true}).expect(http.StatusOK)
	if res.json()["can_generate"] != true {
		t.Errorf("expected updated user, got %s", res.Body)
	}
	if got := canGenerate(t, alice); got != true {
		t.Errorf("alice should now be able to generate, got %v", got)
	}

	admin.do(http.MethodPatch, "/api/v1/users/9999", map[string]any{"can_generate": true}).expectError(http.StatusNotFound, "USER_NOT_FOUND")
}

func TestNonAdminCannotManageUsers(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)

	alice.do(http.MethodGet, "/api/v1/users", nil).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	alice.do(http.MethodPatch, "/api/v1/users/1", map[string]any{"can_generate": false}).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
}
