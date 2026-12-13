package config

import (
	"os"
	"testing"
)

func TestDatabasePoolLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		want  int32
	}{
		{name: "default", want: 32},
		{name: "configured", value: "32", want: 32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DB_POOL_MAX_CONNS", tc.value)
			settings, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if settings.DBPoolMaxConns != tc.want {
				t.Fatalf("got %d, want %d", settings.DBPoolMaxConns, tc.want)
			}
		})
	}
}

func TestCacheTTL(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   string
		want    int32
		invalid bool
		unset   bool
	}{
		{name: "default", want: 3600, unset: true},
		{name: "empty", invalid: true},
		{name: "configured", value: "45", want: 45},
		{name: "zero", value: "0", invalid: true},
		{name: "negative", value: "-1", invalid: true},
		{name: "not an integer", value: "invalid", invalid: true},
		{name: "out of range", value: "2147483648", invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CACHE_TTL_SECONDS", tc.value)
			if tc.unset {
				if err := os.Unsetenv("CACHE_TTL_SECONDS"); err != nil {
					t.Fatal(err)
				}
			}
			settings, err := Load()
			if tc.invalid {
				if err == nil {
					t.Fatal("expected invalid cache TTL error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if settings.CacheTTLSeconds != tc.want {
				t.Fatalf("got %d, want %d", settings.CacheTTLSeconds, tc.want)
			}
		})
	}
}
