package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func clientIPRouter(level zapcore.Level) (*gin.Engine, *observer.ObservedLogs) {
	gin.SetMode(gin.TestMode)
	core, logs := observer.New(level)
	router := gin.New()
	_ = router.SetTrustedProxies(nil)
	router.Use(ClientIPDebug(zap.New(core)))
	router.GET("/api/v1/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/main.dart.js", func(c *gin.Context) { c.Status(http.StatusOK) })
	return router, logs
}

func TestClientIPDebugLogsWhatTheProxySends(t *testing.T) {
	router, logs := clientIPRouter(zapcore.DebugLevel)

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	req.RemoteAddr = "10.0.0.5:4321"
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.7")
	req.Header.Set("CF-Connecting-IP", "203.0.113.7")
	req.Header.Set("True-Client-IP", "203.0.113.7")
	req.Header.Set("X-Real-IP", "203.0.113.8")
	router.ServeHTTP(httptest.NewRecorder(), req)

	entries := logs.FilterMessage("Client IP").All()
	if len(entries) != 1 {
		t.Fatalf("expected one Client IP entry, got %d", len(entries))
	}
	fields := entries[0].ContextMap()
	want := map[string]string{
		"remote_addr":      "10.0.0.5:4321",
		"client_ip":        "10.0.0.5",
		"x_forwarded_for":  "1.2.3.4, 203.0.113.7",
		"x_real_ip":        "203.0.113.8",
		"cf_connecting_ip": "203.0.113.7",
		"true_client_ip":   "203.0.113.7",
	}
	for k, v := range want {
		if fields[k] != v {
			t.Errorf("%s: want %q, got %q", k, v, fields[k])
		}
	}
}

func TestClientIPDebugSkipsStaticFiles(t *testing.T) {
	router, logs := clientIPRouter(zapcore.DebugLevel)
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/main.dart.js", nil))
	if logs.Len() != 0 {
		t.Errorf("expected no entries for static files, got %d", logs.Len())
	}
}

func TestClientIPDebugIsSilentAboveDebug(t *testing.T) {
	router, logs := clientIPRouter(zapcore.InfoLevel)
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/v1/health", nil))
	if logs.Len() != 0 {
		t.Errorf("expected no entries at info level, got %d", logs.Len())
	}
}
