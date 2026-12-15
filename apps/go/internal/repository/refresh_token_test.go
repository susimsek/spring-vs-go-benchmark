package repository

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRefreshTokenDeletionScopes(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=unused dbname=unused sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	var query string
	var args []any
	if err := db.Callback().Delete().After("gorm:delete").Register("test:capture-refresh-delete", func(tx *gorm.DB) {
		query, args = tx.Statement.SQL.String(), tx.Statement.Vars
	}); err != nil {
		t.Fatal(err)
	}
	repo := &Postgres{db: db}
	if err := repo.RevokeRefreshToken(t.Context(), "digest"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "token_hash =") || len(args) != 1 || args[0] != "digest" {
		t.Fatalf("revocation query = %q %v", query, args)
	}
	if err := repo.CleanupRefreshTokens(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "expires_at <=") || len(args) != 1 {
		t.Fatalf("cleanup query = %q %v", query, args)
	}
}
