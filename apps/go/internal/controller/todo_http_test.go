package controller

import (
	"context"
	"encoding/json"
	"net/http"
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
