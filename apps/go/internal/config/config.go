package config

import (
	"fmt"
	"os"
	"strconv"
)

type Settings struct {
	Port                               string
	DatabaseURL                        string
	JWTSecret                          string
	JWTIssuer                          string
	JWTTTLSeconds                      int32
	RefreshTokenTTLSeconds             int32
	RefreshTokenCleanupIntervalSeconds int32
	CacheTTLSeconds                    int32
	DBPoolMaxConns                     int32
	DBPoolMinConns                     int32
	PprofAddress                       string
	HealthcheckURL                     string
}

func Load() (Settings, error) {
	port := envOrDefault("PORT", "8080")
	maxConns, err := envInt32("DB_POOL_MAX_CONNS", 32)
	if err != nil {
		return Settings{}, err
	}
	minConns, err := envInt32("DB_POOL_MIN_CONNS", 4)
	if err != nil {
		return Settings{}, err
	}
	ttl, err := envInt32("JWT_TTL_SECONDS", 1800)
	if err != nil {
		return Settings{}, err
	}
	refreshTTL, err := envInt32("REFRESH_TOKEN_TTL_SECONDS", 604800)
	if err != nil {
		return Settings{}, err
	}
	cleanupInterval, err := envInt32("REFRESH_TOKEN_CLEANUP_INTERVAL_SECONDS", 3600)
	if err != nil {
		return Settings{}, err
	}
	if cleanupInterval <= 0 {
		return Settings{}, fmt.Errorf("REFRESH_TOKEN_CLEANUP_INTERVAL_SECONDS must be positive")
	}

	if value, exists := os.LookupEnv("CACHE_TTL_SECONDS"); exists && value == "" {
		return Settings{}, fmt.Errorf("CACHE_TTL_SECONDS must be an integer")
	}
	cacheTTL, err := envInt32("CACHE_TTL_SECONDS", 3600)
	if err != nil {
		return Settings{}, err
	}
	if cacheTTL <= 0 {
		return Settings{}, fmt.Errorf("CACHE_TTL_SECONDS must be positive")
	}

	return Settings{
		Port:                               port,
		DatabaseURL:                        envOrDefault("DATABASE_URL", "postgres://todo:todo@localhost:5432/todo_benchmark?sslmode=disable"),
		JWTSecret:                          os.Getenv("JWT_SECRET"),
		JWTIssuer:                          envOrDefault("JWT_ISSUER", "todo-runtime-benchmark"),
		JWTTTLSeconds:                      ttl,
		RefreshTokenTTLSeconds:             refreshTTL,
		RefreshTokenCleanupIntervalSeconds: cleanupInterval,
		CacheTTLSeconds:                    cacheTTL,
		DBPoolMaxConns:                     maxConns,
		DBPoolMinConns:                     minConns,
		PprofAddress:                       os.Getenv("PPROF_ADDR"),
		HealthcheckURL:                     envOrDefault("HEALTHCHECK_URL", "http://127.0.0.1:"+port+"/livez"),
	}, nil
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt32(name string, fallback int32) (int32, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	return int32(parsed), nil
}
