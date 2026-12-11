package server

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/cli"
	apperrors "github.com/irvingmg/skilloper/skilloper-api/internal/errors"
)

const resetPassword = "a freshly reset passphrase"

func (a *testAPI) resetPassword(username, input string, terminal bool) (string, error) {
	a.t.Helper()
	var out bytes.Buffer
	err := cli.ResetPassword(a.cfg.DatabaseConfig, username, strings.NewReader(input), &out, terminal)
	return out.String(), err
}

func TestResetPasswordEndsSessionsAndSetsNewPassword(t *testing.T) {
	api := newTestAPI(t)
	alice := api.createUser("alice_user", false)

	out, err := api.resetPassword("alice_user", resetPassword+"\n", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "alice_user") || strings.Contains(out, resetPassword) {
		t.Errorf("output should name the user and not the password: %q", out)
	}
	if strings.Count(strings.TrimSpace(out), "\n") != 0 {
		t.Errorf("expected a single line, got %q", out)
	}

	loginWith(api, "alice_user", testPassword).expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	loginWith(api, "alice_user", resetPassword).expect(http.StatusCreated)
	alice.do(http.MethodGet, "/api/v1/users/me", nil).expectError(http.StatusUnauthorized, "INVALID_TOKEN")
}

func TestResetPasswordMatchesUsernameLikeLogin(t *testing.T) {
	api := newTestAPI(t)
	if _, err := api.resetPassword("Admin_User", resetPassword+"\r\n", false); err != nil {
		t.Fatal(err)
	}
	loginWith(api, testAdminUsername, resetPassword).expect(http.StatusCreated)
}

func TestResetPasswordInTerminalAsksTwice(t *testing.T) {
	api := newTestAPI(t)
	out, err := api.resetPassword(testAdminUsername, resetPassword+"\n"+resetPassword+"\n", true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, resetPassword) {
		t.Errorf("the password must not be shown: %q", out)
	}
	loginWith(api, testAdminUsername, resetPassword).expect(http.StatusCreated)
}

func TestResetPasswordFailuresKeepTheOldPassword(t *testing.T) {
	cases := map[string]struct {
		username, input string
		terminal        bool
		want            error
	}{
		"unknown user":       {username: "nobody_here", input: resetPassword + "\n", want: apperrors.ErrUserNotFound},
		"breaks the rules":   {username: testAdminUsername, input: "short\n", want: apperrors.ErrInvalidPassword},
		"passwords differ":   {username: testAdminUsername, input: resetPassword + "\nanother different passphrase\n", terminal: true, want: cli.ErrPasswordsDiffer},
		"no password at all": {username: testAdminUsername, input: "", want: apperrors.ErrInvalidPassword},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := newTestAPI(t)
			if _, err := api.resetPassword(tc.username, tc.input, tc.terminal); !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
			loginWith(api, testAdminUsername, testPassword).expect(http.StatusCreated)
		})
	}
}

func TestResetPasswordRefusesAMissingDatabase(t *testing.T) {
	dbConfig := testConfig(filepath.Join(t.TempDir(), "missing.db")).DatabaseConfig
	err := cli.ResetPassword(dbConfig, testAdminUsername, strings.NewReader(resetPassword+"\n"), &bytes.Buffer{}, false)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_PATH") {
		t.Fatalf("expected an error naming DATABASE_PATH, got %v", err)
	}
	if _, statErr := os.Stat(dbConfig.DatabasePath); statErr == nil {
		t.Error("the command must not create a database file")
	}
}
