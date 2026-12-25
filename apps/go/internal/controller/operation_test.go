package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/danielgtaylor/huma/v2"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

type deleteRepository struct{ service.Repository }

func (deleteRepository) DeleteTodo(context.Context, uuid.UUID, int64) error { return nil }

func TestDeleteUsesNoContentDefault(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(deleteRepository{}, tokens), tokens)
	app := server.Handler()
	response := fiberRequest(t, app, http.MethodDelete, "/api/todos/1", nil, map[string]string{"Authorization": "Bearer " + token})
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusNoContent || len(body) != 0 {
		t.Fatalf("DELETE: status %d, body %q, read error %v", response.StatusCode, body, err)
	}
	if _, ok := server.api.OpenAPI().Paths["/api/todos/{id}"].Delete.Responses["204"]; !ok {
		t.Fatal("DELETE OpenAPI response does not document 204")
	}
}

func TestPatchValidation(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, contentType, body string
		status                  int
		field                   string
	}{
		{"/api/todos/x", "application/json", `{`, 400, ""},
		{"/api/todos/x", "application/json", `{"title":" "}`, 422, ""},
		{"/api/todos/0", "application/xml", `{"title":" "}`, 415, ""},
		{"/api/todos/1", "application/merge-patch+json", `{"completed":true}`, 415, ""},
		{"/api/todos/x", "", `{}`, 415, ""},
		{"/api/todos/0", "application/json", `{`, 400, ""},
	} {
		headers := map[string]string{"Authorization": "Bearer " + token, "Content-Type": tc.contentType}
		resp := fiberRequest(t, app, http.MethodPatch, tc.path, strings.NewReader(tc.body), headers)
		var problem struct {
			Violations []struct {
				Field string `json:"field"`
			} `json:"violations"`
		}
		err := json.NewDecoder(resp.Body).Decode(&problem)
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != tc.status {
			t.Errorf("%s %s: status %d, decode %v", tc.path, tc.contentType, resp.StatusCode, err)
			continue
		}
		if tc.field != "" && (len(problem.Violations) != 1 || problem.Violations[0].Field != tc.field) {
			t.Errorf("%s: violations %+v", tc.path, problem.Violations)
		}
	}
}

func TestAcceptNegotiationAndRoutePrecedence(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now(), security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	for _, tc := range []struct {
		method, path, body, contentType string
		status                          int
	}{
		{http.MethodPost, "/api/auth/login", `{`, "application/json", http.StatusNotAcceptable},
		{http.MethodGet, "/api/todos/0", "", "", http.StatusNotAcceptable},
		{http.MethodHead, "/api/todos/0", "", "", http.StatusNotAcceptable},
		{http.MethodHead, "/api/admin/users", "", "", http.StatusNotAcceptable},
		{http.MethodPatch, "/api/todos/0", `{`, "application/json", http.StatusNotAcceptable},
		{http.MethodPut, "/api/todos/0", "", "", http.StatusNotAcceptable},
		{http.MethodGet, "/api/auth/login", "", "", http.StatusMethodNotAllowed},
		{http.MethodOptions, "/api/todos", "", "", http.StatusOK},
		{http.MethodGet, "/api/unknown", "", "", http.StatusNotFound},
		{http.MethodDelete, "/api/todos/0", "", "", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			headers := map[string]string{"Authorization": "Bearer " + token, "Accept": "application/xml"}
			if tc.contentType != "" {
				headers["Content-Type"] = tc.contentType
			}
			response := fiberRequest(t, app, tc.method, tc.path, strings.NewReader(tc.body), headers)
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.status)
			}
		})
	}
}

type pageRepository struct {
	service.Repository
	page, size int64
}

type titleRepository struct {
	service.Repository
	title string
}

func (r *titleRepository) CreateTodo(_ context.Context, userID uuid.UUID, title string, completed bool) (entity.Todo, error) {
	r.title = title
	return entity.Todo{ID: 1, UserID: userID, Title: title, Completed: completed}, nil
}

func (r *titleRepository) PatchTodo(_ context.Context, userID uuid.UUID, id int64, title *string, completed *bool) (entity.Todo, error) {
	r.title = *title
	return entity.Todo{ID: id, UserID: userID, Title: *title, Completed: *completed}, nil
}

