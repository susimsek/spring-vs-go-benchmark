package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/susimsek/todo-api/internal/entity"
)

type pingRepository struct {
	Repository
	err error
}

func (r pingRepository) Ping(context.Context) error { return r.err }

func TestPingReflectsDatabaseAvailability(t *testing.T) {
	databaseError := errors.New("database unavailable")
	for _, tc := range []struct {
		name       string
		repository Repository
		want       error
	}{
		{name: "healthy", repository: pingRepository{}},
		{name: "database error", repository: pingRepository{err: databaseError}, want: databaseError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := New(tc.repository, nil).Ping(t.Context()); !errors.Is(err, tc.want) {
				t.Fatalf("Ping() = %v, want %v", err, tc.want)
			}
		})
	}
	if err := New(nil, nil).Ping(t.Context()); err == nil {
		t.Fatal("Ping without a repository must fail")
	}
}

func TestTodoResponseUsesUTC(t *testing.T) {
	local := time.Date(2026, 1, 1, 12, 0, 0, 0, time.FixedZone("local", 3*60*60))
	todo := entity.Todo{}
	todo.CreatedAt, todo.UpdatedAt = local, local
	response := todoResponse(todo)
	if response.CreatedAt.Location() != time.UTC || response.UpdatedAt.Location() != time.UTC || !response.CreatedAt.Equal(local) {
		t.Fatalf("timestamps = %v %v", response.CreatedAt, response.UpdatedAt)
	}
}
