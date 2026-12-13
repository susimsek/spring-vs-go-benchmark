package telemetry

import (
	"context"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	collectorlogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	"google.golang.org/protobuf/proto"
)

func TestExportsAllSignalsAndFlushesOnShutdown(t *testing.T) {
	var mu sync.Mutex
	paths := make(map[string]int)
	var traceIDs [][]byte
	metricNames := make(map[string]bool)
	metricValues := make(map[string]int64)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/metrics" {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read metric export: %v", err)
				return
			}
			var request collectormetrics.ExportMetricsServiceRequest
			if err := proto.Unmarshal(body, &request); err != nil {
				t.Errorf("decode metric export: %v", err)
				return
			}
			mu.Lock()
			for _, resource := range request.ResourceMetrics {
				for _, scope := range resource.ScopeMetrics {
					for _, metric := range scope.Metrics {
						metricNames[metric.Name] = true
						if gauge := metric.GetGauge(); gauge != nil && len(gauge.DataPoints) > 0 {
							metricValues[metric.Name] = gauge.DataPoints[0].GetAsInt()
						}
					}
				}
			}
			mu.Unlock()
		}
		if r.URL.Path == "/v1/logs" {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read log export: %v", err)
				return
			}
			var request collectorlogs.ExportLogsServiceRequest
			if err := proto.Unmarshal(body, &request); err != nil {
				t.Errorf("decode log export: %v", err)
				return
			}
			mu.Lock()
			for _, resource := range request.ResourceLogs {
				for _, scope := range resource.ScopeLogs {
					for _, record := range scope.LogRecords {
						if record.Body.GetStringValue() == "correlated request failure" {
							traceIDs = append(traceIDs, record.TraceId)
						}
					}
				}
			}
			mu.Unlock()
		}
		mu.Lock()
		paths[r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "1000")
	t.Setenv("OTEL_GO_X_RUNTIME_METRICS_OPTIN", "go.memory.gc.pause.duration")
	shutdown, err := Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	RecordApplicationStartedTime(123 * time.Millisecond)
	RecordApplicationReadyTime(456 * time.Millisecond)
	spanContext, span := otel.Tracer("test").Start(context.Background(), "request")
	traceID := span.SpanContext().TraceID()
	slog.ErrorContext(spanContext, "correlated request failure")
	span.End()
	counter, err := otel.Meter("test").Int64Counter("test.requests")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(context.Background(), 1)
	log.Print("test log")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/v1/traces", "/v1/metrics", "/v1/logs"} {
		if paths[path] == 0 {
			t.Errorf("no export to %s: %v", path, paths)
		}
	}
	for _, name := range []string{"go.schedule.duration", "go.memory.gc.pause.duration", "application.started.time", "application.ready.time"} {
		if !metricNames[name] {
			t.Errorf("runtime metric %q was not exported", name)
		}
	}
	if metricValues["application.started.time"] != 123 || metricValues["application.ready.time"] != 456 {
		t.Errorf("startup metric values = %v, want started=123ms and ready=456ms", metricValues)
	}
	if len(traceIDs) != 1 || string(traceIDs[0]) != string(traceID[:]) {
		t.Errorf("exported log trace IDs = %x, want %x", traceIDs, traceID)
	}
}
