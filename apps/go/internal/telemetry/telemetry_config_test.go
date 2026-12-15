package telemetry

import (
	"strings"
	"testing"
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
