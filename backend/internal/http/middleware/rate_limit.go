package middleware

import (
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

type visitor struct {
	count     int
	expiresAt time.Time
}

type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]visitor
	limit   int
	window  time.Duration
	now     func() time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{entries: make(map[string]visitor), limit: limit, window: window, now: time.Now}
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		now := r.now()
		r.mu.Lock()
		current, found := r.entries[key]
		if !found || !now.Before(current.expiresAt) {
			current = visitor{expiresAt: now.Add(r.window)}
		}
		current.count++
		r.entries[key] = current
		if len(r.entries) > 10_000 {
			for candidate, entry := range r.entries {
				if !now.Before(entry.expiresAt) {
					delete(r.entries, candidate)
				}
			}
		}
		r.mu.Unlock()

		remaining := max(0, r.limit-current.count)
		c.Header("X-RateLimit-Limit", strconv.Itoa(r.limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(current.expiresAt.Unix(), 10))
		if current.count > r.limit {
			c.Header("Retry-After", strconv.Itoa(max(1, int(time.Until(current.expiresAt).Seconds()))))
			response.Error(c, apperror.RateLimited())
			c.Abort()
			return
		}
		c.Next()
	}
}
