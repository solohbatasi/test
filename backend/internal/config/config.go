package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App      App
	Database Database
	Session  Session
	CSRF     CSRF
	CORS     CORS
	Mail     Mail
	Storage  Storage
	Log      Log
	HTTP     HTTP
}

type App struct {
	Environment string
	Name        string
	URL         string
	APIBaseURL  string
	FrontendURL string
}

type Database struct {
	URL            string
	MaxConnections int32
	MinConnections int32
	ConnectTimeout time.Duration
}

type Session struct {
	CookieName string
	Secret     string
	TTL        time.Duration
}

type CSRF struct{ Secret string }
type CORS struct{ AllowedOrigins []string }

type Mail struct {
	Host, Username, Password, FromAddress, FromName string
	Port                                            int
	ContactRecipients                               []string
}

type Storage struct {
	Driver, Path, S3Endpoint, S3Bucket, S3Region, S3AccessKey, S3SecretKey string
}

type Log struct{ Level slog.Level }

type HTTP struct {
	Port              int
	RequestTimeout    time.Duration
	MaxRequestBytes   int64
	RateLimit         int
	RateLimitWindow   time.Duration
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		App: App{
			Environment: env("APP_ENV", "development"),
			Name:        env("APP_NAME", "Kadi Labs API"),
			URL:         os.Getenv("APP_URL"),
			APIBaseURL:  os.Getenv("API_BASE_URL"),
			FrontendURL: os.Getenv("FRONTEND_URL"),
		},
		Database: Database{
			URL:            os.Getenv("DATABASE_URL"),
			MaxConnections: int32(envInt("DATABASE_MAX_CONNECTIONS", 20)),
			MinConnections: int32(envInt("DATABASE_MIN_CONNECTIONS", 2)),
			ConnectTimeout: envDuration("DATABASE_CONNECT_TIMEOUT", 5*time.Second),
		},
		Session: Session{
			CookieName: env("SESSION_COOKIE_NAME", "kadi_admin_session"),
			Secret:     os.Getenv("SESSION_SECRET"),
			TTL:        envDuration("SESSION_TTL", 12*time.Hour),
		},
		CSRF: CSRF{Secret: os.Getenv("CSRF_SECRET")},
		CORS: CORS{AllowedOrigins: splitCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))},
		Mail: Mail{
			Host: os.Getenv("MAIL_HOST"), Port: envInt("MAIL_PORT", 587),
			Username: os.Getenv("MAIL_USERNAME"), Password: os.Getenv("MAIL_PASSWORD"),
			FromAddress: os.Getenv("MAIL_FROM_ADDRESS"), FromName: env("MAIL_FROM_NAME", "Kadi Labs"),
			ContactRecipients: splitCSV(os.Getenv("CONTACT_RECIPIENTS")),
		},
		Storage: Storage{
			Driver: env("STORAGE_DRIVER", "local"), Path: env("STORAGE_PATH", "./storage"),
			S3Endpoint: os.Getenv("S3_ENDPOINT"), S3Bucket: os.Getenv("S3_BUCKET"),
			S3Region: os.Getenv("S3_REGION"), S3AccessKey: os.Getenv("S3_ACCESS_KEY"),
			S3SecretKey: os.Getenv("S3_SECRET_KEY"),
		},
		Log: Log{Level: parseLogLevel(env("LOG_LEVEL", "info"))},
		HTTP: HTTP{
			Port: envInt("API_PORT", 8080), RequestTimeout: envDuration("REQUEST_TIMEOUT", 15*time.Second),
			MaxRequestBytes: envInt64("MAX_REQUEST_BODY_BYTES", 1<<20),
			RateLimit:       envInt("RATE_LIMIT_REQUESTS", 120), RateLimitWindow: envDuration("RATE_LIMIT_WINDOW", time.Minute),
			ShutdownTimeout:   envDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
			ReadHeaderTimeout: envDuration("READ_HEADER_TIMEOUT", 5*time.Second),
		},
	}
	return cfg, errors.Join(validateRawEnvironment(), cfg.Validate())
}

