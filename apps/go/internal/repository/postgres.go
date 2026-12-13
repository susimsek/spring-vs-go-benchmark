package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/XSAM/otelsql"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Postgres struct {
	db          *gorm.DB
	sqlDB       *sql.DB
	poolMetrics metric.Registration
}

func NewPostgres(ctx context.Context, databaseURL string, maxConns, minConns int32) (*Postgres, error) {
	if maxConns <= 0 {
		return nil, fmt.Errorf("DB_POOL_MAX_CONNS must be positive")
	}
	if minConns < 0 || minConns > maxConns {
		return nil, fmt.Errorf("DB_POOL_MIN_CONNS must be between 0 and DB_POOL_MAX_CONNS")
	}

	sqlDB, err := otelsql.Open("pgx", databaseURL, otelsql.WithAttributes(semconv.DBSystemNamePostgreSQL))
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger:               gormlogger.Default.LogMode(gormlogger.Silent),
		DisableAutomaticPing: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("open GORM PostgreSQL connection: %w", err)
	}
	sqlDB.SetMaxOpenConns(int(maxConns))
	// database/sql has no minimum-idle setting. Keep the full pool capacity
	// eligible for reuse and prewarm the configured minimum before readiness.
	sqlDB.SetMaxIdleConns(int(maxConns))
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	if err := warmConnections(ctx, sqlDB, int(minConns)); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("prewarm PostgreSQL connection pool: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	poolMetrics, err := otelsql.RegisterDBStatsMetrics(sqlDB)
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("register database pool metrics: %w", err)
	}
	return &Postgres{db: db, sqlDB: sqlDB, poolMetrics: poolMetrics}, nil
}

func warmConnections(ctx context.Context, db *sql.DB, count int) error {
	connections := make([]*sql.Conn, 0, count)
	defer func() {
		for _, connection := range connections {
			_ = connection.Close()
		}
	}()
	for range count {
		connection, err := db.Conn(ctx)
		if err != nil {
			return err
		}
		connections = append(connections, connection)
		if err := connection.PingContext(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s *Postgres) Close() {
	_ = s.poolMetrics.Unregister()
	_ = s.sqlDB.Close()
}

func (s *Postgres) Ping(ctx context.Context) error {
	return s.sqlDB.PingContext(ctx)
}
