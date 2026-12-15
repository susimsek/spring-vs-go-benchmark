package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestStartRejectsMalformedResourceAttributes(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "missing-value")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:4318")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "5000")
	_, err := Start(t.Context())
	if err == nil || !strings.Contains(err.Error(), "create telemetry resource") {
		t.Fatalf("Start() error = %v, want malformed resource error", err)
	}
}

func TestStartRestoresLoggerOnShutdown(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "60000")
	previousLogger := slog.Default()
	previousTracer, previousMeter := otel.GetTracerProvider(), otel.GetMeterProvider()
	previousPropagator, previousErrorHandler := otel.GetTextMapPropagator(), otel.GetErrorHandler()
	t.Cleanup(func() {
		otel.SetTracerProvider(previousTracer)
		otel.SetMeterProvider(previousMeter)
		otel.SetTextMapPropagator(previousPropagator)
		otel.SetErrorHandler(previousErrorHandler)
	})
	shutdown, err := Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_ = shutdown(ctx)
	if slog.Default() != previousLogger {
		t.Fatal("shutdown did not restore the previous logger")
	}
}

func TestStartHonorsCanceledContext(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:4318")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "5000")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Start(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start() error = %v, want context canceled", err)
	}
}
