package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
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

type failedRepository struct {
	Repository
	err error
}

func (r failedRepository) ListTodos(context.Context, uuid.UUID, int64, int64, *bool) ([]entity.Todo, int64, error) {
	return nil, 0, r.err
}

func (r failedRepository) CreateTodo(context.Context, uuid.UUID, string, bool) (entity.Todo, error) {
	return entity.Todo{}, r.err
}

func (r failedRepository) TodoByID(context.Context, uuid.UUID, int64) (entity.Todo, error) {
	return entity.Todo{}, r.err
}

func (r failedRepository) PatchTodo(context.Context, uuid.UUID, int64, *string, *bool) (entity.Todo, error) {
	return entity.Todo{}, r.err
}

func (r failedRepository) DeleteTodo(context.Context, uuid.UUID, int64) error { return r.err }

func (r failedRepository) ListUsers(context.Context, int64, int64) ([]entity.User, int64, error) {
	return nil, 0, r.err
}

func TestRepositoryErrorsArePreserved(t *testing.T) {
	databaseError := errors.New("database failure")
	app := New(failedRepository{err: databaseError}, nil)
	owner := uuid.New()
	title := "updated"
	operations := map[string]func() error{
		"list todos": func() error { _, err := app.ListTodos(t.Context(), TodoListQuery{UserID: owner, Size: 20}); return err },
		"create": func() error {
			_, err := app.CreateTodo(t.Context(), owner, dto.CreateTodoRequest{Title: title})
			return err
		},
		"get": func() error { _, err := app.GetTodo(t.Context(), owner, 1); return err },
		"patch": func() error {
			_, err := app.PatchTodo(t.Context(), owner, 1, dto.PatchTodoRequest{Title: &title})
			return err
		},
		"delete":     func() error { return app.DeleteTodo(t.Context(), owner, 1) },
		"list users": func() error { _, err := app.ListUsers(t.Context(), 0, 20); return err },
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			if err := operation(); !errors.Is(err, databaseError) {
				t.Fatalf("error = %v, want database failure", err)
			}
		})
	}
}