func (c Config) Validate() error {
	var errs []error
	if !oneOf(c.App.Environment, "development", "test", "staging", "production") {
		errs = append(errs, fmt.Errorf("APP_ENV must be development, test, staging, or production"))
	}
	for name, value := range map[string]string{
		"APP_URL": c.App.URL, "API_BASE_URL": c.App.APIBaseURL, "FRONTEND_URL": c.App.FrontendURL,
		"DATABASE_URL": c.Database.URL, "SESSION_SECRET": c.Session.Secret, "CSRF_SECRET": c.CSRF.Secret,
	} {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s is required", name))
		}
	}
	for name, raw := range map[string]string{
		"APP_URL": c.App.URL, "API_BASE_URL": c.App.APIBaseURL, "FRONTEND_URL": c.App.FrontendURL,
	} {
		if raw != "" {
			u, err := url.ParseRequestURI(raw)
			if err != nil || u.Scheme == "" || u.Host == "" {
				errs = append(errs, fmt.Errorf("%s must be an absolute URL", name))
			}
		}
	}
	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("API_PORT must be between 1 and 65535"))
	}
	if c.Database.MinConnections < 0 || c.Database.MaxConnections < 1 || c.Database.MinConnections > c.Database.MaxConnections {
		errs = append(errs, fmt.Errorf("database connection limits are invalid"))
	}
	if len(c.Session.Secret) < 32 {
		errs = append(errs, fmt.Errorf("SESSION_SECRET must be at least 32 characters"))
	}
	if len(c.CSRF.Secret) < 32 {
		errs = append(errs, fmt.Errorf("CSRF_SECRET must be at least 32 characters"))
	}
	if c.App.Environment == "production" && !strings.HasPrefix(c.Session.CookieName, "__Host-") {
		errs = append(errs, fmt.Errorf("SESSION_COOKIE_NAME must use the __Host- prefix in production"))
	}
	if c.Session.TTL <= 0 || c.HTTP.RequestTimeout <= 0 || c.HTTP.MaxRequestBytes <= 0 ||
		c.HTTP.RateLimit <= 0 || c.HTTP.RateLimitWindow <= 0 {
		errs = append(errs, fmt.Errorf("durations, body limit, and rate limit must be positive"))
	}
	if c.Storage.Driver != "local" && c.Storage.Driver != "s3" {
		errs = append(errs, fmt.Errorf("STORAGE_DRIVER must be local or s3"))
	}
	if c.Storage.Driver == "s3" && (c.Storage.S3Endpoint == "" || c.Storage.S3Bucket == "" || c.Storage.S3Region == "" ||
		c.Storage.S3AccessKey == "" || c.Storage.S3SecretKey == "") {
		errs = append(errs, fmt.Errorf("S3_ENDPOINT, S3_BUCKET, S3_REGION, S3_ACCESS_KEY, and S3_SECRET_KEY are required for s3 storage"))
	}
	for _, origin := range c.CORS.AllowedOrigins {
		u, err := url.ParseRequestURI(origin)
		if err != nil || u.Scheme == "" || u.Host == "" || u.Path != "" {
			errs = append(errs, fmt.Errorf("CORS_ALLOWED_ORIGINS contains invalid origin %q", origin))
		}
	}
	return errors.Join(errs...)
}

func (c Config) Address() string { return net.JoinHostPort("", strconv.Itoa(c.HTTP.Port)) }

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
	if err != nil {
		return fallback
	}
	return value
}
func envInt64(key string, fallback int64) int64 {
	value, err := strconv.ParseInt(env(key, strconv.FormatInt(fallback, 10)), 10, 64)
	if err != nil {
		return fallback
	}
	return value
}
func envDuration(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(env(key, fallback.String()))
	if err != nil {
		return fallback
	}
	return value
}
func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	items := strings.Split(value, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, strings.TrimRight(item, "/"))
		}
	}
	return result
}
func oneOf(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}
func parseLogLevel(value string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return slog.LevelInfo
	}
	return level
}

func validateRawEnvironment() error {
	var errs []error
	for _, key := range []string{"API_PORT", "DATABASE_MAX_CONNECTIONS", "DATABASE_MIN_CONNECTIONS", "MAIL_PORT", "RATE_LIMIT_REQUESTS"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			if _, err := strconv.Atoi(value); err != nil {
				errs = append(errs, fmt.Errorf("%s must be an integer", key))
			}
		}
	}
	for _, key := range []string{
		"DATABASE_CONNECT_TIMEOUT", "SESSION_TTL", "REQUEST_TIMEOUT", "RATE_LIMIT_WINDOW",
		"SHUTDOWN_TIMEOUT", "READ_HEADER_TIMEOUT",
	} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			if _, err := time.ParseDuration(value); err != nil {
				errs = append(errs, fmt.Errorf("%s must be a duration such as 15s or 1h", key))
			}
		}
	}
	if value := strings.TrimSpace(os.Getenv("MAX_REQUEST_BODY_BYTES")); value != "" {
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			errs = append(errs, fmt.Errorf("MAX_REQUEST_BODY_BYTES must be an integer"))
		}
	}
	if value := strings.TrimSpace(os.Getenv("LOG_LEVEL")); value != "" {
		var level slog.Level
		if err := level.UnmarshalText([]byte(value)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error"))
		}
	}
	return errors.Join(errs...)
}
