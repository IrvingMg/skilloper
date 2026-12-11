package server

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestStaticFileHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte("<html>index</html>"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "app.js"), []byte("console.log('app')"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(tmpDir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "assets", "style.css"), []byte("body{}"), 0644); err != nil {
		t.Fatal(err)
	}

	s := &Server{}
	handler := s.dirFileHandler(tmpDir)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectedCache  string
		checkBody      string
	}{
		{
			name:           "serve index.html",
			path:           "/",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
			checkBody:      "<html>index</html>",
		},
		{
			name:           "serve index.html explicitly",
			path:           "/index.html",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "serve js, revalidated",
			path:           "/app.js",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache",
		},
		{
			name:           "serve nested css, revalidated",
			path:           "/assets/style.css",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache",
		},
		{
			name:           "SPA fallback for unknown route",
			path:           "/dashboard",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
			checkBody:      "<html>index</html>",
		},
		{
			name:           "SPA fallback for nested route",
			path:           "/quiz/123",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "404 for missing file with extension",
			path:           "/missing.js",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "404 for API routes",
			path:           "/api/v1/users",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.path, nil)

			handler(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedCache != "" {
				cache := w.Header().Get("Cache-Control")
				if cache != tt.expectedCache {
					t.Errorf("expected Cache-Control %q, got %q", tt.expectedCache, cache)
				}
			}

			if tt.checkBody != "" && w.Body.String() != tt.checkBody {
				t.Errorf("expected body %q, got %q", tt.checkBody, w.Body.String())
			}
		})
	}
}

func TestStaticFileHandler_PathTraversal(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpDir := t.TempDir()
	staticDir := filepath.Join(tmpDir, "static")
	secretDir := filepath.Join(tmpDir, "secret")

	if err := os.Mkdir(staticDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(secretDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("public"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretDir, "secret.txt"), []byte("secret data"), 0644); err != nil {
		t.Fatal(err)
	}

	s := &Server{}
	handler := s.dirFileHandler(staticDir)

	traversalPaths := []string{
		"/../secret/secret.txt",
		"/..%2fsecret/secret.txt",
		"/../../../etc/passwd",
		"/static/../secret/secret.txt",
		"/..",
		"/./../../secret/secret.txt",
	}

	for _, path := range traversalPaths {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", path, nil)

			handler(c)

			if w.Code != http.StatusNotFound && w.Code != http.StatusOK && w.Code != http.StatusBadRequest {
				t.Errorf("expected 400, 404, or 200 (index fallback), got %d", w.Code)
			}

			if w.Body.String() == "secret data" {
				t.Errorf("path traversal succeeded for %s - secret data exposed", path)
			}
		})
	}
}

func TestSetCacheHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{}

	tests := []struct {
		path     string
		expected string
	}{
		{"/", "no-cache, no-store, must-revalidate"},
		{"/index.html", "no-cache, no-store, must-revalidate"},
		{"/main.js", "no-cache"},
		{"/style.css", "no-cache"},
		{"/font.woff2", "no-cache"},
		{"/image.png", "no-cache"},
		{"/image.jpg", "no-cache"},
		{"/icon.svg", "no-cache"},
		{"/app.wasm", "no-cache"},
		{"/data.json", "no-cache"},
		{"/manifest.webmanifest", "no-cache"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			s.setCacheHeaders(c, tt.path)

			cache := w.Header().Get("Cache-Control")
			if cache != tt.expected {
				t.Errorf("path %s: expected %q, got %q", tt.path, tt.expected, cache)
			}
		})
	}
}

func TestEmbeddedFileHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockFS := fstest.MapFS{
		"index.html":       {Data: []byte("<html>embedded</html>")},
		"app.js":           {Data: []byte("console.log('embedded')")},
		"assets/style.css": {Data: []byte("body{}")},
	}

	s := &Server{}
	handler := s.embeddedFileHandler(mockFS)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectedCache  string
	}{
		{
			name:           "serve index.html at root",
			path:           "/",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "serve index.html explicitly",
			path:           "/index.html",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "serve js, revalidated",
			path:           "/app.js",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache",
		},
		{
			name:           "serve nested css",
			path:           "/assets/style.css",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache",
		},
		{
			name:           "SPA fallback for unknown route",
			path:           "/dashboard",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "SPA fallback for nested route",
			path:           "/quiz/123",
			expectedStatus: http.StatusOK,
			expectedCache:  "no-cache, no-store, must-revalidate",
		},
		{
			name:           "404 for missing file with extension",
			path:           "/missing.js",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "404 for API routes",
			path:           "/api/v1/users",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.path, nil)

			handler(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedCache != "" {
				cache := w.Header().Get("Cache-Control")
				if cache != tt.expectedCache {
					t.Errorf("expected Cache-Control %q, got %q", tt.expectedCache, cache)
				}
			}
		})
	}
}

func gzipped(t *testing.T, data string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func serveEmbedded(handler gin.HandlerFunc, path string, headers map[string]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", path, nil)
	for k, v := range headers {
		c.Request.Header.Set(k, v)
	}
	handler(c)
	c.Writer.WriteHeaderNow()
	return w
}

func TestEmbeddedFileHandler_ETagRevalidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{}
	handler := s.embeddedFileHandler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		"main.js":    {Data: []byte("console.log('v1')")},
	})

	first := serveEmbedded(handler, "/main.js", nil)
	etag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || etag == "" {
		t.Fatalf("expected 200 with an ETag, got %d and %q", first.Code, etag)
	}

	again := serveEmbedded(handler, "/main.js", map[string]string{"If-None-Match": etag})
	if again.Code != http.StatusNotModified {
		t.Errorf("expected 304 for a matching ETag, got %d", again.Code)
	}

	changed := s.embeddedFileHandler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		"main.js":    {Data: []byte("console.log('v2')")},
	})
	if w := serveEmbedded(changed, "/main.js", map[string]string{"If-None-Match": etag}); w.Code != http.StatusOK {
		t.Errorf("expected 200 after the file changed, got %d", w.Code)
	}
}

func TestEmbeddedFileHandler_Gzip(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gz := gzipped(t, "console.log('app')")
	s := &Server{}
	handler := s.embeddedFileHandler(fstest.MapFS{
		"index.html": {Data: []byte("<html></html>")},
		"app.js":     {Data: []byte("console.log('app')")},
		"app.js.gz":  {Data: gz},
		"plain.js":   {Data: []byte("console.log('plain')")},
	})

	w := serveEmbedded(handler, "/app.js", map[string]string{"Accept-Encoding": "gzip, br"})
	if w.Header().Get("Content-Encoding") != "gzip" || !bytes.Equal(w.Body.Bytes(), gz) {
		t.Errorf("expected the gzipped file, got encoding %q", w.Header().Get("Content-Encoding"))
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/javascript; charset=utf-8" {
		t.Errorf("expected the original file's content type, got %q", ct)
	}
	if w.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("expected Vary: Accept-Encoding, got %q", w.Header().Get("Vary"))
	}
	if w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("expected no-cache, got %q", w.Header().Get("Cache-Control"))
	}

	plainETag := serveEmbedded(handler, "/app.js", nil)
	if plainETag.Header().Get("Content-Encoding") != "" || plainETag.Body.String() != "console.log('app')" {
		t.Errorf("expected the uncompressed file without Accept-Encoding")
	}
	if plainETag.Header().Get("ETag") == w.Header().Get("ETag") {
		t.Errorf("gzipped and plain responses must have different ETags")
	}

	if w := serveEmbedded(handler, "/plain.js", map[string]string{"Accept-Encoding": "gzip"}); w.Header().Get("Content-Encoding") != "" {
		t.Errorf("expected no Content-Encoding when there is no .gz file")
	}
}