func TestTodoTitlesPreserveWhitespaceAndValidateRawLengthAtRequestBoundary(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data := &titleRepository{}
	app := NewServer(service.New(data, tokens), tokens).Handler()
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodPost, "/api/todos", http.StatusCreated},
		{http.MethodPut, "/api/todos/1", http.StatusOK},
		{http.MethodPatch, "/api/todos/1", http.StatusOK},
	} {
		t.Run(tc.method, func(t *testing.T) {
			validTitle := " \t" + strings.Repeat("😀", 196) + " \n"
			body, err := json.Marshal(map[string]any{"title": validTitle, "completed": false})
			if err != nil {
				t.Fatal(err)
			}
			headers := map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"}
			response := fiberRequest(t, app, tc.method, tc.path, strings.NewReader(string(body)), headers)
			_ = response.Body.Close()
			if response.StatusCode != tc.status || data.title != validTitle {
				t.Fatalf("status = %d, stored title = %q", response.StatusCode, data.title)
			}
			body, err = json.Marshal(map[string]any{"title": " " + strings.Repeat("😀", 200), "completed": false})
			if err != nil {
				t.Fatal(err)
			}
			response = fiberRequest(t, app, tc.method, tc.path, strings.NewReader(string(body)), headers)
			_ = response.Body.Close()
			if response.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("long title status = %d", response.StatusCode)
			}
		})
	}
}

func TestBlankTodoTitlesAreRejectedOnce(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data := &titleRepository{title: "unchanged"}
	app := NewServer(service.New(data, tokens), tokens).Handler()
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		path := "/api/todos/1"
		if method == http.MethodPost {
			path = "/api/todos"
		}
		for _, title := range []string{"", " \t\n", "\v", "\u2003", " \u00a0 \t"} {
			t.Run(method+"/"+fmt.Sprintf("%q", title), func(t *testing.T) {
				body, err := json.Marshal(map[string]any{"title": title, "completed": false})
				if err != nil {
					t.Fatal(err)
				}
				response := fiberRequest(t, app, method, path, strings.NewReader(string(body)), map[string]string{
					"Authorization": "Bearer " + token, "Content-Type": "application/json",
				})
				defer func() { _ = response.Body.Close() }()
				var problem struct {
					Violations []struct {
						Field   string `json:"field"`
						Code    string `json:"code"`
						Message string `json:"message"`
					} `json:"violations"`
				}
				if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
					t.Fatal(err)
				}
				code := "REQUIRED"
				if method == http.MethodPatch {
					code = "INVALID_VALUE"
				}
				if response.StatusCode != http.StatusUnprocessableEntity || len(problem.Violations) != 1 ||
					problem.Violations[0].Field != "title" || problem.Violations[0].Code != code ||
					problem.Violations[0].Message != "This field is required." || data.title != "unchanged" {
					t.Fatalf("status = %d, violations = %+v, stored title = %q", response.StatusCode, problem.Violations, data.title)
				}
			})
		}
	}
}

func TestUnicodeBlankTitleAndMissingCompletedAreBothReported(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	response := fiberRequest(t, app, http.MethodPut, "/api/todos/1", strings.NewReader(`{"title":"\u2003"}`), map[string]string{
		"Authorization": "Bearer " + token, "Content-Type": "application/json",
	})
	defer func() { _ = response.Body.Close() }()
	var problem struct {
		Violations []struct {
			Field string `json:"field"`
		} `json:"violations"`
	}
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	fields := make(map[string]int)
	for _, violation := range problem.Violations {
		fields[violation.Field]++
	}
	if response.StatusCode != http.StatusUnprocessableEntity || fields["title"] != 1 || fields["completed"] != 1 || len(problem.Violations) != 2 {
		t.Fatalf("status = %d, violations = %+v", response.StatusCode, problem.Violations)
	}
}

func (r *pageRepository) ListTodos(_ context.Context, _ uuid.UUID, page, size int64, _ *bool) ([]entity.Todo, int64, error) {
	r.page, r.size = page, size
	return nil, 0, nil
}

func (r *pageRepository) ListUsers(_ context.Context, page, size int64) ([]entity.User, int64, error) {
	r.page, r.size = page, size
	return nil, 0, nil
}

