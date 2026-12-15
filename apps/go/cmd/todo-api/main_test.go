package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
