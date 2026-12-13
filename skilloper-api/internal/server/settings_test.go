package server

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
)

const settingsPath = "/api/v1/settings"

func TestNewServerHasDefaultSettings(t *testing.T) {
	api := newTestAPI(t)
	got := api.admin().do(http.MethodGet, settingsPath, nil).expect(http.StatusOK).json()
	want := map[string]any{
		"provider":                 "OpenAI",
		"model":                    "gpt-4.1-mini",
		"daily_question_quota":     float64(100),
		"max_generation_questions": float64(30),
		"max_study_notes_kb":       float64(100),
		"registration_mode":        "invite",
		"invite_expiry_hours":      float64(48),
		"generation_available":     true,
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s: expected %v, got %v", key, value, got[key])
		}
	}
}

func withoutAPIKey(c *config.Config) { c.Generation.APIKey = "" }

// useSmallestPromptCap sets the Study Notes limit to 1 KB, so the prompt cap is 51 KB.
func (a *testAPI) useSmallestPromptCap() {
	a.changeSettings(map[string]any{"max_study_notes_kb": 1})
}

func (a *testAPI) changeSettings(changes map[string]any) {
	a.t.Helper()
	a.admin().do(http.MethodPatch, settingsPath, changes).expect(http.StatusOK)
}

func TestSettingsSayGenerationIsUnavailableWithoutAKey(t *testing.T) {
	api := newTestAPI(t, withoutAPIKey)
	got := api.admin().do(http.MethodGet, settingsPath, nil).expect(http.StatusOK).json()
	if got["generation_available"] != false || got["provider"] != "OpenAI" {
		t.Errorf("expected the Provider named and Generation unavailable: %v", got)
	}
}

func TestSettingsRangesAreChecked(t *testing.T) {
	ranges := []struct {
		field     string
		low, high int
		message   string
	}{
		{"daily_question_quota", 0, 10000, "daily_question_quota must be between 0 and 10000"},
		{"max_generation_questions", 1, 100, "max_generation_questions must be between 1 and 100"},
		{"max_study_notes_kb", 1, 500, "max_study_notes_kb must be between 1 and 500"},
		{"invite_expiry_hours", 1, 720, "invite_expiry_hours must be between 1 and 720"},
	}
	api := newTestAPI(t)
	admin := api.admin()
	for _, r := range ranges {
		for _, ok := range []int{r.low, r.high} {
			got := admin.do(http.MethodPatch, settingsPath, map[string]any{r.field: ok}).expect(http.StatusOK).json()
			if got[r.field] != float64(ok) {
				t.Errorf("%s=%d: expected it saved, got %v", r.field, ok, got)
			}
		}
		for _, bad := range []int{r.low - 1, r.high + 1} {
			res := admin.do(http.MethodPatch, settingsPath, map[string]any{r.field: bad})
			res.expectError(http.StatusBadRequest, "INVALID_SETTING")
			if msg := res.json()["error"]; msg != r.message {
				t.Errorf("%s=%d: expected %q, got %v", r.field, bad, r.message, msg)
			}
		}
	}

	for _, mode := range []string{"invite", "open", "closed"} {
		admin.do(http.MethodPatch, settingsPath, map[string]any{"registration_mode": mode}).expect(http.StatusOK)
	}
	res := admin.do(http.MethodPatch, settingsPath, map[string]any{"registration_mode": "public"})
	res.expectError(http.StatusBadRequest, "INVALID_SETTING")
	if msg := res.json()["error"]; msg != "registration_mode must be invite, open or closed" {
		t.Errorf("unexpected message %v", msg)
	}
}

func TestSettingsUpdateIsPartialAndAllOrNothing(t *testing.T) {
	api := newTestAPI(t)
	admin := api.admin()

	got := admin.do(http.MethodPatch, settingsPath, map[string]any{"daily_question_quota": 40}).expect(http.StatusOK).json()
	if got["daily_question_quota"] != float64(40) || got["max_generation_questions"] != float64(30) || got["registration_mode"] != "invite" {
		t.Errorf("a partial update changes only its fields: %v", got)
	}

	admin.do(http.MethodPatch, settingsPath, map[string]any{"daily_question_quota": 50, "max_generation_questions": 0}).
		expectError(http.StatusBadRequest, "INVALID_SETTING")
	got = admin.do(http.MethodGet, settingsPath, nil).expect(http.StatusOK).json()
	if got["daily_question_quota"] != float64(40) || got["max_generation_questions"] != float64(30) {
		t.Errorf("an update with one invalid field changes nothing: %v", got)
	}
}

func TestSettingsSurviveARestart(t *testing.T) {
	api := newTestAPI(t)
	api.changeSettings(map[string]any{"daily_question_quota": 7})
	api.restart(newFakeGenerator())
	got := api.admin().do(http.MethodGet, settingsPath, nil).expect(http.StatusOK).json()
	if got["daily_question_quota"] != float64(7) {
		t.Errorf("expected the saved Quota after a restart, got %v", got)
	}
}

func TestSettingsAreAdminOnly(t *testing.T) {
	api := newTestAPI(t)
	user := api.createUser("premium_user", true)
	user.do(http.MethodGet, settingsPath, nil).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
	user.do(http.MethodPatch, settingsPath, map[string]any{"daily_question_quota": 1}).expectError(http.StatusForbidden, "ADMIN_REQUIRED")
}

