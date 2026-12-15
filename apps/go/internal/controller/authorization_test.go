package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

var testUserID = uuid.MustParse("abcdefab-cdef-4abc-8def-abcdefabcdef")
var testAdminID = uuid.MustParse("11111111-1111-4111-8111-111111111111")

type adminRepository struct{ service.Repository }

func (adminRepository) ListUsers(_ context.Context, page, size int64) ([]entity.User, int64, error) {
	users := []entity.User{{ID: testAdminID, Username: "admin"}, {ID: testUserID, Username: "user"}}
	start := min(page*size, int64(len(users)))
	end := min(start+size, int64(len(users)))
	return users[start:end], int64(len(users)), nil
}

func TestMethodNotAllowedUsesFiberRoutes(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := manager.Issue(testAdminID, time.Now(), security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(adminRepository{}, manager), manager).Handler()
	for _, tc := range []struct {
		path    string
		allowed []string
	}{
		{"/api/admin/users", []string{"GET", "HEAD", "OPTIONS"}},
		{"/api/todos", []string{"GET", "HEAD", "OPTIONS", "POST"}},
		{"/api/todos/1", []string{"DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "PUT"}},
		{"/api/auth/login", []string{"OPTIONS", "POST"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := fiberRequest(t, app, http.MethodTrace, tc.path, nil, map[string]string{"Authorization": "Bearer " + token})
			defer func() { _ = response.Body.Close() }()
			allowed := strings.Split(response.Header.Get("Allow"), ",")
			for i := range allowed {
				allowed[i] = strings.TrimSpace(allowed[i])
			}
			slices.Sort(allowed)
			if !slices.Equal(allowed, tc.allowed) {
				t.Errorf("Allow = %v, want %v", allowed, tc.allowed)
			}
			assertProblem(t, response, http.StatusMethodNotAllowed, dto.APIErrorCodeMethodNotAllowed)
			options := fiberRequest(t, app, http.MethodOptions, tc.path, nil, map[string]string{"Authorization": "Bearer " + token})
			defer func() { _ = options.Body.Close() }()
			methods := strings.Split(options.Header.Get("Allow"), ",")
			for i := range methods {
				methods[i] = strings.TrimSpace(methods[i])
			}
			slices.Sort(methods)
			if options.StatusCode != http.StatusOK || !slices.Equal(methods, tc.allowed) {
				t.Errorf("OPTIONS: status = %d, Allow = %v, want 200 and %v", options.StatusCode, methods, tc.allowed)
			}
		})
	}
}

func TestAdminAuthorization(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(adminRepository{}, manager), manager).Handler()
	user, err := manager.Issue(testUserID, time.Now(), security.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := manager.Issue(testAdminID, time.Now(), security.RoleUser, security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	noRoles, err := manager.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"user", user, http.StatusForbidden},
		{"no roles", noRoles, http.StatusForbidden},
		{"admin", admin, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertAdminAuthorization(t, app, tc.token, tc.status)
		})
	}
	adminHeader := map[string]string{"Authorization": "Bearer " + admin}
	userHeader := map[string]string{"Authorization": "Bearer " + user}
	caseVariant := fiberRequest(t, app, http.MethodGet, "/api/Admin/users", nil, userHeader)
	if caseVariant.StatusCode != http.StatusNotFound {
		t.Fatalf("case-variant admin route returned %d, want 404", caseVariant.StatusCode)
	}
	_ = caseVariant.Body.Close()
	method := fiberRequest(t, app, http.MethodPut, "/api/admin/users", nil, adminHeader)
	defer func() { _ = method.Body.Close() }()
	if method.StatusCode != http.StatusMethodNotAllowed || method.Header.Get("Allow") != "GET, HEAD, OPTIONS" {
		t.Fatalf("unsupported admin method = %d Allow %q", method.StatusCode, method.Header.Get("Allow"))
	}
	notAcceptable := fiberRequest(t, app, http.MethodGet, "/api/admin/users", nil,
		map[string]string{"Authorization": "Bearer " + admin, "Accept": "application/xml"})
	defer func() { _ = notAcceptable.Body.Close() }()
	if notAcceptable.StatusCode != http.StatusNotAcceptable {
		t.Fatalf("unacceptable admin response media type returned %d", notAcceptable.StatusCode)
	}
	response := fiberRequest(t, app, http.MethodGet, "/api/todos/0", nil, map[string]string{"Authorization": "Bearer " + noRoles})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("role-free token cannot use regular routes: %d", response.StatusCode)
	}
}

