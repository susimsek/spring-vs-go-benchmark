package controller

import (
	"context"
	"fmt"
	"mime"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/service"
)

func (s *Server) listTodos(ctx context.Context, input *ListTodosInput) (*TodoPageOutput, error) {
	var completed *bool
	if input.Completed != "" {
		value := input.Completed == "true"
		completed = &value
	}
	response, err := s.application.ListTodos(ctx, service.TodoListQuery{
		UserID: userIDFromContext(ctx), Page: int64(input.Page), Size: int64(input.Size),
		Completed: completed,
	})
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &TodoPageOutput{Body: response}, nil
}

func (s *Server) createTodo(ctx context.Context, input *CreateTodoInput) (*CreatedTodoOutput, error) {
	todo, err := s.application.CreateTodo(ctx, userIDFromContext(ctx), input.Body)
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &CreatedTodoOutput{Location: fmt.Sprintf("/api/todos/%d", todo.ID), Body: todo}, nil
}

func (s *Server) getTodo(ctx context.Context, todoID int64) (*TodoOutput, error) {
	todo, err := s.application.GetTodo(ctx, userIDFromContext(ctx), todoID)
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &TodoOutput{Body: todo}, nil
}

func (s *Server) updateTodo(ctx context.Context, input *UpdateTodoInput) (*TodoOutput, error) {
	todo, err := s.application.PatchTodo(ctx, userIDFromContext(ctx), input.ID, dto.PatchTodoRequest{Title: &input.Body.Title, Completed: input.Body.Completed})
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &TodoOutput{Body: todo}, nil
}

func (s *Server) patchTodo(ctx context.Context, input *PatchTodoInput) (*TodoOutput, error) {
	todo, err := s.application.PatchTodo(ctx, userIDFromContext(ctx), input.ID, input.Body)
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &TodoOutput{Body: todo}, nil
}

func (s *Server) requireJSONContentType(ctx huma.Context, next func(huma.Context)) {
	contentType, _, err := mime.ParseMediaType(ctx.Header("Content-Type"))
	if err != nil || contentType != "application/json" {
		_ = huma.WriteErr(s.api, ctx, http.StatusUnsupportedMediaType, "Unsupported request media type")
		return
	}
	next(ctx)
}

func (s *Server) deleteTodo(ctx context.Context, todoID int64) error {
	if err := s.application.DeleteTodo(ctx, userIDFromContext(ctx), todoID); err != nil {
		return mapApplicationError(ctx, err)
	}
	return nil
}
