package router

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/config"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

type fakePool struct{ pingErr error }

func (f *fakePool) Ping(context.Context) error { return f.pingErr }
func (f *fakePool) Close()                     {}

func testConfig() config.Config {
	return config.Config{
		App:      config.App{Environment: "test"},
		Database: config.Database{ConnectTimeout: 50 * time.Millisecond},
		CORS:     config.CORS{AllowedOrigins: []string{"https://www.example.com"}},
		HTTP: config.HTTP{
			RequestTimeout: time.Second, MaxRequestBytes: 32,
			RateLimit: 100, RateLimitWindow: time.Minute,
		},
	}
}

func testRouter(pool *fakePool, mutate func(*config.Config)) *gin.Engine {
	cfg := testConfig()
	if mutate != nil {
		mutate(&cfg)
	}
	return New(Dependencies{
		Config: cfg, Database: pool,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func perform(engine http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	return recorder
}

func decodeFailure(t *testing.T, recorder *httptest.ResponseRecorder) response.Failure {
	t.Helper()
	var result response.Failure
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, recorder.Body.String())
	}
	return result
}

func TestHealthEndpoint(t *testing.T) {
	recorder := perform(testRouter(&fakePool{}, nil), http.MethodGet, "/api/v1/health", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestReadinessBehavior(t *testing.T) {
	t.Run("ready", func(t *testing.T) {
		recorder := perform(testRouter(&fakePool{}, nil), http.MethodGet, "/api/v1/readiness", "", nil)
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
		}
	})
	t.Run("database unavailable", func(t *testing.T) {
		recorder := perform(testRouter(&fakePool{pingErr: errors.New("secret database details")}, nil), http.MethodGet, "/api/v1/readiness", "", nil)
		if recorder.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
		}
		if strings.Contains(recorder.Body.String(), "secret database details") {
			t.Fatal("readiness response leaked dependency error")
		}
		if decodeFailure(t, recorder).Error.Code != "service_unavailable" {
			t.Fatalf("unexpected response: %s", recorder.Body.String())
		}
	})
}

func TestRequestIDCreatedAndAccepted(t *testing.T) {
	engine := testRouter(&fakePool{}, nil)
	generated := perform(engine, http.MethodGet, "/api/v1/health", "", nil)
	if generated.Header().Get("X-Request-ID") == "" {
		t.Fatal("request ID was not generated")
	}
	provided := perform(engine, http.MethodGet, "/api/v1/health", "", map[string]string{"X-Request-ID": "client-request-123"})
	if got := provided.Header().Get("X-Request-ID"); got != "client-request-123" {
		t.Fatalf("request ID = %q", got)
	}
}

func TestRecoveryFromPanic(t *testing.T) {
	engine := testRouter(&fakePool{}, nil)
	engine.GET("/panic", func(*gin.Context) { panic("sensitive panic") })
	recorder := perform(engine, http.MethodGet, "/panic", "", nil)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	failure := decodeFailure(t, recorder)
	if failure.Error.Code != "internal_error" || failure.RequestID == "" {
		t.Fatalf("unexpected error: %#v", failure)
	}
	if strings.Contains(recorder.Body.String(), "sensitive panic") {
		t.Fatal("panic details leaked")
	}
}

func TestErrorResponseFormat(t *testing.T) {
	recorder := perform(testRouter(&fakePool{}, nil), http.MethodGet, "/missing", "", nil)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	failure := decodeFailure(t, recorder)
	if failure.Error.Code != "not_found" || failure.Error.Message == "" || failure.RequestID == "" {
		t.Fatalf("invalid envelope: %#v", failure)
	}
}

func TestCORSBehavior(t *testing.T) {
	engine := testRouter(&fakePool{}, nil)
	allowed := perform(engine, http.MethodOptions, "/api/v1/health", "", map[string]string{
		"Origin": "https://www.example.com", "Access-Control-Request-Method": "GET",
	})
	if allowed.Code != http.StatusNoContent || allowed.Header().Get("Access-Control-Allow-Origin") != "https://www.example.com" {
		t.Fatalf("allowed preflight failed: status=%d headers=%v", allowed.Code, allowed.Header())
	}
	denied := perform(engine, http.MethodOptions, "/api/v1/health", "", map[string]string{
		"Origin": "https://evil.example", "Access-Control-Request-Method": "GET",
	})
	if denied.Code != http.StatusForbidden || denied.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("denied preflight failed: status=%d headers=%v", denied.Code, denied.Header())
	}
}

func TestRequestSizeLimit(t *testing.T) {
	recorder := perform(testRouter(&fakePool{}, nil), http.MethodPost, "/missing", strings.Repeat("x", 33), map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if decodeFailure(t, recorder).Error.Code != "validation_error" {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestRateLimiting(t *testing.T) {
	engine := testRouter(&fakePool{}, func(cfg *config.Config) { cfg.HTTP.RateLimit = 1 })
	first := perform(engine, http.MethodGet, "/api/v1/health", "", nil)
	second := perform(engine, http.MethodGet, "/api/v1/health", "", nil)
	if first.Code != http.StatusOK || second.Code != http.StatusTooManyRequests {
		t.Fatalf("statuses = %d, %d", first.Code, second.Code)
	}
	if decodeFailure(t, second).Error.Code != "rate_limited" {
		t.Fatalf("unexpected response: %s", second.Body.String())
	}
}
