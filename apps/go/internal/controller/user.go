package controller

import (
	"context"

	"github.com/susimsek/todo-api/internal/dto"
)

func (s *Server) listUsers(ctx context.Context, input *ListUsersInput) (*struct{ Body dto.UserPageResponse }, error) {
	users, err := s.application.ListUsers(ctx, int64(input.Page), int64(input.Size))
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &struct{ Body dto.UserPageResponse }{Body: users}, nil
}
