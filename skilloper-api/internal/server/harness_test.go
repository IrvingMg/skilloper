package server

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/database"
	"github.com/irvingmg/skilloper/skilloper-api/internal/models"
)

const (
	testAdminUsername = "admin_user"
	testPassword      = "plum orchard lantern quietly"
)

type testAPI struct {
	t      *testing.T
	log    *zap.Logger
	srv    *Server
	db     *gorm.DB
	cfg    *config.Config
	dbPath string
}

func testConfig(dbPath string) *config.Config {
	return &config.Config{
		DatabaseConfig: config.DatabaseConfig{
			AppEnv:       config.EnvProduction,
			DBDriver:     config.DBDriverSQLite,
			DatabasePath: dbPath,
		},
		JWTSecret:          "test-secret-key-at-least-32-characters-long",
		JWTExpiry:          time.Hour,
		RefreshTokenExpiry: time.Hour,
		AdminUsername:      testAdminUsername,
		AdminPassword:      testPassword,
		StaticMode:         config.StaticModeNone,
		RegistrationMode:   config.RegistrationInvite,
		InviteExpiry:       48 * time.Hour,
		AllowedOrigins:     []string{"http://localhost:3001"},
		AllowedMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:     []string{"Content-Type", "Authorization"},
		RateLimit: config.RateLimitConfig{
			LoginRate:    "1000-M",
			RegisterRate: "1000-M",
			APIRate:      "10000-M",
		},
		LoginMaxFailures: 5,
		Generation: config.GenerationConfig{
			Enabled:            true,
			Provider:           config.ProviderOpenAI,
			DailyQuestionQuota: 100,
			MaxNotesBytes:      100 * 1024,
			MaxInputBytes:      150 * 1024,
			MaxQuestions:       30,
		},
	}
}

// newTestAPI builds the real server over a fresh SQLite file.
func newTestAPI(t *testing.T, opts ...func(*config.Config)) *testAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "test.db")
	cfg := testConfig(dbPath)
	for _, opt := range opts {
		opt(cfg)
	}
	seedUser(t, dbPath, testAdminUsername, true)
	api := &testAPI{t: t, log: zap.NewNop(), cfg: cfg, dbPath: dbPath}
	api.start(newFakeGenerator())
	return api
}

// newEmptyTestAPI prepares a fresh SQLite file with no Admin and doesn't start the server, so bootstrap runs.
func newEmptyTestAPI(t *testing.T, opts ...func(*config.Config)) *testAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "test.db")
	cfg := testConfig(dbPath)
	for _, opt := range opts {
		opt(cfg)
	}
	return &testAPI{t: t, log: zap.NewNop(), cfg: cfg, dbPath: dbPath}
}

// seedUser inserts a user before the server starts, with a cheap bcrypt hash so tests stay fast.
func seedUser(t *testing.T, dbPath, username string, isAdmin bool) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(dbPath+"?_foreign_keys=on"), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err := db.Create(&models.User{Username: username, PasswordHash: string(hash), IsAdmin: isAdmin}).Error; err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	_ = sqlDB.Close()
}

func (a *testAPI) start(gen *fakeGenerator) {
	a.t.Helper()
	if err := a.tryStart(gen); err != nil {
		a.t.Fatal(err)
	}
}

// tryStart builds the server and returns why it couldn't, as a failed start would.
func (a *testAPI) tryStart(gen *fakeGenerator) error {
	a.t.Helper()
	db, err := database.New(a.cfg, a.log)
	if err != nil {
		return err
	}
	srv := New(a.cfg, db, a.log)
	srv.SetQuizGenerator(gen)
	if err := srv.Initialize(); err != nil {
		return err
	}
	a.srv = srv
	a.db = db
	a.t.Cleanup(func() {
		gen.releaseAll()
		srv.WaitForGenerations()
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return nil
}

// restart simulates a process restart over the same database file.
func (a *testAPI) restart(gen *fakeGenerator) {
	a.start(gen)
}

func (a *testAPI) generator() *fakeGenerator {
	return a.srv.quizGenerator.(*fakeGenerator)
}

// createUser inserts a Free or Premium user with a cheap hash and returns a logged-in client.
func (a *testAPI) createUser(username string, premium bool) *client {
	a.t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	plan := models.PlanFree
	if premium {
		plan = models.PlanPremium
	}
	if err := a.db.Create(&models.User{Username: username, PasswordHash: string(hash), Plan: plan}).Error; err != nil {
		a.t.Fatal(err)
	}
	return a.login(username)
}

func (a *testAPI) admin() *client {
	return a.login(testAdminUsername)
}

func (a *testAPI) login(username string) *client {
	a.t.Helper()
	c := &client{api: a}
	res := c.do(http.MethodPost, "/api/v1/sessions", map[string]string{"username": username, "password": testPassword})
	res.expect(http.StatusCreated)
	c.token = res.json()["token"].(string)
	return c
}

type client struct {
	api   *testAPI
	token string
	// ip is sent as the client IP in the forwarded-for header (or CLIENT_IP_HEADER), for tests that trust a proxy.
	ip string
}

type response struct {
	t    *testing.T
	Code int
	Body []byte
}

func (c *client) do(method, path string, body any) *response {
	c.api.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.api.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	return c.send(req)
}

func (c *client) upload(path, filename string, content []byte) *response {
	c.api.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		c.api.t.Fatal(err)
	}
	_, _ = part.Write(content)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return c.send(req)
}

func (c *client) send(req *http.Request) *response {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.ip != "" {
		header := c.api.cfg.ClientIPHeader
		if header == "" {
			header = "X-Forwarded-For"
		}
		req.Header.Set(header, c.ip)
	}
	rec := httptest.NewRecorder()
	c.api.srv.router.ServeHTTP(rec, req)
	return &response{t: c.api.t, Code: rec.Code, Body: rec.Body.Bytes()}
}

func (r *response) expect(code int) *response {
	r.t.Helper()
	if r.Code != code {
		r.t.Fatalf("expected status %d, got %d: %s", code, r.Code, r.Body)
	}
	return r
}

func (r *response) expectError(code int, errCode string) {
	r.t.Helper()
	r.expect(code)
	if got := r.json()["code"]; got != errCode {
		r.t.Fatalf("expected error code %s, got %v: %s", errCode, got, r.Body)
	}
}

func (r *response) json() map[string]any {
	r.t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		r.t.Fatalf("invalid JSON %q: %v", r.Body, err)
	}
	return m
}

func (r *response) list() []any {
	r.t.Helper()
	var l []any
	if err := json.Unmarshal(r.Body, &l); err != nil {
		r.t.Fatalf("invalid JSON list %q: %v", r.Body, err)
	}
	return l
}
