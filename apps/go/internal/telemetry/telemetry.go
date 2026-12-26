package telemetry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	otelruntime "go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	applicationStartedTimeMs atomic.Int64
	applicationReadyTimeMs   atomic.Int64
)

// Start configures the standard OTLP exporters and the Fiber global providers.
func Start(ctx context.Context) (func(context.Context) error, error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		if err := os.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:4318"); err != nil {
			return nil, err
		}
	}
	if os.Getenv("OTEL_METRIC_EXPORT_INTERVAL") == "" {
		if err := os.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "5000"); err != nil {
			return nil, err
		}
	}
	res, err := resource.New(ctx, resource.WithAttributes(attribute.String("service.name", "todo-api-go")), resource.WithFromEnv(), resource.WithTelemetrySDK())
	if err != nil {
		return nil, fmt.Errorf("create telemetry resource: %w", err)
	}
	traces, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}
	metrics, err := otlpmetrichttp.New(ctx)
	if err != nil {
		_ = traces.Shutdown(ctx)
		return nil, fmt.Errorf("create metric exporter: %w", err)
	}
	logs, err := otlploghttp.New(ctx)
	if err != nil {
		_ = traces.Shutdown(ctx)
		_ = metrics.Shutdown(ctx)
		return nil, fmt.Errorf("create log exporter: %w", err)
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traces),
		sdktrace.WithResource(res),
	)
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metrics, sdkmetric.WithProducer(otelruntime.NewProducer()))),
		sdkmetric.WithResource(res),
	)
	applicationStartedTimeMs.Store(0)
	applicationReadyTimeMs.Store(0)
	if err := registerStartupMetrics(mp); err != nil {
		_ = tp.Shutdown(ctx)
		_ = mp.Shutdown(ctx)
		_ = logs.Shutdown(ctx)
		return nil, fmt.Errorf("register startup metrics: %w", err)
	}
	lp := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewBatchProcessor(logs)), sdklog.WithResource(res))
	previousLogger, previousOutput := slog.Default(), log.Writer()
	shutdown := func(ctx context.Context) error {
		slog.SetDefault(previousLogger)
		log.SetOutput(previousOutput)
		return errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx), lp.Shutdown(ctx))
	}
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	// Write SDK errors directly to stderr to avoid recursively exporting exporter failures.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) { _, _ = fmt.Fprintln(os.Stderr, "OpenTelemetry:", err) }))
	if err := otelruntime.Start(otelruntime.WithMeterProvider(mp)); err != nil {
		_ = shutdown(ctx)
		return nil, fmt.Errorf("start runtime metrics: %w", err)
	}
	otelHandler := otelslog.NewHandler("todo-api", otelslog.WithLoggerProvider(lp))
	slog.SetDefault(slog.New(logHandler{local: slog.NewTextHandler(os.Stderr, nil), otel: otelHandler}))
	bridge := slog.NewLogLogger(otelHandler, slog.LevelInfo)
	log.SetOutput(io.MultiWriter(os.Stderr, bridge.Writer()))
	return shutdown, nil
}

func RecordApplicationStartedTime(duration time.Duration) {
	applicationStartedTimeMs.Store(duration.Milliseconds())
}

func RecordApplicationReadyTime(duration time.Duration) {
	applicationReadyTimeMs.Store(duration.Milliseconds())
}

func registerStartupMetrics(provider *sdkmetric.MeterProvider) error {
	meter := provider.Meter("github.com/susimsek/todo-api/internal/telemetry")
	started, err := meter.Int64ObservableGauge(
		"application.started.time",
		metric.WithDescription("Time taken to start the application."),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return err
	}
	ready, err := meter.Int64ObservableGauge(
		"application.ready.time",
		metric.WithDescription("Time taken for the application to be ready to service requests."),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return err
	}
	_, err = meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		if value := applicationStartedTimeMs.Load(); value > 0 {
			observer.ObserveInt64(started, value)
		}
		if value := applicationReadyTimeMs.Load(); value > 0 {
			observer.ObserveInt64(ready, value)
		}
		return nil
	}, started, ready)
	return err
}
