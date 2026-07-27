package observability

import "context"

// Metrics is intentionally small so an OpenTelemetry or vendor adapter can be
// added without coupling HTTP or domain packages to a specific backend.
type Metrics interface {
	ObserveHTTPRequest(ctx context.Context, method, route string, status int, durationSeconds float64)
}

type ErrorMonitor interface {
	CaptureError(ctx context.Context, err error, attributes map[string]string)
}

type NoopMetrics struct{}

func (NoopMetrics) ObserveHTTPRequest(context.Context, string, string, int, float64) {}

type NoopErrorMonitor struct{}

func (NoopErrorMonitor) CaptureError(context.Context, error, map[string]string) {}
