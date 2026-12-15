package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

func TestNewPostgresRejectsInvalidPoolLimits(t *testing.T) {
	for _, tc := range []struct {
		name       string
		max, min   int32
		wantInText string
	}{
		{"zero maximum", 0, 0, "DB_POOL_MAX_CONNS"},
		{"negative maximum", -1, 0, "DB_POOL_MAX_CONNS"},
		{"negative minimum", 5, -1, "DB_POOL_MIN_CONNS"},
		{"minimum exceeds maximum", 5, 6, "DB_POOL_MIN_CONNS"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPostgres(t.Context(), "", tc.max, tc.min)
			if err == nil || !strings.Contains(err.Error(), tc.wantInText) {
				t.Fatalf("NewPostgres() error = %v, want %s", err, tc.wantInText)
			}
		})
	}
}

func TestNewPostgresRejectsInvalidDatabaseURL(t *testing.T) {
	_, err := NewPostgres(t.Context(), "postgres://%invalid", 1, 0)
	if err == nil || !strings.Contains(err.Error(), "connect to PostgreSQL") {
		t.Fatalf("NewPostgres() error = %v, want connection error", err)
	}
}

func TestNewPostgresRejectsInvalidURLDuringPrewarm(t *testing.T) {
	_, err := NewPostgres(t.Context(), "postgres://%invalid", 2, 1)
	if err == nil || !strings.Contains(err.Error(), "prewarm PostgreSQL connection pool") {
		t.Fatalf("NewPostgres() error = %v, want prewarm connection error", err)
	}
}

func TestWarmConnectionsChecksDatabase(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectPing()
	if err := warmConnections(t.Context(), db, 1); err != nil {
		t.Fatalf("warmConnections() = %v", err)
	}
	dbError := errors.New("database unavailable")
	mock.ExpectPing().WillReturnError(dbError)
	if err := warmConnections(t.Context(), db, 1); !errors.Is(err, dbError) {
		t.Fatalf("warmConnections() = %v, want %v", err, dbError)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := warmConnections(ctx, db, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("warmConnections() = %v, want context canceled", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestPostgresPingFailsAfterClose(t *testing.T) {
	repo, mock := mockPostgres(t)
	registration, err := otel.Meter("repository-test").RegisterCallback(func(context.Context, metric.Observer) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	repo.poolMetrics = registration
	if err := repo.Ping(t.Context()); err != nil {
		t.Fatalf("Ping() = %v", err)
	}
	mock.ExpectClose()
	repo.Close()
	if err := repo.Ping(t.Context()); err == nil {
		t.Fatal("Ping() succeeded after Close()")
	}
}
