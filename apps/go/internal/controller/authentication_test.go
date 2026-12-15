package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type authenticationStub struct {
	service.Repository
	user entity.User
	err  error
}

func (s authenticationStub) UserByUsername(context.Context, string) (entity.User, error) {
	return s.user, s.err
}

func (s authenticationStub) CreateRefreshToken(context.Context, entity.RefreshToken) error {
	return s.err
}
func (s authenticationStub) RotateRefreshToken(context.Context, string, string, time.Duration) (entity.User, error) {
	return s.user, s.err
}
func (s authenticationStub) RevokeRefreshToken(context.Context, string) error { return s.err }

type tokenStub struct{}

func (tokenStub) Issue(uuid.UUID, time.Time, ...string) (string, error) { return "access", nil }
func (tokenStub) TTLSeconds() int64                                     { return 1800 }
func (tokenStub) RefreshTTLSeconds() int64                              { return 604800 }

func TestAuthenticationHandlersMapSuccessAndFailure(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := entity.User{ID: uuid.New(), PasswordHash: string(hash)}
	controller := &Server{application: service.New(authenticationStub{user: user}, tokenStub{})}
	login, err := controller.login(t.Context(), &LoginInput{Body: dto.LoginRequest{Username: "alice", Password: "password"}})
	if err != nil || login.Body.AccessToken != "access" || login.Body.RefreshToken == "" {
		t.Fatalf("login = %+v, error = %v", login, err)
	}
	if _, err := controller.logout(t.Context(), &RefreshInput{Body: dto.RefreshRequest{RefreshToken: login.Body.RefreshToken}}); err != nil {
		t.Fatalf("logout error = %v", err)
	}
	refreshed, err := controller.refresh(t.Context(), &RefreshInput{Body: dto.RefreshRequest{RefreshToken: login.Body.RefreshToken}})
	if err != nil || refreshed.Body.AccessToken != "access" || refreshed.Body.RefreshToken == "" {
		t.Fatalf("refresh = %+v, error = %v", refreshed, err)
	}
	controller.application = service.New(authenticationStub{err: errors.New("database failed")}, tokenStub{})
	var mapped *apiError
	if _, err := controller.login(t.Context(), &LoginInput{Body: dto.LoginRequest{Username: "alice", Password: "password"}}); !errors.As(err, &mapped) || mapped.code != dto.APIErrorCodeInternalError {
		t.Fatalf("login error = %v, want internal error", err)
	}
	if _, err := controller.logout(t.Context(), &RefreshInput{Body: dto.RefreshRequest{RefreshToken: "token"}}); !errors.As(err, &mapped) || mapped.code != dto.APIErrorCodeInternalError {
		t.Fatalf("logout error = %v, want internal error", err)
	}
}
