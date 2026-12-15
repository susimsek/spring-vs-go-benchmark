package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type authenticationRepository struct {
	service.Repository
	user    entity.User
	revoked bool
}

func (r *authenticationRepository) UserByUsername(_ context.Context, username string) (entity.User, error) {
	if username != r.user.Username {
		return entity.User{}, entity.ErrNotFound
	}
	return r.user, nil
}

func (*authenticationRepository) CreateRefreshToken(context.Context, entity.RefreshToken) error {
	return nil
}

func (r *authenticationRepository) RevokeRefreshToken(context.Context, string) error {
	r.revoked = true
	return nil
}

func TestLoginAndLogoutHTTP(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &authenticationRepository{user: entity.User{ID: testUserID, Username: "user", PasswordHash: string(hash)}}
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(repo, tokens), tokens).Handler()
	headers := map[string]string{"Content-Type": "application/json"}
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"username":"user","password":"wrong"}`, http.StatusUnauthorized},
		{`{"username":"missing","password":"password"}`, http.StatusUnauthorized},
	} {
		response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(tc.body), headers)
		assertProblem(t, response, tc.want, dto.APIErrorCodeUnauthorized)
	}
	response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"user","password":"password"}`), headers)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", response.StatusCode)
	}
	var login dto.LoginResponse
	if err := json.NewDecoder(response.Body).Decode(&login); err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if login.AccessToken == "" || login.RefreshToken == "" {
		t.Fatal("login did not return both tokens")
	}
	logout := fiberRequest(t, app, http.MethodPost, "/api/auth/logout", strings.NewReader(`{"refreshToken":"`+login.RefreshToken+`"}`), headers)
	defer func() { _ = logout.Body.Close() }()
	if logout.StatusCode != http.StatusNoContent || !repo.revoked {
		t.Fatalf("logout status = %d, revoked = %v", logout.StatusCode, repo.revoked)
	}
}