func TestPageParametersUseHumaValidation(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	data := &pageRepository{}
	app := NewServer(service.New(data, tokens), tokens).Handler()
	token, err := tokens.Issue(testUserID, time.Now(), security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Authorization": "Bearer " + token}
	for _, test := range []struct {
		query      string
		status     int
		page, size int64
	}{
		{"?page=+1&size=+1", http.StatusUnprocessableEntity, 0, 0},
		{"?page=1%202&size=1%202", http.StatusUnprocessableEntity, 0, 0},
		{"?page=0x10&size=%23010", http.StatusUnprocessableEntity, 0, 0},
		{"?page=+++&size=+++", http.StatusUnprocessableEntity, 0, 0},
		{"?page=&size=", http.StatusOK, 0, 20},
		{"?page=01&size=20", http.StatusOK, 1, 20},
		{"?page=-1", http.StatusUnprocessableEntity, 0, 0},
		{"?size=101", http.StatusUnprocessableEntity, 0, 0},
		{"?page=2147483648", http.StatusUnprocessableEntity, 0, 0},
		{"?page=999&size=100", http.StatusOK, 999, 100},
		{"?page=1000&size=100", http.StatusUnprocessableEntity, 0, 0},
	} {
		for _, path := range []string{"/api/todos", "/api/admin/users"} {
			response := fiberRequest(t, app, http.MethodGet, path+test.query, nil, headers)
			_ = response.Body.Close()
			if response.StatusCode != test.status {
				t.Errorf("%s%s: status %d, want %d", path, test.query, response.StatusCode, test.status)
				continue
			}
			if test.status == http.StatusOK && (data.page != test.page || data.size != test.size) {
				t.Errorf("%s%s: page %d size %d", path, test.query, data.page, data.size)
			}
		}
	}
}

func TestGeneratedErrorResponsesUseProblemDetails(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(nil, tokens), tokens)
	server.Handler()
	list := server.api.OpenAPI().Paths["/api/todos"].Get
	for _, param := range list.Parameters {
		if param.Name != "page" && param.Name != "size" {
			continue
		}
		if param.Schema == nil || param.Schema.Type != "integer" || param.Schema.Minimum == nil || (param.Name == "size" && param.Schema.Maximum == nil) {
			t.Errorf("%s has invalid integer schema: %+v", param.Name, param.Schema)
		}
	}
	operation := server.api.OpenAPI().Paths["/api/auth/login"].Post
	for status, name := range map[string]string{"400": "BadRequest", "401": "InvalidCredentials", "default": "Problem"} {
		response := operation.Responses[status]
		if response == nil || response.Ref != "#/components/responses/"+name {
			t.Errorf("login response %s does not reference %s: %+v", status, name, response)
		}
	}
	if response := list.Responses["401"]; response == nil || response.Ref != "#/components/responses/Unauthorized" {
		t.Errorf("protected response 401 does not reference Unauthorized: %+v", response)
	}
	assertProblemResponseSchemas(t, server.api.OpenAPI(), operation)
	response := operation.Responses["422"].Content["application/problem+json"]
	if response.Examples["validationError"] == nil {
		t.Errorf("status %d is missing its validation example", http.StatusUnprocessableEntity)
	}
}

func assertProblemResponseSchemas(t *testing.T, openAPI *huma.OpenAPI, operation *huma.Operation) {
	t.Helper()
	for _, status := range []string{"400", "401", "422", "default"} {
		response := operation.Responses[status]
		if response != nil && response.Ref != "" {
			response = openAPI.Components.Responses[strings.TrimPrefix(response.Ref, "#/components/responses/")]
		}
		if response == nil || response.Content["application/problem+json"] == nil {
			t.Fatalf("status %s is missing Problem Details content", status)
		}
		schema := response.Content["application/problem+json"].Schema
		if schema == nil || schema.Ref == "" || openAPI.Components.Schemas.SchemaFromRef(schema.Ref) == nil {
			t.Fatalf("status %s is missing registered Problem Details schema", status)
		}
	}
}

func TestOpenAPIPreservesCustomDefaultResponse(t *testing.T) {
	openapi := &huma.OpenAPI{Components: &huma.Components{Responses: map[string]*huma.Response{}}}
	custom := &huma.Response{Description: "Custom response"}
	explicit500 := &huma.Response{Description: "Explicit server error"}
	op := &huma.Operation{Responses: map[string]*huma.Response{"default": custom, "500": explicit500}}

	customizeOperation(openapi, op)

	if op.Responses["default"] != custom || op.Responses["500"] != explicit500 {
		t.Fatalf("custom responses were replaced: %+v", op.Responses)
	}
}

