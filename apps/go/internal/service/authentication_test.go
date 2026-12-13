package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"golang.org/x/crypto/bcrypt"
)

type loginRepository struct {
	Repository
	user      entity.User
	lookupCtx context.Context
	stored    bool
}

func (r *loginRepository) UserByUsername(ctx context.Context, _ string) (entity.User, error) {
	r.lookupCtx = ctx
	return r.user, nil
}

func (r *loginRepository) CreateRefreshToken(ctx context.Context, _ entity.RefreshToken) error {
	if r.lookupCtx != ctx || ctx.Err() != nil {
		return errors.New("login database operations did not receive the request context")
	}
	r.stored = true
	return nil
}

func TestLoginPropagatesRequestContext(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repository := &loginRepository{user: entity.User{ID: uuid.New(), PasswordHash: string(hash)}}
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", "test", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	response, err := New(repository, tokens).Login(ctx, dto.LoginRequest{Username: "user", Password: "password"})
	if err != nil || !repository.stored || repository.lookupCtx != ctx || response.RefreshToken == "" {
		t.Fatalf("login: stored=%v, error=%v", repository.stored, err)
	}
}
