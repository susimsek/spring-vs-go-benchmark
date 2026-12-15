package controller

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/service"
)

type todoRepositoryStub struct {
	service.Repository
	owner     uuid.UUID
	completed *bool
	err       error
}

func (s *todoRepositoryStub) ListTodos(_ context.Context, owner uuid.UUID, _, _ int64, completed *bool) ([]entity.Todo, int64, error) {
	s.owner, s.completed = owner, completed
	return []entity.Todo{{ID: 42, UserID: owner, Title: "Example"}}, 1, s.err
}

func (s *todoRepositoryStub) CreateTodo(_ context.Context, owner uuid.UUID, title string, completed bool) (entity.Todo, error) {
	s.owner = owner
	return entity.Todo{ID: 42, UserID: owner, Title: title, Completed: completed}, s.err
}

func (s *todoRepositoryStub) PatchTodo(_ context.Context, owner uuid.UUID, id int64, title *string, completed *bool) (entity.Todo, error) {
	s.owner, s.completed = owner, completed
	todo := entity.Todo{ID: id, UserID: owner}
	if title != nil {
		todo.Title = *title
	}
	return todo, s.err
}

func (s *todoRepositoryStub) ListUsers(context.Context, int64, int64) ([]entity.User, int64, error) {
	return []entity.User{{ID: uuid.New(), Username: "alice"}}, 1, s.err
}

func (s *todoRepositoryStub) TodoByID(_ context.Context, owner uuid.UUID, id int64) (entity.Todo, error) {
	s.owner = owner
	return entity.Todo{ID: id, UserID: owner, Title: "Example"}, s.err
}

func TestTodoHandlersForwardFields(t *testing.T) {
	owner := uuid.New()
	ctx := context.WithValue(t.Context(), userIDContextKey{}, owner)
	repository := &todoRepositoryStub{}
	controller := &Server{application: service.New(repository, nil)}
	list, err := controller.listTodos(ctx, &ListTodosInput{Size: 20, Completed: "true"})
	if err != nil || len(list.Body.Content) != 1 || repository.completed == nil || !*repository.completed {
		t.Fatalf("list = %+v, error = %v", list, err)
	}
	created, err := controller.createTodo(ctx, &CreateTodoInput{Body: dto.CreateTodoRequest{Title: "New"}})
	if err != nil || created.Location != "/api/todos/42" || repository.owner != owner {
		t.Fatalf("create = %+v, error = %v", created, err)
	}
	completed := true
	updated, err := controller.updateTodo(ctx, &UpdateTodoInput{ID: 42, Body: dto.UpdateTodoRequest{Title: "Updated", Completed: &completed}})
	if err != nil || updated.Body.Title != "Updated" || repository.completed == nil || !*repository.completed {
		t.Fatalf("update = %+v, error = %v", updated, err)
	}
	patched, err := controller.patchTodo(ctx, &PatchTodoInput{ID: 42, Body: dto.PatchTodoRequest{Completed: &completed}})
	if err != nil || patched.Body.ID != 42 {
		t.Fatalf("patch = %+v, error = %v", patched, err)
	}
	users, err := controller.listUsers(ctx, &ListUsersInput{Size: 20})
	if err != nil || len(users.Body.Content) != 1 || users.Body.Content[0].Username != "alice" {
		t.Fatalf("users = %+v, error = %v", users, err)
	}
}

func TestTodoHandlersMapRepositoryFailures(t *testing.T) {
	ctx := context.WithValue(t.Context(), userIDContextKey{}, uuid.New())
	repository := &todoRepositoryStub{err: errors.New("database failed")}
	controller := &Server{application: service.New(repository, nil)}
	completed := true
	for name, operation := range map[string]func() error{
		"list": func() error { _, err := controller.listTodos(ctx, &ListTodosInput{Size: 20}); return err },
		"create": func() error {
			_, err := controller.createTodo(ctx, &CreateTodoInput{Body: dto.CreateTodoRequest{Title: "New"}})
			return err
		},
		"update": func() error {
			_, err := controller.updateTodo(ctx, &UpdateTodoInput{ID: 42, Body: dto.UpdateTodoRequest{Title: "New", Completed: &completed}})
			return err
		},
		"patch": func() error {
			_, err := controller.patchTodo(ctx, &PatchTodoInput{ID: 42, Body: dto.PatchTodoRequest{Completed: &completed}})
			return err
		},
		"users": func() error { _, err := controller.listUsers(ctx, &ListUsersInput{Size: 20}); return err },
	} {
		t.Run(name, func(t *testing.T) {
			var problem *apiError
			if err := operation(); !errors.As(err, &problem) || problem.code != dto.APIErrorCodeInternalError {
				t.Fatalf("error = %v, want internal error", err)
			}
		})
	}
}

func (s *todoRepositoryStub) DeleteTodo(_ context.Context, owner uuid.UUID, _ int64) error {
	s.owner = owner
	return s.err
}

func TestTodoHandlersUseAuthenticatedOwnerAndMapNotFound(t *testing.T) {
	owner := uuid.New()
	ctx := context.WithValue(t.Context(), userIDContextKey{}, owner)
	repository := &todoRepositoryStub{}
	controller := &Server{application: service.New(repository, nil)}
	todo, err := controller.getTodo(ctx, 42)
	if err != nil || todo.Body.ID != 42 || repository.owner != owner {
		t.Fatalf("get todo = %+v, owner = %v, error = %v", todo, repository.owner, err)
	}
	if err := controller.deleteTodo(ctx, 42); err != nil || repository.owner != owner {
		t.Fatalf("delete owner = %v, error = %v", repository.owner, err)
	}
	repository.err = entity.ErrNotFound
	var problem *apiError
	if _, err := controller.getTodo(ctx, 42); !errors.As(err, &problem) || problem.code != dto.APIErrorCodeNotFound {
		t.Fatalf("get error = %v, want not found", err)
	}
	if err := controller.deleteTodo(ctx, 42); !errors.As(err, &problem) || problem.code != dto.APIErrorCodeNotFound {
		t.Fatalf("delete error = %v, want not found", err)
	}
}
