package service

import (
	"context"
	"errors"
	"testing"
	"time"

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

type authRepository struct {
	Repository
	user      entity.User
	lookupErr error
	storeErr  error
	rotateErr error
	revokeErr error
	revoked   string
}

type failingTokenIssuer struct {
	err error
}

func (f failingTokenIssuer) Issue(uuid.UUID, time.Time, ...string) (string, error) {
	return "", f.err
}

func (f failingTokenIssuer) TTLSeconds() int64 { return 1800 }

func (f failingTokenIssuer) RefreshTTLSeconds() int64 { return 604800 }

func (r *authRepository) UserByUsername(context.Context, string) (entity.User, error) {
	return r.user, r.lookupErr
}

func (r *authRepository) CreateRefreshToken(context.Context, entity.RefreshToken) error {
	return r.storeErr
}

func (r *authRepository) RotateRefreshToken(context.Context, string, string, time.Duration) (entity.User, error) {
	return r.user, r.rotateErr
}

func (r *authRepository) RevokeRefreshToken(_ context.Context, hash string) error {
	r.revoked = hash
	return r.revokeErr
}

func TestAuthenticationFailurePaths(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", "test", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	dbErr := errors.New("database unavailable")
	cases := []struct {
		name       string
		repository authRepository
		request    dto.LoginRequest
		want       error
	}{
		{"invalid username", authRepository{}, dto.LoginRequest{Username: "a\x00b", Password: "password"}, ErrInvalidInput},
		{"password too long", authRepository{}, dto.LoginRequest{Username: "user", Password: string(make([]byte, 73))}, ErrInvalidInput},
		{"unknown user", authRepository{lookupErr: entity.ErrNotFound}, dto.LoginRequest{Username: "user", Password: "password"}, ErrUnauthorized},
		{"lookup failed", authRepository{lookupErr: dbErr}, dto.LoginRequest{Username: "user", Password: "password"}, dbErr},
		{"wrong password", authRepository{user: entity.User{PasswordHash: string(hash)}}, dto.LoginRequest{Username: "user", Password: "wrong"}, ErrUnauthorized},
		{"store failed", authRepository{user: entity.User{ID: uuid.New(), PasswordHash: string(hash)}, storeErr: dbErr}, dto.LoginRequest{Username: "user", Password: "password"}, dbErr},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(&tc.repository, manager).Login(t.Context(), tc.request)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRefreshAndLogout(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", "test", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	repository := &authRepository{user: entity.User{ID: uuid.New()}}
	app := New(repository, manager)
	response, err := app.Refresh(t.Context(), dto.RefreshRequest{RefreshToken: "old"})
	if err != nil || response.AccessToken == "" || response.RefreshToken == "" || response.RefreshToken == "old" {
		t.Fatalf("refresh failed: %v", err)
	}
	if err := app.Logout(t.Context(), dto.RefreshRequest{RefreshToken: response.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if repository.revoked != hashRefreshToken(response.RefreshToken) {
		t.Fatal("logout must revoke the token hash")
	}
	repository.rotateErr = entity.ErrInvalidRefreshToken
	if _, err := app.Refresh(t.Context(), dto.RefreshRequest{RefreshToken: "old"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("invalid refresh: %v", err)
	}
	repository.revokeErr = errors.New("database unavailable")
	if err := app.Logout(t.Context(), dto.RefreshRequest{RefreshToken: "old"}); !errors.Is(err, repository.revokeErr) {
		t.Fatalf("revoke error: %v", err)
	}
}

func TestAuthenticationPropagatesTokenAndDatabaseFailures(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	signingError := errors.New("signing failed")
	repository := &authRepository{user: entity.User{ID: uuid.New(), PasswordHash: string(hash)}}
	app := New(repository, failingTokenIssuer{err: signingError})
	if _, err := app.Login(t.Context(), dto.LoginRequest{Username: "user", Password: "password"}); !errors.Is(err, signingError) {
		t.Fatalf("login error = %v, want signing error", err)
	}
	if _, err := app.Refresh(t.Context(), dto.RefreshRequest{RefreshToken: "old"}); !errors.Is(err, signingError) {
		t.Fatalf("refresh error = %v, want signing error", err)
	}
	databaseError := errors.New("database unavailable")
	repository.rotateErr = databaseError
	if _, err := app.Refresh(t.Context(), dto.RefreshRequest{RefreshToken: "old"}); !errors.Is(err, databaseError) {
		t.Fatalf("refresh error = %v, want database error", err)
	}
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
