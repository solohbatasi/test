package config

import (
	"strings"
	"testing"
)

func setValidEnvironment(t *testing.T) {
	t.Helper()
	values := map[string]string{
		"APP_ENV": "test", "APP_URL": "http://localhost:8080",
		"API_BASE_URL": "http://localhost:8080/api/v1", "FRONTEND_URL": "http://localhost:3000",
		"DATABASE_URL":   "postgres://test:test@localhost:5432/test",
		"SESSION_SECRET": strings.Repeat("s", 32), "CSRF_SECRET": strings.Repeat("c", 32),
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoadValidConfiguration(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.App.Name != "Kadi Labs API" || cfg.HTTP.Port != 8080 {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
}

func TestLoadRejectsMissingAndWeakSecrets(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("SESSION_SECRET", "short")
	t.Setenv("CSRF_SECRET", "")
	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected validation error")
	}
	if !strings.Contains(err.Error(), "SESSION_SECRET") || !strings.Contains(err.Error(), "CSRF_SECRET") {
		t.Fatalf("error should identify invalid settings, got %v", err)
	}
}

func TestLoadRejectsMalformedValues(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("API_PORT", "not-a-port")
	t.Setenv("REQUEST_TIMEOUT", "soon")
	t.Setenv("LOG_LEVEL", "verbose")
	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected malformed environment error")
	}
	for _, expected := range []string{"API_PORT", "REQUEST_TIMEOUT", "LOG_LEVEL"} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("error does not mention %s: %v", expected, err)
		}
	}
}

func TestLoadRejectsWildcardCORSOrigin(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "CORS_ALLOWED_ORIGINS") {
		t.Fatalf("expected CORS validation error, got %v", err)
	}
}
