package controller

import (
	"context"

	"github.com/susimsek/todo-api/internal/dto"
)

func (s *Server) login(ctx context.Context, input *LoginInput) (*LoginOutput, error) {
	token, err := s.application.Login(ctx, input.Body)
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &LoginOutput{Body: token}, nil
}

type RefreshInput struct {
	Body dto.RefreshRequest `contentType:"application/json" nameHint:"RefreshRequest"`
}

func (s *Server) refresh(ctx context.Context, input *RefreshInput) (*LoginOutput, error) {
	token, err := s.application.Refresh(ctx, input.Body)
	if err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &LoginOutput{Body: token}, nil
}

func (s *Server) logout(ctx context.Context, input *RefreshInput) (*NoContentOutput, error) {
	if err := s.application.Logout(ctx, input.Body); err != nil {
		return nil, mapApplicationError(ctx, err)
	}
	return &NoContentOutput{}, nil
}