func assertAdminAuthorization(t *testing.T, app *fiber.App, token string, status int) {
	t.Helper()
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	response := fiberRequest(t, app, http.MethodGet, "/api/admin/users", nil, headers)
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != status {
		t.Fatalf("status = %d, want %d", response.StatusCode, status)
	}
	if status == http.StatusForbidden && !strings.Contains(response.Header.Get("WWW-Authenticate"), `error="insufficient_scope"`) {
		t.Error("403 response lacks insufficient_scope Bearer challenge")
	}
	if status == http.StatusOK {
		assertAdminUsersPage(t, response)
	}
}

func assertAdminUsersPage(t *testing.T, response *http.Response) {
	t.Helper()
	var page struct {
		Content []map[string]any `json:"content"`
		Page    dto.PageMetadata `json:"page"`
	}
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if len(page.Content) != 2 || page.Content[0]["username"] != "admin" || len(page.Content[0]) != 2 || page.Page.TotalElements != 2 {
		t.Fatalf("unexpected users: %+v", page)
	}
}

func TestAdminOpenAPI(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(adminRepository{}, manager), manager)
	server.Handler()
	operation := server.api.OpenAPI().Paths["/api/admin/users"].Get
	if operation == nil || operation.OperationID != "listUsers" || len(operation.Security) == 0 {
		t.Fatal("admin operation must document bearer security")
	}
	if _, ok := operation.Responses["422"]; !ok {
		t.Error("admin list must document pagination validation")
	}
	for _, status := range []string{"200", "401", "403", "422", "default"} {
		if _, ok := operation.Responses[status]; !ok {
			t.Errorf("missing response %s", status)
		}
	}
}

func TestInvalidAuthoritiesClaimRejected(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	manager, err := security.NewManager(secret, testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(adminRepository{}, manager), manager).Handler()
	for _, tc := range []struct {
		name  string
		value any
		want  int
	}{
		{"string", "ROLE_ADMIN", 401}, {"number", 3, 401}, {"object", map[string]any{}, 401},
		{"null entry", []any{nil}, 403}, {"mixed array", []any{"ROLE_ADMIN", 1}, 401},
		{"null claim", nil, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			claims := jwt.MapClaims{"iss": testIssuer, "sub": testAdminID.String(), "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "authorities": tc.value}
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
			if err != nil {
				t.Fatal(err)
			}
			response := fiberRequest(t, app, http.MethodGet, "/api/admin/users", nil, map[string]string{"Authorization": "Bearer " + token})
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.want)
			}
		})
	}
}

func TestAdminPagination(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := manager.Issue(testAdminID, time.Now(), security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(adminRepository{}, manager), manager).Handler()
	headers := map[string]string{"Authorization": "Bearer " + token}
	for _, tc := range []struct {
		query         string
		status        int
		name          string
		number, total int64
	}{
		{"?page=0&size=1", 200, "admin", 0, 2},
		{"?page=1&size=1", 200, "user", 1, 2},
		{"?page=-1", 422, "", 0, 0},
		{"?size=101", 422, "", 0, 0},
	} {
		response := fiberRequest(t, app, http.MethodGet, "/api/admin/users"+tc.query, nil, headers)
		if response.StatusCode != tc.status {
			t.Fatalf("%s: status %d", tc.query, response.StatusCode)
		}
		if tc.status == 200 {
			var page dto.UserPageResponse
			if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
				t.Fatal(err)
			}
			if len(page.Content) != 1 || page.Content[0].Username != tc.name || page.Page.Number != tc.number || page.Page.TotalElements != tc.total {
				t.Fatalf("%s: %+v", tc.query, page)
			}
		}
		_ = response.Body.Close()
	}
}

type invalidRefreshRepository struct{ service.Repository }

func (invalidRefreshRepository) RotateRefreshToken(context.Context, string, string, time.Duration) (entity.User, error) {
	return entity.User{}, entity.ErrInvalidRefreshToken
}

func TestRefreshIsPublicAndNotCacheable(t *testing.T) {
	manager, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(invalidRefreshRepository{}, manager), manager).Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/auth/refresh", strings.NewReader(`{"refreshToken":"`+strings.Repeat("a", 43)+`"}`), map[string]string{"Content-Type": "application/json"})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusUnauthorized || response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status = %d, cache = %q", response.StatusCode, response.Header.Get("Cache-Control"))
	}
}
