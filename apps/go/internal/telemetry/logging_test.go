package telemetry

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestLogHandlerPreservesAttributesAndGroupsForBothOutputs(t *testing.T) {
	var local, otel bytes.Buffer
	handler := logHandler{
		local: slog.NewJSONHandler(&local, nil),
		otel:  slog.NewJSONHandler(&otel, nil),
	}
	logger := slog.New(handler).With("service", "todo").WithGroup("request")
	logger.InfoContext(context.Background(), "received", "method", "GET")
	for name, output := range map[string]string{"local": local.String(), "otel": otel.String()} {
		for _, want := range []string{`"service":"todo"`, `"request":{"method":"GET"}`, `"msg":"received"`} {
			if !strings.Contains(output, want) {
				t.Errorf("%s output %q does not contain %q", name, output, want)
			}
		}
	}
}
