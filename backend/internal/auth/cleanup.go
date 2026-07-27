package auth

import (
	"context"
	"log/slog"
	"time"
)

type SessionCleaner interface {
	CleanupExpiredSessions(context.Context) (int64, error)
}

func RunSessionCleanup(ctx context.Context, cleaner SessionCleaner, logger *slog.Logger) {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			count, err := cleaner.CleanupExpiredSessions(runCtx)
			cancel()
			if err != nil {
				logger.Error("expired session cleanup failed", "error", err)
				continue
			}
			logger.Info("expired session cleanup complete", "deleted", count)
		}
	}
}
