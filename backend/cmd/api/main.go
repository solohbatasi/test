package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/careers"
	"github.com/kadilabs/kadi-labs/backend/internal/config"
	"github.com/kadilabs/kadi-labs/backend/internal/content"
	"github.com/kadilabs/kadi-labs/backend/internal/database"
	"github.com/kadilabs/kadi-labs/backend/internal/http/handlers"
	"github.com/kadilabs/kadi-labs/backend/internal/http/router"
	"github.com/kadilabs/kadi-labs/backend/internal/inquiries"
	"github.com/kadilabs/kadi-labs/backend/internal/mailer"
	"github.com/kadilabs/kadi-labs/backend/internal/media"
	"github.com/kadilabs/kadi-labs/backend/internal/observability"
	"github.com/kadilabs/kadi-labs/backend/internal/server"
	"github.com/kadilabs/kadi-labs/backend/internal/settings"
	"github.com/kadilabs/kadi-labs/backend/internal/storage"
	"github.com/kadilabs/kadi-labs/backend/internal/users"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--healthcheck" {
		client := http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://127.0.0.1:8080/api/v1/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		_ = resp.Body.Close()
		return
	}
	cfg, err := config.Load()
	bootstrapLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err != nil {
		bootstrapLogger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Log.Level}))

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	connectCtx, cancel := context.WithTimeout(rootCtx, cfg.Database.ConnectTimeout)
	defer cancel()
	pool, err := database.Open(connectCtx, cfg.Database.URL, cfg.Database.MinConnections, cfg.Database.MaxConnections)
	if err != nil {
		logger.Error("database initialization failed", "error", "database connection unavailable")
		os.Exit(1)
	}
	defer pool.Close()

	authStore := authdomain.NewPGStore(pool)
	go authdomain.RunSessionCleanup(rootCtx, authStore, logger)
	var objectStore storage.Store
	if cfg.Storage.Driver == "s3" {
		objectStore = storage.NewS3(cfg.Storage.S3Endpoint, cfg.Storage.S3Bucket, cfg.Storage.S3Region, cfg.Storage.S3AccessKey, cfg.Storage.S3SecretKey)
	} else {
		objectStore, err = storage.NewLocal(cfg.Storage.Path)
		if err != nil {
			logger.Error("storage initialization failed", "error", "storage unavailable")
			os.Exit(1)
		}
	}
	var sender mailer.Sender = mailer.Noop{}
	if cfg.Mail.Host != "" {
		sender = mailer.SMTP{Host: cfg.Mail.Host, Port: cfg.Mail.Port, Username: cfg.Mail.Username, Password: cfg.Mail.Password, FromAddress: cfg.Mail.FromAddress, FromName: cfg.Mail.FromName}
	}
	inquiryService := inquiries.New(pool, sender, logger, cfg.Mail.ContactRecipients, cfg.CSRF.Secret)
	careerService := careers.New(pool, objectStore, storage.NoopScanner{}, cfg.CSRF.Secret, cfg.Storage.Driver)
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-rootCtx.Done():
				return
			case <-ticker.C:
				if n, e := inquiryService.CleanupRetention(rootCtx); e != nil {
					logger.Error("inquiry retention cleanup failed")
				} else if n > 0 {
					logger.Info("inquiry retention cleanup completed", "deleted", n)
				}
				if n, e := careerService.CleanupRetention(rootCtx); e != nil {
					logger.Error("application retention cleanup failed")
				} else if n > 0 {
					logger.Info("application retention cleanup completed", "deleted", n)
				}
			}
		}
	}()
	operations := handlers.NewOperations(inquiryService, careerService, settings.New(pool), media.New(pool, objectStore, storage.NoopScanner{}, cfg.Storage.Driver), authStore)
	engine := router.New(router.Dependencies{
		Config: cfg, Logger: logger, Database: pool,
		Metrics: observability.NoopMetrics{}, ErrorMonitor: observability.NoopErrorMonitor{},
		AuthService:    authdomain.NewService(authStore, cfg.Session.TTL, cfg.Session.Secret),
		UserService:    users.NewService(pool),
		ContentService: content.New(pool),
		Operations:     operations,
	})
	apiServer := server.New(cfg.Address(), engine, cfg.HTTP.ReadHeaderTimeout, logger)
	if err := apiServer.Run(rootCtx, cfg.HTTP.ShutdownTimeout); err != nil {
		logger.Error("api server stopped", "error", err)
		os.Exit(1)
	}
}
