package server

import (
	"net/http"
	"testing"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
)

const (
	ipA = "203.0.113.10"
	ipB = "203.0.113.20"
)

// withTrustedProxy trusts the address httptest requests come from, so tests can set the client IP in a header.
func withTrustedProxy(header string) func(*config.Config) {
	return func(c *config.Config) {
		c.TrustedProxies = []string{"192.0.2.1"}
		c.ClientIPHeader = header
	}
}

func withLoginMaxFailures(n int) func(*config.Config) {
	return func(c *config.Config) { c.LoginMaxFailures = n }
}

func loginFrom(api *testAPI, ip, username, password string) *response {
	c := &client{api: api, ip: ip}
	return c.do(http.MethodPost, "/api/v1/sessions", map[string]string{"username": username, "password": password})
}

func TestRateLimitingIsAlwaysOn(t *testing.T) {
	api := newTestAPI(t, func(c *config.Config) { c.RateLimit.RegisterRate = "1-M" })
	api.changeSettings(map[string]any{"registration_mode": "open"})
	visitor := &client{api: api}
	signup(visitor, "new_user", "").expect(http.StatusCreated)
	signup(visitor, "new_user", "").expectError(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED")
}

func TestFailedLoginsBlockOnlyThatIPForThatUsername(t *testing.T) {
	for _, header := range []string{"", "X-Real-IP"} {
		t.Run("header "+header, func(t *testing.T) {
			api := newTestAPI(t, withTrustedProxy(header), withLoginMaxFailures(3))
			api.createUser("alice_user", false)
			api.createUser("bob_user", false)

			for range 3 {
				loginFrom(api, ipA, "alice_user", "Wrong12345").expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")
			}
			loginFrom(api, ipA, "ALICE_USER", testPassword).expectError(http.StatusTooManyRequests, "TOO_MANY_FAILED_LOGINS")
			loginFrom(api, ipB, "alice_user", testPassword).expect(http.StatusCreated)
			loginFrom(api, ipA, "bob_user", testPassword).expect(http.StatusCreated)
		})
	}
}

func TestSuccessfulLoginClearsFailedLogins(t *testing.T) {
	api := newTestAPI(t, withTrustedProxy(""), withLoginMaxFailures(3))
	api.createUser("alice_user", false)

	for range 2 {
		loginFrom(api, ipA, "alice_user", "Wrong12345").expect(http.StatusUnauthorized)
	}
	loginFrom(api, ipA, "alice_user", testPassword).expect(http.StatusCreated)
	for range 2 {
		loginFrom(api, ipA, "alice_user", "Wrong12345").expect(http.StatusUnauthorized)
	}
	loginFrom(api, ipA, "alice_user", testPassword).expect(http.StatusCreated)
}

func TestPasswordReconfirmationCountsAsFailedLogin(t *testing.T) {
	api := newTestAPI(t, withTrustedProxy(""), withLoginMaxFailures(2))
	alice := api.createUser("alice_user", false)
	alice.ip = ipA

	alice.do(http.MethodPost, "/api/v1/users/me/deletion", map[string]any{"password": "Wrong12345"}).expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	alice.do(http.MethodPut, "/api/v1/users/me/password", map[string]any{"current_password": "Wrong12345", "new_password": "another long passphrase"}).
		expectError(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	alice.do(http.MethodPost, "/api/v1/users/me/history-clearance", map[string]any{"password": testPassword}).
		expectError(http.StatusTooManyRequests, "TOO_MANY_FAILED_LOGINS")
	loginFrom(api, ipA, "alice_user", testPassword).expectError(http.StatusTooManyRequests, "TOO_MANY_FAILED_LOGINS")
	loginFrom(api, ipB, "alice_user", testPassword).expect(http.StatusCreated)
}

func TestForwardedHeaderIsIgnoredWithoutTrustedProxies(t *testing.T) {
	api := newTestAPI(t, withLoginMaxFailures(2))
	api.createUser("alice_user", false)

	for range 2 {
		loginFrom(api, ipA, "alice_user", "Wrong12345").expect(http.StatusUnauthorized)
	}
	loginFrom(api, ipB, "alice_user", testPassword).expectError(http.StatusTooManyRequests, "TOO_MANY_FAILED_LOGINS")
}
