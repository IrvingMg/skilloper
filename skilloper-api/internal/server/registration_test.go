package server

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const newPassword = "signup passphrase for testing"

func signup(c *client, username, inviteCode string) *response {
	body := map[string]any{"username": username, "password": newPassword}
	if inviteCode != "" {
		body["invite_code"] = inviteCode
	}
	return c.do(http.MethodPost, "/api/v1/users", body)
}

func withRegistrationMode(mode string) func(*config.Config) {
	return func(c *config.Config) { c.RegistrationMode = mode }
}

func TestRegistrationModeIsPublic(t *testing.T) {
	for _, mode := range []string{config.RegistrationInvite, config.RegistrationOpen, config.RegistrationClosed} {
		api := newTestAPI(t, withRegistrationMode(mode))
		got := (&client{api: api}).do(http.MethodGet, "/api/v1/registration", nil).expect(http.StatusOK).json()
		if got["mode"] != mode {
			t.Errorf("expected mode %s, got %v", mode, got)
		}
	}
}

func TestClosedRegistrationRefusesSignup(t *testing.T) {
	api := newTestAPI(t, withRegistrationMode(config.RegistrationClosed))
	signup(&client{api: api}, "new_user", "").expectError(http.StatusForbidden, "REGISTRATION_CLOSED")
}

func TestOpenRegistrationCreatesFreeAccounts(t *testing.T) {
	api := newTestAPI(t, withRegistrationMode(config.RegistrationOpen))
	res := signup(&client{api: api}, "new_user", "WHATEVER").expect(http.StatusCreated).json()
	if res["user"].(map[string]any)["plan"] != "free" {
		t.Errorf("open signup makes Free accounts: %v", res)
	}
}

func createInvite(t *testing.T, admin *client, plan string) map[string]any {
	t.Helper()
	body := map[string]any{}
	if plan != "" {
		body["plan"] = plan
	}
	return admin.do(http.MethodPost, "/api/v1/invites", body).expect(http.StatusCreated).json()
}

func pendingInviteIDs(t *testing.T, admin *client) []any {
	t.Helper()
	invites := admin.do(http.MethodGet, "/api/v1/invites", nil).expect(http.StatusOK).list()
	ids := make([]any, 0, len(invites))
	for _, inv := range invites {
		ids = append(ids, inv.(map[string]any)["id"])
	}
	return ids
}

var inviteCodePattern = regexp.MustCompile(`^[A-HJKMNP-Z2-9]{4}-[A-HJKMNP-Z2-9]{4}-[A-HJKMNP-Z2-9]{4}$`)

func TestInviteCreatesAccountWithItsPlanOnce(t *testing.T) {
	api := newTestAPI(t)
	admin := api.admin()
	visitor := &client{api: api}

	invite := createInvite(t, admin, "premium")
	code := invite["code"].(string)
	if !inviteCodePattern.MatchString(code) || invite["plan"] != "premium" {
		t.Fatalf("unexpected invite: %v", invite)
	}
	expires, err := time.Parse(time.RFC3339, invite["expires_at"].(string))
	if err != nil || expires.Before(time.Now().Add(47*time.Hour)) || expires.After(time.Now().Add(49*time.Hour)) {
		t.Errorf("invites expire after 48 hours: %v", invite["expires_at"])
	}
	if ids := pendingInviteIDs(t, admin); len(ids) != 1 || ids[0] != invite["id"] {
		t.Errorf("expected the invite pending, got %v", ids)
	}

	typed := strings.ToLower(strings.ReplaceAll(code, "-", ""))
	res := signup(visitor, "invited_user", typed).expect(http.StatusCreated).json()
	if res["user"].(map[string]any)["plan"] != "premium" {
		t.Errorf("the account gets the invite's Plan: %v", res)
	}
	if ids := pendingInviteIDs(t, admin); len(ids) != 0 {
		t.Errorf("a used invite is no longer pending: %v", ids)
	}
	signup(visitor, "second_user", code).expectError(http.StatusBadRequest, "INVALID_INVITE")

	free := createInvite(t, admin, "")
	res = signup(visitor, "free_user", free["code"].(string)).expect(http.StatusCreated).json()
	if res["user"].(map[string]any)["plan"] != "free" {
		t.Errorf("invites give Free by default: %v", res)
	}
}

