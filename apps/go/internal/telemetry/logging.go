package telemetry

import (
	"context"
	"errors"
	"log/slog"
)

// logHandler sends request logs to stderr and OTLP with the same trace context.
type logHandler struct {
	local slog.Handler
	otel  slog.Handler
}

func (h logHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.local.Enabled(ctx, level) || h.otel.Enabled(ctx, level)
}

func (h logHandler) Handle(ctx context.Context, record slog.Record) error {
	var localErr, otelErr error
	if h.local.Enabled(ctx, record.Level) {
		localErr = h.local.Handle(ctx, record.Clone())
	}
	if h.otel.Enabled(ctx, record.Level) {
		otelErr = h.otel.Handle(ctx, record)
	}
	return errors.Join(localErr, otelErr)
}

func (h logHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return logHandler{local: h.local.WithAttrs(attrs), otel: h.otel.WithAttrs(attrs)}
}

func (h logHandler) WithGroup(name string) slog.Handler {
	return logHandler{local: h.local.WithGroup(name), otel: h.otel.WithGroup(name)}
}
