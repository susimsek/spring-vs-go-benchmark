package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

type todoLookupRepository struct{ service.Repository }

func (todoLookupRepository) TodoByID(_ context.Context, owner uuid.UUID, id int64) (entity.Todo, error) {
	if owner != testUserID || id != 42 {
		return entity.Todo{}, entity.ErrNotFound
	}
	return entity.Todo{ID: id, UserID: owner, Title: "Read the docs"}, nil
}

type todoUpdateRepository struct {
	service.Repository
	lastTitle     *string
	lastCompleted *bool
}

type todoListRepository struct {
	service.Repository
	completed *bool
}

func (r *todoListRepository) ListTodos(_ context.Context, owner uuid.UUID, _, _ int64, completed *bool) ([]entity.Todo, int64, error) {
	if owner != testUserID {
		return nil, 0, entity.ErrNotFound
	}
	r.completed = completed
	return []entity.Todo{{ID: 42, UserID: owner, Title: "Done", Completed: true}}, 1, nil
}

func TestListTodosAppliesCompletionFilter(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	repository := &todoListRepository{}
	app := NewServer(service.New(repository, manager), manager).Handler()
	token, err := manager.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	response := fiberRequest(t, app, http.MethodGet, "/api/todos?completed=true", nil, map[string]string{"Authorization": "Bearer " + token})
	defer func() { _ = response.Body.Close() }()
	var page dto.TodoPageResponse
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || repository.completed == nil || !*repository.completed || len(page.Content) != 1 || page.Page.TotalElements != 1 {
		t.Fatalf("GET todos status = %d, completed = %v, page = %+v", response.StatusCode, repository.completed, page)
	}
}

func (r *todoUpdateRepository) PatchTodo(_ context.Context, owner uuid.UUID, id int64, title *string, completed *bool) (entity.Todo, error) {
	if owner != testUserID || id != 42 {
		return entity.Todo{}, entity.ErrNotFound
	}
	r.lastTitle, r.lastCompleted = title, completed
	todo := entity.Todo{ID: id, UserID: owner, Title: "Existing"}
	if title != nil {
		todo.Title = *title
	}
	if completed != nil {
		todo.Completed = *completed
	}
	return todo, nil
}

func TestPutAndPatchTodoApplyRequestedFields(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	repo := &todoUpdateRepository{}
	app := NewServer(service.New(repo, manager), manager).Handler()
	token, err := manager.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"}
	response := fiberRequest(t, app, http.MethodPatch, "/api/todos/42", strings.NewReader(`{"completed":true}`), headers)
	if response.StatusCode != http.StatusOK || repo.lastTitle != nil || repo.lastCompleted == nil || !*repo.lastCompleted {
		t.Fatalf("PATCH status = %d, title = %v, completed = %v", response.StatusCode, repo.lastTitle, repo.lastCompleted)
	}
	_ = response.Body.Close()
	response = fiberRequest(t, app, http.MethodPut, "/api/todos/42", strings.NewReader(`{"title":"Updated","completed":false}`), headers)
	if response.StatusCode != http.StatusOK || repo.lastTitle == nil || *repo.lastTitle != "Updated" || repo.lastCompleted == nil || *repo.lastCompleted {
		t.Fatalf("PUT status = %d, title = %v, completed = %v", response.StatusCode, repo.lastTitle, repo.lastCompleted)
	}
	_ = response.Body.Close()
	response = fiberRequest(t, app, http.MethodPatch, "/api/todos/43", strings.NewReader(`{"completed":true}`), headers)
	assertProblem(t, response, http.StatusNotFound, dto.APIErrorCodeNotFound)
}

func TestGetTodoRequiresOwnershipAndReturnsNotFound(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(todoLookupRepository{}, manager), manager).Handler()
	token, err := manager.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Authorization": "Bearer " + token}
	response := fiberRequest(t, app, http.MethodGet, "/api/todos/42", nil, headers)
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET todo status = %d, want 200", response.StatusCode)
	}
	var todo dto.TodoResponse
	if err := json.NewDecoder(response.Body).Decode(&todo); err != nil || todo.ID != 42 || todo.Title != "Read the docs" {
		t.Fatalf("GET todo = %+v, error = %v", todo, err)
	}
	response = fiberRequest(t, app, http.MethodGet, "/api/todos/43", nil, headers)
	assertProblem(t, response, http.StatusNotFound, dto.APIErrorCodeNotFound)
	otherToken, err := manager.Issue(testAdminID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	response = fiberRequest(t, app, http.MethodGet, "/api/todos/42", nil, map[string]string{"Authorization": "Bearer " + otherToken})
	assertProblem(t, response, http.StatusNotFound, dto.APIErrorCodeNotFound)
}
