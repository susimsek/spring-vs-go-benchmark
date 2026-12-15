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

func TestStartupRejectsInvalidConfiguration(t *testing.T) {
	t.Setenv("DB_POOL_MAX_CONNS", "invalid")
	if err := run(); err == nil || !strings.Contains(err.Error(), "DB_POOL_MAX_CONNS") {
		t.Fatalf("run error = %v, want invalid pool configuration", err)
	}
}
