package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSecret(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadSecret(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	cases := map[string]struct {
		value   string
		file    string
		want    string
		wantErr []string
	}{
		"plain var":            {value: "plain-value", want: "plain-value"},
		"neither":              {want: ""},
		"file":                 {file: "from-file", want: "from-file"},
		"trailing newline":     {file: "from-file\n", want: "from-file"},
		"trailing crlf":        {file: "from-file\r\n", want: "from-file"},
		"one newline only":     {file: "from-file\n\n", want: "from-file\n"},
		"other whitespace":     {file: " spaced value \t", want: " spaced value \t"},
		"both set":             {value: "v", file: "f", wantErr: []string{"TEST_SECRET", "TEST_SECRET_FILE"}},
		"empty file":           {file: "", wantErr: []string{"TEST_SECRET_FILE", "empty"}},
		"only newline in file": {file: "\n", wantErr: []string{"TEST_SECRET_FILE", "empty"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TEST_SECRET", tc.value)
			t.Setenv("TEST_SECRET_FILE", "")
			if tc.file != "" || strings.Contains(name, "file") {
				t.Setenv("TEST_SECRET_FILE", writeSecret(t, tc.file))
			}
			got, err := readSecret("TEST_SECRET")
			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				for _, part := range tc.wantErr {
					if !strings.Contains(err.Error(), part) {
						t.Errorf("error %q should mention %q", err, part)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("missing file names variable and path but not contents", func(t *testing.T) {
		t.Setenv("TEST_SECRET", "")
		t.Setenv("TEST_SECRET_FILE", missing)
		_, err := readSecret("TEST_SECRET")
		if err == nil || !strings.Contains(err.Error(), "TEST_SECRET_FILE") || !strings.Contains(err.Error(), missing) {
			t.Fatalf("expected error naming variable and path, got %v", err)
		}
	})

	t.Run("errors never include the contents", func(t *testing.T) {
		t.Setenv("TEST_SECRET", "env-secret-value")
		t.Setenv("TEST_SECRET_FILE", writeSecret(t, "file-secret-value"))
		_, err := readSecret("TEST_SECRET")
		if err == nil || strings.Contains(err.Error(), "secret-value") {
			t.Fatalf("expected an error without the secret, got %v", err)
		}
	})
}

func TestSecretsReadFromFiles(t *testing.T) {
	jwt := strings.Repeat("j", MinJWTSecretLength)
	t.Setenv("JWT_SECRET_FILE", writeSecret(t, jwt+"\n"))
	t.Setenv("ADMIN_PASSWORD_FILE", writeSecret(t, "admin password from file\n"))
	t.Setenv("GENERATION_API_KEY_FILE", writeSecret(t, "generation-key\n"))
	t.Setenv("REDIS_URL_FILE", writeSecret(t, "redis://:pw@redis:6379\n"))
	t.Setenv("DB_DRIVER", "postgres")
	t.Setenv("DATABASE_URL_FILE", writeSecret(t, "postgres://u:pw@db/skilloper\n"))
	t.Setenv("GENERATION_ENABLED", "true")
	t.Setenv("STATIC_MODE", StaticModeNone)
	t.Setenv("ADMIN_USERNAME", "admin_user")

	cfg := Load()
	if cfg.JWTSecret != jwt {
		t.Errorf("JWT_SECRET_FILE not read: %q", cfg.JWTSecret)
	}
	if cfg.AdminPassword != "admin password from file" {
		t.Errorf("ADMIN_PASSWORD_FILE not read: %q", cfg.AdminPassword)
	}
	if got := strings.Join(cfg.AdminVarsSet, ","); got != "ADMIN_USERNAME,ADMIN_PASSWORD_FILE" {
		t.Errorf("expected the Admin vars set to be named, got %q", got)
	}
	if cfg.Generation.APIKey != "generation-key" {
		t.Errorf("GENERATION_API_KEY_FILE not read: %q", cfg.Generation.APIKey)
	}
	if cfg.Redis.URL != "redis://:pw@redis:6379" {
		t.Errorf("REDIS_URL_FILE not read: %q", cfg.Redis.URL)
	}
	if cfg.DatabaseURL != "postgres://u:pw@db/skilloper" {
		t.Errorf("DATABASE_URL_FILE not read: %q", cfg.DatabaseURL)
	}
}

func TestDatabaseConfigLoadsOnItsOwn(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DB_DRIVER", "postgres")
	t.Setenv("DATABASE_URL_FILE", writeSecret(t, "postgres://u:pw@db/skilloper\n"))
	db, err := LoadDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if db.DBDriver != DBDriverPostgres || db.DatabaseURL != "postgres://u:pw@db/skilloper" {
		t.Errorf("unexpected database config: %+v", db)
	}
}

func TestTLSKeyFileIsStillAPath(t *testing.T) {
	cert := writeSecret(t, "cert")
	key := writeSecret(t, "key")
	t.Setenv("TLS_CERT_FILE", cert)
	t.Setenv("TLS_KEY_FILE", key)
	if got := parseTLSConfig(); got.CertFile != cert || got.KeyFile != key {
		t.Errorf("TLS paths changed: %+v", got)
	}
}

func TestLoadWithoutAdminVars(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("j", MinJWTSecretLength))
	t.Setenv("ADMIN_USERNAME", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ADMIN_PASSWORD_FILE", "")
	t.Setenv("STATIC_MODE", StaticModeNone)
	if cfg := Load(); cfg.AdminUsername != "" || len(cfg.AdminVarsSet) != 0 {
		t.Errorf("expected no Admin vars, got %+v", cfg.AdminVarsSet)
	}
}
