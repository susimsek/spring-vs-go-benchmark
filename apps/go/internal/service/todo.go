package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
)

type TodoListQuery struct {
	UserID    uuid.UUID
	Page      int64
	Size      int64
	Completed *bool
}

func (s *Application) ListTodos(ctx context.Context, query TodoListQuery) (dto.TodoPageResponse, error) {
	todos, total, err := s.repository.ListTodos(ctx, query.UserID, query.Page, query.Size, query.Completed)
	if err != nil {
		return dto.TodoPageResponse{}, fmt.Errorf("list todos: %w", err)
	}

	response := dto.TodoPageResponse{
		Content: make([]dto.TodoResponse, 0, len(todos)),
		Page:    pageMetadata(query.Page, query.Size, total),
	}
	for _, todo := range todos {
		response.Content = append(response.Content, todoResponse(todo))
	}
	return response, nil
}

func (s *Application) CreateTodo(ctx context.Context, userID uuid.UUID, request dto.CreateTodoRequest) (dto.TodoResponse, error) {
	todo, err := s.repository.CreateTodo(ctx, userID, request.Title, request.Completed)
	if err != nil {
		return dto.TodoResponse{}, fmt.Errorf("create todo: %w", err)
	}
	return todoResponse(todo), nil
}

func (s *Application) GetTodo(ctx context.Context, userID uuid.UUID, todoID int64) (dto.TodoResponse, error) {
	if s.cache != nil {
		defer s.cache.lock(todoID)()
		if cached, ok := s.cache.cache.Get(todoCacheKey(userID, todoID)); ok {
			return cached, nil
		}
	}
	todo, err := s.repository.TodoByID(ctx, userID, todoID)
	if errors.Is(err, entity.ErrNotFound) {
		return dto.TodoResponse{}, fmt.Errorf("get todo: %w", ErrNotFound)
	}
	if err != nil {
		return dto.TodoResponse{}, fmt.Errorf("get todo: %w", err)
	}
	response := todoResponse(todo)
	if s.cache != nil {
		s.cache.cache.SetWithTTL(todoCacheKey(userID, todoID), response, 1, s.cache.ttl)
	}
	return response, nil
}

func (s *Application) PatchTodo(ctx context.Context, userID uuid.UUID, todoID int64, request dto.PatchTodoRequest) (dto.TodoResponse, error) {
	if request.Title == nil && request.Completed == nil {
		return dto.TodoResponse{}, invalidInput("request")
	}
	if s.cache != nil {
		defer s.cache.lock(todoID)()
	}
	todo, err := s.repository.PatchTodo(ctx, userID, todoID, request.Title, request.Completed)
	if errors.Is(err, entity.ErrNotFound) {
		return dto.TodoResponse{}, fmt.Errorf("patch todo: %w", ErrNotFound)
	}
	if err != nil {
		return dto.TodoResponse{}, fmt.Errorf("patch todo: %w", err)
	}
	if s.cache != nil {
		s.cache.invalidate(userID, todoID)
	}
	return todoResponse(todo), nil
}

func todoResponse(todo entity.Todo) dto.TodoResponse {
	return dto.TodoResponse{
		ID: todo.ID, Title: todo.Title, Completed: todo.Completed,
		CreatedAt: todo.CreatedAt.UTC(), UpdatedAt: todo.UpdatedAt.UTC(),
	}
}

func (s *Application) DeleteTodo(ctx context.Context, userID uuid.UUID, todoID int64) error {
	if s.cache != nil {
		defer s.cache.lock(todoID)()
	}
	if err := s.repository.DeleteTodo(ctx, userID, todoID); errors.Is(err, entity.ErrNotFound) {
		return fmt.Errorf("delete todo: %w", ErrNotFound)
	} else if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if s.cache != nil {
		s.cache.invalidate(userID, todoID)
	}
	return nil
}
