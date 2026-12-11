package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
)

func withAdminVars(username, password string) func(*config.Config) {
	return func(c *config.Config) {
		c.AdminUsername = username
		c.AdminPassword = password
		c.AdminVarsSet = nil
		if username != "" {
			c.AdminVarsSet = append(c.AdminVarsSet, "ADMIN_USERNAME")
		}
		if password != "" {
			c.AdminVarsSet = append(c.AdminVarsSet, "ADMIN_PASSWORD")
		}
	}
}

func loginWith(api *testAPI, username, password string) *response {
	return (&client{api: api}).do(http.MethodPost, "/api/v1/sessions", map[string]string{"username": username, "password": password})
}

func TestBootstrapCreatesFirstAdmin(t *testing.T) {
	api := newEmptyTestAPI(t)
	if err := api.tryStart(newFakeGenerator()); err != nil {
		t.Fatal(err)
	}
	api.admin().do(http.MethodGet, "/api/v1/users", nil).expect(http.StatusOK)
}

func TestBootstrapRefusesMissingOrInvalidAdminVars(t *testing.T) {
	cases := map[string]struct {
		username, password string
		want               error
		mentions           string
	}{
		"username missing": {password: testPassword, want: apperrors.ErrAdminVarsMissing, mentions: "ADMIN_USERNAME"},
		"password missing": {username: testAdminUsername, want: apperrors.ErrAdminVarsMissing, mentions: "ADMIN_PASSWORD_FILE"},
		"invalid username": {username: "a-b", password: testPassword, want: apperrors.ErrInvalidAdminUsername},
		"invalid password": {username: testAdminUsername, password: "short", want: apperrors.ErrInvalidAdminPassword, mentions: "INVALID_PASSWORD"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := newEmptyTestAPI(t, withAdminVars(tc.username, tc.password))
			err := api.tryStart(newFakeGenerator())
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
			if !strings.Contains(err.Error(), tc.mentions) {
				t.Errorf("error %q should mention %q", err, tc.mentions)
			}
		})
	}
}

func TestBootstrapRefusesUsernameOfNormalUser(t *testing.T) {
	api := newEmptyTestAPI(t)
	seedUser(t, api.dbPath, testAdminUsername, false)
	if err := api.tryStart(newFakeGenerator()); !errors.Is(err, apperrors.ErrAdminUsernameTaken) {
		t.Fatalf("expected %v, got %v", apperrors.ErrAdminUsernameTaken, err)
	}

	withAdminVars("other_admin", testPassword)(api.cfg)
	api.start(newFakeGenerator())
	user := api.login(testAdminUsername)
	if me := user.do(http.MethodGet, "/api/v1/users/me", nil).expect(http.StatusOK).json(); me["is_admin"] != false {
		t.Errorf("the normal user must not become an Admin: %v", me)
	}
}

func TestServerStartsWithoutAdminVarsOnceAdminExists(t *testing.T) {
	api := newTestAPI(t, withAdminVars("", ""))
	api.admin().do(http.MethodGet, "/api/v1/users", nil).expect(http.StatusOK)
}

func TestAdminVarsAreIgnoredOnceAdminExists(t *testing.T) {
	api := newEmptyTestAPI(t)
	api.start(newFakeGenerator())

	core, logs := observer.New(zapcore.WarnLevel)
	api.log = zap.New(core)
	const changedPassword = "changed admin passphrase"
	withAdminVars("new_admin", changedPassword)(api.cfg)
	api.restart(newFakeGenerator())

	users := api.admin().do(http.MethodGet, "/api/v1/users", nil).expect(http.StatusOK).list()
	if len(users) != 1 || users[0].(map[string]any)["username"] != testAdminUsername {
		t.Errorf("expected only the original Admin, got %v", users)
	}
	loginWith(api, testAdminUsername, testPassword).expect(http.StatusCreated)
	loginWith(api, "new_admin", changedPassword).expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	loginWith(api, testAdminUsername, changedPassword).expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")

	warnings := logs.FilterMessageSnippet("ignored").All()
	if len(warnings) != 1 {
		t.Fatalf("expected one warning about the Admin vars, got %v", logs.All())
	}
	text := fmt.Sprint(warnings[0].Message, warnings[0].ContextMap())
	if !strings.Contains(text, "ADMIN_USERNAME") || !strings.Contains(text, "ADMIN_PASSWORD") {
		t.Errorf("warning should name the vars: %q", text)
	}
	if strings.Contains(text, "new_admin") || strings.Contains(text, changedPassword) {
		t.Errorf("warning must not include the values: %q", text)
	}
}
