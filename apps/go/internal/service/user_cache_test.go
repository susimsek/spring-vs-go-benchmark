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

type userCacheRepository struct {
	Repository
	user      entity.User
	lookups   int
	refreshes int
}

func (r *userCacheRepository) UserByUsername(_ context.Context, name string) (entity.User, error) {
	r.lookups++
	if name != r.user.Username {
		return entity.User{}, entity.ErrNotFound
	}
	return r.user, nil
}

func (*userCacheRepository) CreateRefreshToken(context.Context, entity.RefreshToken) error {
	return nil
}

func (r *userCacheRepository) RotateRefreshToken(context.Context, string, string, time.Duration) (entity.User, error) {
	r.refreshes++
	return entity.User{}, entity.ErrInvalidRefreshToken
}

func TestLoginUserCache(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &userCacheRepository{user: entity.User{ID: uuid.New(), Username: "alice", PasswordHash: string(hash)}}
	cache, err := NewCache(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", "test", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewWithCache(repo, tokens, cache)
	ctx := context.Background()
	if _, err := app.Login(ctx, dto.LoginRequest{Username: "alice", Password: "password"}); err != nil {
		t.Fatal(err)
	}
	cache.users.Wait()
	if _, err := app.Login(ctx, dto.LoginRequest{Username: "alice", Password: "wrong"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("incorrect password: %v", err)
	}
	if _, err := app.Login(ctx, dto.LoginRequest{Username: "alice", Password: "password"}); err != nil {
		t.Fatal(err)
	}
	if repo.lookups != 1 {
		t.Fatalf("expected one user lookup; got %d", repo.lookups)
	}
	for range 2 {
		if _, err := app.Login(ctx, dto.LoginRequest{Username: "missing", Password: "password"}); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("unknown user: %v", err)
		}
	}
	if repo.lookups != 3 {
		t.Fatalf("unknown user must not be cached; got %d lookups", repo.lookups)
	}
	for range 2 {
		if _, err := app.Refresh(ctx, dto.RefreshRequest{RefreshToken: "bad"}); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("invalid refresh token: %v", err)
		}
	}
	if repo.refreshes != 2 {
		t.Fatalf("refresh token must always be checked; got %d checks", repo.refreshes)
	}
}

func TestLoginUserCacheExpiresAfterExternalPasswordChange(t *testing.T) {
	oldHash, err := bcrypt.GenerateFromPassword([]byte("old-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte("new-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &userCacheRepository{user: entity.User{ID: uuid.New(), Username: "alice", PasswordHash: string(oldHash)}}
	cache, err := NewCache(150 * time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", "test", 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewWithCache(repo, tokens, cache)
	ctx := context.Background()
	login := dto.LoginRequest{Username: "alice", Password: "old-password"}
	if _, err := app.Login(ctx, login); err != nil {
		t.Fatal(err)
	}
	cache.users.Wait()
	repo.user.PasswordHash = string(newHash)
	if _, err := app.Login(ctx, login); err != nil {
		t.Fatalf("old hash is cached until TTL: %v", err)
	}
	time.Sleep(160 * time.Millisecond)
	if _, err := app.Login(ctx, login); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("old password after expiry: %v", err)
	}
	if _, err := app.Login(ctx, dto.LoginRequest{Username: "alice", Password: "new-password"}); err != nil {
		t.Fatal(err)
	}
}
