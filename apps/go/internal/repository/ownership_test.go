package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTodoQueriesKeepZeroUserIDInOwnershipFilter(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=unused dbname=unused sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	var query string
	var args []any
	capture := func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
		args = tx.Statement.Vars
	}
	if err := db.Callback().Query().After("gorm:query").Register("test:capture-query", capture); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Delete().After("gorm:delete").Register("test:capture-delete", capture); err != nil {
		t.Fatal(err)
	}
	repo := &Postgres{db: db}
	for _, run := range []struct {
		name string
		call func()
	}{
		{"get", func() { _, _ = repo.TodoByID(context.Background(), uuid.Nil, 1) }},
		{"delete", func() { _ = repo.DeleteTodo(context.Background(), uuid.Nil, 1) }},
	} {
		t.Run(run.name, func(t *testing.T) {
			query, args = "", nil
			run.call()
			if !strings.Contains(query, `"user_id"`) {
				t.Fatalf("ownership predicate missing: %s", query)
			}
			for _, arg := range args {
				if id, ok := arg.(uuid.UUID); ok && id == uuid.Nil {
					return
				}
			}
			t.Fatalf("zero user ID missing from query arguments: %v", args)
		})
	}
}