func TestEveryBadInviteGetsTheSameError(t *testing.T) {
	api := newTestAPI(t)
	admin := api.admin()
	visitor := &client{api: api}

	expired := createInvite(t, admin, "")
	api.db.Exec("UPDATE invites SET expires_at = ? WHERE id = ?", time.Now().Add(-time.Minute), expired["id"])
	revoked := createInvite(t, admin, "")
	admin.do(http.MethodPost, fmt.Sprintf("/api/v1/invites/%v/revocation", revoked["id"]), nil).expect(http.StatusNoContent)

	for name, code := range map[string]string{
		"missing": "", "wrong": "AAAA-BBBB-CCCC", "expired": expired["code"].(string), "revoked": revoked["code"].(string),
	} {
		t.Run(name, func(t *testing.T) {
			signup(visitor, "some_user", code).expectError(http.StatusBadRequest, "INVALID_INVITE")
		})
	}
	if ids := pendingInviteIDs(t, admin); len(ids) != 0 {
		t.Errorf("expired and revoked invites are not pending: %v", ids)
	}
	admin.do(http.MethodPost, fmt.Sprintf("/api/v1/invites/%v/revocation", revoked["id"]), nil).expectError(http.StatusNotFound, "INVITE_NOT_FOUND")
}

func TestInviteStaysValidWhenSignupFails(t *testing.T) {
	api := newTestAPI(t)
	invite := createInvite(t, api.admin(), "")
	visitor := &client{api: api}

	visitor.do(http.MethodPost, "/api/v1/users", map[string]any{"username": "new_user", "password": "weak", "invite_code": invite["code"]}).
		expectError(http.StatusBadRequest, "INVALID_PASSWORD")
	signup(visitor, testAdminUsername, invite["code"].(string)).expectError(http.StatusConflict, "USERNAME_TAKEN")
	signup(visitor, "new_user", invite["code"].(string)).expect(http.StatusCreated)
}

func TestOneInviteCreatesOneAccountEvenAtOnce(t *testing.T) {
	api := newTestAPI(t)
	code := createInvite(t, api.admin(), "")["code"].(string)

	codes := make(chan int, 2)
	for _, username := range []string{"first_user", "second_user"} {
		go func() { codes <- signup(&client{api: api}, username, code).Code }()
	}
	created := 0
	for range 2 {
		switch c := <-codes; c {
		case http.StatusCreated:
			created++
		case http.StatusBadRequest:
		default:
			t.Errorf("unexpected status %d", c)
		}
	}
	if created != 1 {
		t.Errorf("expected exactly one account, got %d", created)
	}
}

func TestInvitesAreAdminOnly(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	alice.do(http.MethodPost, "/api/v1/invites", map[string]any{}).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	alice.do(http.MethodGet, "/api/v1/invites", nil).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	alice.do(http.MethodPost, "/api/v1/invites/1/revocation", nil).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	api.admin().do(http.MethodPost, "/api/v1/invites", map[string]any{"plan": "gold"}).expectError(http.StatusBadRequest, "INVALID_PLAN")
}

func TestDeletingAccountUnlinksItsInvite(t *testing.T) {
	api := newTestAPI(t)
	invite := createInvite(t, api.admin(), "premium")
	res := signup(&client{api: api}, "invited_user", invite["code"].(string)).expect(http.StatusCreated).json()
	user := &client{api: api, token: res["token"].(string)}
	user.do(http.MethodPost, "/api/v1/users/me/deletion", map[string]any{"password": newPassword}).expect(http.StatusOK)

	var stored models.Invite
	if err := api.db.First(&stored, invite["id"]).Error; err != nil {
		t.Fatalf("the invite is kept: %v", err)
	}
	if stored.UsedByID != nil || stored.UsedAt == nil || stored.Plan != "premium" {
		t.Errorf("expected the invite kept as used but no longer pointing to the account: %+v", stored)
	}
}
