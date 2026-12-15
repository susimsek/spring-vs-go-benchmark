package telemetry

import (
	"testing"
	"time"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestStartupMetricsReportRecordedDurations(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(t.Context()) })
	if err := registerStartupMetrics(provider); err != nil {
		t.Fatal(err)
	}
	RecordApplicationStartedTime(123 * time.Millisecond)
	RecordApplicationReadyTime(456 * time.Millisecond)
	t.Cleanup(func() {
		applicationStartedTimeMs.Store(0)
		applicationReadyTimeMs.Store(0)
	})
	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &metrics); err != nil {
		t.Fatal(err)
	}
	values := make(map[string]int64)
	for _, scope := range metrics.ScopeMetrics {
		for _, measurement := range scope.Metrics {
			if gauge, ok := measurement.Data.(metricdata.Gauge[int64]); ok && len(gauge.DataPoints) > 0 {
				values[measurement.Name] = gauge.DataPoints[0].Value
			}
		}
	}
	if values["application.started.time"] != 123 || values["application.ready.time"] != 456 {
		t.Fatalf("startup metrics = %v, want started=123 and ready=456", values)
	}
}