func TestRefusedModelIsNotSaved(t *testing.T) {
	api := newTestAPI(t)
	api.generator().refusesModel("gpt-typo", "model gpt-typo does not exist")

	res := api.admin().do(http.MethodPatch, settingsPath, map[string]any{"model": "gpt-typo", "daily_question_quota": 5})
	res.expectError(http.StatusBadRequest, "INVALID_MODEL")
	if msg := res.json()["error"].(string); !strings.Contains(msg, "model gpt-typo does not exist") {
		t.Errorf("the error should carry the Provider's message: %s", msg)
	}
	got := api.admin().do(http.MethodGet, settingsPath, nil).expect(http.StatusOK).json()
	if got["model"] != "gpt-4.1-mini" || got["daily_question_quota"] != float64(100) {
		t.Errorf("a refused model saves nothing: %v", got)
	}
}

func TestAcceptedModelIsUsedByTheNextGeneration(t *testing.T) {
	api := newTestAPI(t)
	api.changeSettings(map[string]any{"model": "gpt-5"})
	alice := api.createUser("alice_user", true)
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 1)))
	if got := api.generator().lastModel(); got != "gpt-5" {
		t.Errorf("expected the Generation to use gpt-5, got %q", got)
	}
}

func TestRunningGenerationKeepsItsModel(t *testing.T) {
	api := newTestAPI(t)
	gen := blockingGenerator()
	api.restart(gen)
	alice := api.createUser("alice_user", true)
	id := startGeneration(t, alice, newGeneration(studyNotes, 1))
	<-gen.started
	api.changeSettings(map[string]any{"model": "gpt-5", "max_generation_questions": 1})
	gen.releaseAll()
	if g := waitForGeneration(t, alice, id); g["status"] != "completed" {
		t.Errorf("a settings change never breaks a running Generation: %v", g)
	}
	if got := gen.lastModel(); got != "gpt-4.1-mini" {
		t.Errorf("the running Generation keeps the model it started with, got %q", got)
	}
}

func TestNextGenerationFollowsChangedLimits(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", true)
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(strings.Repeat("x", 2000), 30)))

	api.changeSettings(map[string]any{"max_generation_questions": 5, "max_study_notes_kb": 1, "daily_question_quota": 34})
	res := alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 6))
	res.expectError(http.StatusBadRequest, "INVALID_QUESTION_COUNT")
	if msg := res.json()["error"]; msg != "question_count must be between 1 and 5" {
		t.Errorf("the refusal should name the new limit: %v", msg)
	}
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(strings.Repeat("x", 2000), 1)).
		expectError(http.StatusBadRequest, "STUDY_NOTES_TOO_LARGE")
	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 5)).
		expectError(http.StatusTooManyRequests, "GENERATION_QUOTA_EXCEEDED")
	waitForGeneration(t, alice, startGeneration(t, alice, newGeneration(studyNotes, 4)))
}

func TestZeroQuotaPausesGenerationForAllButAdmins(t *testing.T) {
	api := newTestAPI(t)
	api.changeSettings(map[string]any{"daily_question_quota": 0})
	alice := api.createUser("alice_user", true)

	alice.do(http.MethodPost, "/api/v1/generations", newGeneration(studyNotes, 1)).
		expectError(http.StatusTooManyRequests, "GENERATION_QUOTA_EXCEEDED")
	quota := alice.do(http.MethodGet, "/api/v1/generations/quota", nil).expect(http.StatusOK).json()
	if quota["remaining"] != 0.0 || quota["limit"] != 0.0 {
		t.Errorf("a Quota of 0 leaves nothing: %v", quota)
	}

	admin := api.admin()
	waitForGeneration(t, admin, startGeneration(t, admin, newGeneration(studyNotes, 3)))
}

func TestNewInvitesUseTheCurrentExpiry(t *testing.T) {
	api := newTestAPI(t)
	admin := api.admin()
	expiresIn := func(invite map[string]any) time.Duration {
		t.Helper()
		at, err := time.Parse(time.RFC3339, invite["expires_at"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return time.Until(at)
	}

	before := createInvite(t, admin, "")
	api.changeSettings(map[string]any{"invite_expiry_hours": 2})
	after := createInvite(t, admin, "")

	if d := expiresIn(after); d < time.Hour+59*time.Minute || d > 2*time.Hour {
		t.Errorf("a new Invite lasts 2 hours, got %v", d)
	}
	for _, inv := range admin.do(http.MethodGet, "/api/v1/invites", nil).expect(http.StatusOK).list() {
		inv := inv.(map[string]any)
		if inv["id"] == before["id"] {
			if d := expiresIn(inv); d < 47*time.Hour {
				t.Errorf("an existing Invite keeps its 48 hours, got %v", d)
			}
			return
		}
	}
	t.Error("the Invite created before the change should still be pending")
}

func TestUserPayloadCarriesCurrentLimits(t *testing.T) {
	api := newTestAPI(t)
	api.createUser("premium_user", true)
	api.createUser("plain_user", false)
	api.changeSettings(map[string]any{"max_generation_questions": 12, "max_study_notes_kb": 250})

	for username, provider := range map[string]any{"premium_user": "OpenAI", "plain_user": nil} {
		login := loginWith(api, username, testPassword).expect(http.StatusCreated).json()["user"].(map[string]any)
		me := api.login(username).do(http.MethodGet, "/api/v1/users/me", nil).expect(http.StatusOK).json()
		for source, user := range map[string]map[string]any{"login": login, "current user": me} {
			if user["max_generation_questions"] != 12.0 || user["max_study_notes_kb"] != 250.0 {
				t.Errorf("%s for %s should carry the current limits: %v", source, username, user)
			}
			if user["generation_provider"] != provider {
				t.Errorf("%s for %s: expected provider %v, got %v", source, username, provider, user["generation_provider"])
			}
		}
	}
}
