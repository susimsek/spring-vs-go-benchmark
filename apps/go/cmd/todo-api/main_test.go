package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestProfilingListenerReportsInvalidAddress(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })
	servePprof("invalid address")
	if !strings.Contains(output.String(), "pprof listener stopped") {
		t.Fatalf("profiling listener log = %q", output.String())
	}
}

func TestMainRunsHealthcheckCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	t.Setenv("HEALTHCHECK_URL", server.URL)
	previousArgs := os.Args
	os.Args = []string{"todo-api", "healthcheck"}
	t.Cleanup(func() { os.Args = previousArgs })
	main()
}

func TestMainExitsOnInvalidConfigurationOrFailedHealthcheck(t *testing.T) {
	if testCase := os.Getenv("TODO_TEST_MAIN_CASE"); testCase != "" {
		os.Args = []string{"todo-api"}
		if testCase == "healthcheck" {
			os.Args = append(os.Args, "healthcheck")
		}
		main()
		return
	}
	for _, testCase := range []string{"healthcheck", "startup"} {
		t.Run(testCase, func(t *testing.T) {
			command := exec.Command(os.Args[0], "-test.run=^TestMainExitsOnInvalidConfigurationOrFailedHealthcheck$")
			command.Env = append(os.Environ(), "TODO_TEST_MAIN_CASE="+testCase, "DB_POOL_MAX_CONNS=invalid", "HEALTHCHECK_URL=://invalid")
			if err := command.Run(); err == nil {
				t.Fatal("main() succeeded, want nonzero exit")
			} else if exitError, ok := err.(*exec.ExitError); !ok || exitError.ExitCode() != 1 {
				t.Fatalf("main() error = %v, want exit code 1", err)
			}
		})
	}
}

func TestHealthcheckUsesConfiguredURLAndStatus(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/livez" || r.Method != http.MethodGet {
			t.Errorf("unexpected probe: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(status)
	}))
	defer server.Close()
	t.Setenv("HEALTHCHECK_URL", server.URL+"/livez")
	if err := healthcheck(); err != nil {
		t.Fatalf("healthy endpoint: %v", err)
	}
	status = http.StatusServiceUnavailable
	if err := healthcheck(); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("unhealthy endpoint error = %v", err)
	}
}

func TestHealthcheckRejectsInvalidOrUnavailableEndpoint(t *testing.T) {
	t.Setenv("HEALTHCHECK_URL", "://invalid")
	if err := healthcheck(); err == nil {
		t.Fatal("healthcheck accepted an invalid endpoint")
	}
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	address := server.URL
	server.Close()
	t.Setenv("HEALTHCHECK_URL", address)
	if err := healthcheck(); err == nil {
		t.Fatal("healthcheck accepted an unavailable endpoint")
	}
}

func TestStartupRejectsInvalidConfiguration(t *testing.T) {
	t.Setenv("DB_POOL_MAX_CONNS", "invalid")
	if err := run(); err == nil || !strings.Contains(err.Error(), "DB_POOL_MAX_CONNS") {
		t.Fatalf("run error = %v, want invalid pool configuration", err)
	}
}

func TestStartupRejectsInvalidJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "short")
	if err := run(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("run error = %v, want invalid JWT secret", err)
	}
}

func TestStartupRejectsInvalidDatabasePool(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("DB_POOL_MAX_CONNS", "0")
	if err := run(); err == nil || !strings.Contains(err.Error(), "DB_POOL_MAX_CONNS") {
		t.Fatalf("run error = %v, want invalid pool maximum", err)
	}
}

func TestStartupRejectsInvalidDatabaseURL(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("DATABASE_URL", "postgres://%invalid")
	t.Setenv("DB_POOL_MIN_CONNS", "0")
	if err := run(); err == nil || !strings.Contains(err.Error(), "connect to PostgreSQL") {
		t.Fatalf("run error = %v, want database connection error", err)
	}
}

func TestStartupRejectsDatabasePrewarmFailure(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("DATABASE_URL", "postgres://%invalid")
	t.Setenv("DB_POOL_MIN_CONNS", "1")
	if err := run(); err == nil || !strings.Contains(err.Error(), "prewarm PostgreSQL") {
		t.Fatalf("run error = %v, want prewarm failure", err)
	}
}

func TestStartupRejectsMalformedTelemetryConfiguration(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "missing-value")
	if err := run(); err == nil || !strings.Contains(err.Error(), "initialize telemetry") {
		t.Fatalf("run error = %v, want telemetry configuration error", err)
	}
}

func TestStartupRejectsInvalidProfilingConfiguration(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "60000")
	t.Setenv("PYROSCOPE_SERVER_ADDRESS", "://invalid")
	if err := run(); err == nil || !strings.Contains(err.Error(), "initialize profiling") {
		t.Fatalf("run error = %v, want profiling configuration error", err)
	}
}