func TestOpenAPIResponseStatuses(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(nil, tokens), tokens)
	server.Handler()
	paths := server.api.OpenAPI().Paths
	cases := []struct {
		name     string
		op       *huma.Operation
		statuses []string
	}{
		{"login", paths["/api/auth/login"].Post, []string{"200", "400", "401", "422", "default"}},
		{"refreshToken", paths["/api/auth/refresh"].Post, []string{"200", "400", "401", "422", "default"}},
		{"logout", paths["/api/auth/logout"].Post, []string{"204", "400", "422", "default"}},
		{"listTodos", paths["/api/todos"].Get, []string{"200", "401", "422", "default"}},
		{"createTodo", paths["/api/todos"].Post, []string{"201", "400", "401", "422", "default"}},
		{"getTodo", paths["/api/todos/{id}"].Get, []string{"200", "401", "404", "422", "default"}},
		{"updateTodo", paths["/api/todos/{id}"].Put, []string{"200", "400", "401", "404", "422", "default"}},
		{"patchTodo", paths["/api/todos/{id}"].Patch, []string{"200", "400", "401", "404", "422", "default"}},
		{"deleteTodo", paths["/api/todos/{id}"].Delete, []string{"204", "401", "404", "422", "default"}},
		{"listUsers", paths["/api/admin/users"].Get, []string{"200", "401", "403", "422", "default"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.op.Responses) != len(tc.statuses) {
				t.Errorf("responses = %v, want %v", tc.op.Responses, tc.statuses)
			}
			for _, status := range tc.statuses {
				if _, ok := tc.op.Responses[status]; !ok {
					t.Errorf("missing response %s", status)
				}
			}
		})
	}
}

type createRepository struct{ service.Repository }

func (createRepository) CreateTodo(_ context.Context, userID uuid.UUID, title string, completed bool) (entity.Todo, error) {
	return entity.Todo{ID: 42, UserID: userID, Title: title, Completed: completed}, nil
}

func TestCreateLocation(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(createRepository{}, tokens), tokens)
	app := server.Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/todos", strings.NewReader(`{"title":"task"}`), map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated || response.Header.Get("Location") != "/api/todos/42" {
		t.Fatalf("status = %d, location = %q", response.StatusCode, response.Header.Get("Location"))
	}
	operation := server.api.OpenAPI().Paths["/api/todos"].Post
	if operation.Responses["201"].Headers["Location"] == nil {
		t.Fatal("201 must document Location")
	}
}

type updateRepository struct{ service.Repository }

func (updateRepository) PatchTodo(_ context.Context, userID uuid.UUID, id int64, title *string, completed *bool) (entity.Todo, error) {
	return entity.Todo{ID: id, UserID: userID, Title: *title, Completed: *completed}, nil
}

func TestPutReplacesTodoAndRequiresBothFields(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(updateRepository{}, tokens), tokens).Handler()
	headers := map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"}
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"title":"replacement","completed":false}`, 200},
		{`{"title":"replacement"}`, 422},
		{`{"completed":false}`, 422},
		{`{"title":"replacement","completed":null}`, 422},
		{`{"title":null,"completed":true}`, 422},
	} {
		response := fiberRequest(t, app, http.MethodPut, "/api/todos/1", strings.NewReader(tc.body), headers)
		if response.StatusCode != tc.status {
			t.Errorf("%s: status = %d, want %d", tc.body, response.StatusCode, tc.status)
		}
		_ = response.Body.Close()
	}
}

func TestPutCompletedValidationDetails(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(updateRepository{}, tokens), tokens).Handler()
	for _, tc := range []struct{ body, code, message string }{
		{`{"title":"task"}`, "REQUIRED", "This field is required."},
		{`{"title":"task","completed":null}`, "REQUIRED", "This field is required."},
		{`{"title":"task","completed":"false"}`, "INVALID_VALUE", "This field has an invalid value."},
	} {
		response := fiberRequest(t, app, http.MethodPut, "/api/todos/1", strings.NewReader(tc.body), map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"})
		var problem struct {
			Violations []struct {
				Field   string `json:"field"`
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"violations"`
		}
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != 422 || len(problem.Violations) != 1 || problem.Violations[0].Field != "completed" || problem.Violations[0].Code != tc.code || problem.Violations[0].Message != tc.message {
			t.Errorf("%s: status %d, violations %+v", tc.body, response.StatusCode, problem.Violations)
		}
	}
}
