package service

import (
	"context"
	"fmt"

	"github.com/susimsek/todo-api/internal/dto"
)

func (s *Application) ListUsers(ctx context.Context, page, size int64) (dto.UserPageResponse, error) {
	users, total, err := s.repository.ListUsers(ctx, page, size)
	if err != nil {
		return dto.UserPageResponse{}, fmt.Errorf("list users: %w", err)
	}
	result := make([]dto.UserSummary, 0, len(users))
	for _, user := range users {
		result = append(result, dto.UserSummary{ID: user.ID, Username: user.Username})
	}
	return dto.UserPageResponse{Content: result, Page: pageMetadata(page, size, total)}, nil
}
