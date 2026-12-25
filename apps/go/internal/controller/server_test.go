package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

func TestLoginIgnoresUnknownFields(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	user := entity.User{ID: testUserID, PasswordHash: "$2a$10$.mTNN2CcLCNMvYl5HpdD0erMAyDPUyRWn71rCEgV3gRo/KVKelh0G"}
	app := NewServer(service.New(authenticationStub{user: user}, tokenStub{}), tokens).Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"user","password":"benchmark123","extra":true}`), map[string]string{"Content-Type": "application/json"})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("login with additional field = %d, want 200", response.StatusCode)
	}
}

func TestHumaFiberDocsAndGeneratedProblemSchema(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()

	assertAPIDocumentation(t, app)

	response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":`), map[string]string{"Content-Type": "application/json"})
	assertProblem(t, response, http.StatusBadRequest, dto.APIErrorCodeBadRequest)
	response = fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`null`), map[string]string{"Content-Type": "application/json"})
	assertProblem(t, response, http.StatusBadRequest, dto.APIErrorCodeBadRequest)
	response = fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"benchuser0001","extra":true}`), map[string]string{"Content-Type": "application/json"})
	assertProblem(t, response, http.StatusUnprocessableEntity, dto.APIErrorCodeValidationError)
	response = fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"benchuser0001","password":"benchmark123"}`), map[string]string{"Content-Type": "text/plain"})
	assertProblem(t, response, http.StatusUnsupportedMediaType, dto.APIErrorCodeUnsupportedMediaType)
	response = fiberRequest(t, app, http.MethodGet, "/livez", nil, map[string]string{"Accept": "application/xml"})
	if response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("Fiber liveness response = %d %q, want JSON 200", response.StatusCode, response.Header.Get("Content-Type"))
	}
	var health map[string]string
	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || len(health) != 1 || health["status"] != "OK" {
		t.Fatalf("health response = %d %+v", response.StatusCode, health)
	}

	response = fiberRequest(t, app, http.MethodGet, "/api/todos", nil, nil)
	assertProblem(t, response, http.StatusUnauthorized, dto.APIErrorCodeUnauthorized)
	response = fiberRequest(t, app, http.MethodGet, "/api/todos", nil, map[string]string{"Authorization": "Bearer invalid"})
	assertProblem(t, response, http.StatusUnauthorized, dto.APIErrorCodeUnauthorized)
	response = fiberRequest(t, app, http.MethodGet, "/api/todos", nil, map[string]string{"Accept": "*/*"})
	assertProblem(t, response, http.StatusUnauthorized, dto.APIErrorCodeUnauthorized)

	validToken, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	authHeader := map[string]string{"Authorization": "Bearer " + validToken}
	response = fiberRequest(t, app, http.MethodGet, "/api/todos?completed=invalid", nil, authHeader)
	assertProblem(t, response, http.StatusUnprocessableEntity, dto.APIErrorCodeValidationError)
	response = fiberRequest(t, app, http.MethodGet, "/api/todos/0", nil, authHeader)
	assertProblem(t, response, http.StatusUnprocessableEntity, dto.APIErrorCodeValidationError)
	response = fiberRequest(t, app, http.MethodGet, "/api/todos/not-an-id", nil, authHeader)
	assertProblem(t, response, http.StatusUnprocessableEntity, dto.APIErrorCodeValidationError)
	response = fiberRequest(t, app, http.MethodPut, "/api/todos", nil, authHeader)
	assertProblem(t, response, http.StatusMethodNotAllowed, dto.APIErrorCodeMethodNotAllowed)

	response = fiberRequest(t, app, http.MethodGet, "/missing", nil, nil)
	assertProblem(t, response, http.StatusNotFound, dto.APIErrorCodeNotFound)
}

func assertAPIDocumentation(t *testing.T, app *fiber.App) {
	t.Helper()
	for _, path := range []string{"/openapi.yaml", "/docs"} {
		response := fiberRequest(t, app, http.MethodGet, path, nil, nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned %d", path, response.StatusCode)
		}
		body := readResponse(t, response)
		if len(body) == 0 {
			t.Fatalf("GET %s returned an empty document", path)
		}
		if path == "/openapi.yaml" {
			assertOpenAPISchema(t, body)
		}
	}
}

func assertOpenAPISchema(t *testing.T, body []byte) {
	t.Helper()
	for _, expected := range []string{
		"openapi: 3.1.0", "operationId: login", "operationId: patchTodo", "bearerAuth",
		"application/json:", "application/problem+json:",
		"LoginRequest", "CreateTodoRequest", "PatchTodoRequest", "tokenType:", "accessToken:", "expiresIn:",
		"name: page", "name: size", "totalElements:", "totalPages:",
		"type:", "code:", "timestamp:", `"422":`, "VALIDATION_ERROR",
		"Todo title.",
	} {
		if !strings.Contains(string(body), expected) {
			t.Errorf("generated OpenAPI document is missing %q", expected)
		}
	}
	if strings.Contains(string(body), "messageKey:") || strings.Contains(string(body), "MessageKey:") {
		t.Error("OpenAPI must not expose internal validation message keys")
	}
	if strings.Contains(string(body), "instance:") {
		t.Error("OpenAPI must not expose a non-unique route path as a problem instance")
	}
	if strings.Contains(string(body), "application/octet-stream") {
		t.Error("OpenAPI document exposes the raw-body adapter type as a content type")
	}
	for _, stale := range []string{"name: limit", "name: offset", "limit:", "offset:", "token_type:", "access_token:", "expires_in:"} {
		if strings.Contains(string(body), stale) {
			t.Errorf("OpenAPI document contains stale pagination field %q", stale)
		}
	}
	for _, excluded := range []string{"/livez:", "/readyz:", "/metrics:"} {
		if strings.Contains(string(body), excluded) {
			t.Errorf("OpenAPI document should exclude Fiber observability route %q", excluded)
		}
	}
}

func TestFiberErrorHandlerPreservesStatusAndProblemCode(t *testing.T) {
	server := &Server{}
	app := fiber.New(fiber.Config{ErrorHandler: server.fiberErrorHandler})
	for _, tc := range []struct {
		status int
		code   dto.APIErrorCode
	}{
		{http.StatusPaymentRequired, dto.APIErrorCodePaymentRequired},
		{http.StatusTooManyRequests, dto.APIErrorCodeTooManyRequests},
		{http.StatusConflict, "CONFLICT"},
		{499, "HTTP_499"},
	} {
		app.Get("/"+strconv.Itoa(tc.status), func(c fiber.Ctx) error { return fiber.NewError(tc.status) })
		response := fiberRequest(t, app, http.MethodGet, "/"+strconv.Itoa(tc.status), nil, nil)
		assertProblem(t, response, tc.status, tc.code)
		problem := problemForRequestError(tc.status)
		if problem.Status != tc.status || problem.Code != tc.code {
			t.Errorf("Huma status %d: got status %d code %q", tc.status, problem.Status, problem.Code)
		}
	}
}

func TestPatchOpenAPIDocumentsNullAsOmittedAndRawLength(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(nil, tokens), tokens)
	server.Handler()

	operation := server.api.OpenAPI().Paths["/api/todos/{id}"].Patch
	schema := operation.RequestBody.Content["application/json"].Schema
	registry := server.api.OpenAPI().Components.Schemas
	for schema != nil && schema.Ref != "" {
		schema = registry.SchemaFromRef(schema.Ref)
	}
	if schema == nil {
		t.Fatal("patch request schema is missing")
	}
	title := schema.Properties["title"]
	if title == nil {
		t.Fatal("patch title schema is missing")
	}
	if !title.Nullable {
		t.Error("patch title schema must allow null")
	}
	if title.MinLength == nil || *title.MinLength != 1 {
		t.Errorf("patch title minLength = %v, want 1", title.MinLength)
	}
	if title.MaxLength == nil || *title.MaxLength != 200 {
		t.Errorf("patch title maxLength = %v, want 200", title.MaxLength)
	}
	if title.Pattern != patchTitlePattern {
		t.Errorf("patch title pattern = %q, want %q", title.Pattern, patchTitlePattern)
	}
}

func TestCreateAndUpdateSchemasDocumentTitleConstraints(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer(service.New(nil, tokens), tokens)
	server.Handler()

	operation := server.api.OpenAPI().Paths["/api/todos"].Post
	registry := server.api.OpenAPI().Components.Schemas
	schema := operation.RequestBody.Content["application/json"].Schema
	for schema != nil && schema.Ref != "" {
		schema = registry.SchemaFromRef(schema.Ref)
	}
	if schema == nil {
		t.Fatal("create request schema is missing")
	}

	title := schema.Properties["title"]
	if title == nil || title.MinLength == nil || *title.MinLength != 1 || title.MaxLength == nil || *title.MaxLength != 200 {
		t.Fatalf("create title schema = %v, want minLength 1 and maxLength 200", title)
	}
	if title.Pattern != titlePattern {
		t.Errorf("create title pattern = %q, want %q", title.Pattern, titlePattern)
	}

	operation = server.api.OpenAPI().Paths["/api/todos/{id}"].Put
	registry = server.api.OpenAPI().Components.Schemas
	schema = operation.RequestBody.Content["application/json"].Schema
	for schema != nil && schema.Ref != "" {
		schema = registry.SchemaFromRef(schema.Ref)
	}
	if schema == nil {
		t.Fatal("update request schema is missing")
	}
	title = schema.Properties["title"]
	if title == nil || title.MinLength == nil || *title.MinLength != 1 || title.MaxLength == nil || *title.MaxLength != 200 {
		t.Fatalf("update title schema = %v, want minLength 1 and maxLength 200", title)
	}
	if title.Pattern != titlePattern {
		t.Errorf("update title pattern = %q, want %q", title.Pattern, titlePattern)
	}
}

func TestHumaNegotiatesProblemResponses(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"x","extra":true}`), map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/xml",
	})
	assertProblem(t, response, http.StatusNotAcceptable, dto.APIErrorCodeNotAcceptable)
}

func TestJSONTypeErrorPrecedesBeanValidationEquivalent(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/todos", strings.NewReader(`{"title":" ","completed":"no"}`), map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json",
	})
	defer func() { _ = response.Body.Close() }()
	var problem dto.ProblemDetails
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusUnprocessableEntity || len(problem.Violations) != 1 || problem.Violations[0].Field != "completed" {
		t.Fatalf("unexpected validation response: status %d, problem %+v", response.StatusCode, problem)
	}
}

func TestPostgresTextRejectsNullCharacter(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	for _, tc := range []struct{ method, path, body, contentType, field string }{
		{"POST", "/api/auth/login", `{"username":"a\u0000b","password":"password"}`, "application/json", "username"},
		{"POST", "/api/todos", `{"title":"a\u0000b"}`, "application/json", "title"},
		{"PATCH", "/api/todos/1", `{"title":"a\u0000b"}`, "application/json", "title"},
	} {
		response := fiberRequest(t, app, tc.method, tc.path, strings.NewReader(tc.body), map[string]string{
			"Authorization": "Bearer " + token, "Content-Type": tc.contentType,
		})
		var problem dto.ProblemDetails
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusUnprocessableEntity || len(problem.Violations) != 1 || problem.Violations[0].Field != tc.field {
			t.Fatalf("%s %s: status %d, problem %+v", tc.method, tc.path, response.StatusCode, problem)
		}
	}
}

func TestConstraintSpecificMessages(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	for _, tc := range []struct {
		name, method, path, body, contentType string
		want                                  map[string][]string
	}{
		{"missing username", "POST", "/api/auth/login", `{"password":"ok"}`, "application/json", map[string][]string{"username": {"This field is required."}}},
		{"null username", "POST", "/api/auth/login", `{"username":null,"password":"ok"}`, "application/json", map[string][]string{"username": {"This field is required."}}},
		{"missing password", "POST", "/api/auth/login", `{"username":"ok"}`, "application/json", map[string][]string{"password": {"This field is required."}}},
		{"null password", "POST", "/api/auth/login", `{"username":"ok","password":null}`, "application/json", map[string][]string{"password": {"This field is required."}}},
		{"empty password", "POST", "/api/auth/login", `{"username":"ok","password":""}`, "application/json", map[string][]string{"password": {"This field is required."}}},
		{"blank username", "POST", "/api/auth/login", `{"username":"  ","password":"ok"}`, "application/json", map[string][]string{"username": {"This field is required."}}},
		{"blank patch title", "PATCH", "/api/todos/1", `{"title":" "}`, "application/json", map[string][]string{"title": {"This field is required."}}},
		{"empty patch object", "PATCH", "/api/todos/1", `{}`, "application/json", map[string][]string{"request": {"This request must contain at least one non-null field."}}},
		{"unknown field ignored", "POST", "/api/auth/login", `{"username":"ok","other":true}`, "application/json", map[string][]string{"password": {"This field is required."}}},
		{"username length and nul", "POST", "/api/auth/login", `{"username":"` + strings.Repeat("x", 65) + `\u0000","password":"ok"}`, "application/json", map[string][]string{"username": {"This field must contain at most 64 characters.", "This field must not contain a null character."}}},
		{"password byte limit", "POST", "/api/auth/login", `{"username":"ok","password":"` + strings.Repeat("ö", 37) + `"}`, "application/json", map[string][]string{"password": {"This field must contain at most 72 UTF-8 bytes."}}},
		{"title length and nul", "PATCH", "/api/todos/1", `{"title":"` + strings.Repeat("x", 201) + `\u0000"}`, "application/json", map[string][]string{"title": {"This field must contain at most 200 characters.", "This field must not contain a null character."}}},
		{"wrong body type", "POST", "/api/todos", `{"title":"ok","completed":"no"}`, "application/json", map[string][]string{"completed": {"This field has an invalid value."}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := fiberRequest(t, app, tc.method, tc.path, strings.NewReader(tc.body), map[string]string{"Content-Type": tc.contentType, "Authorization": "Bearer " + token})
			defer func() { _ = response.Body.Close() }()
			var problem dto.ProblemDetails
			if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, problem = %+v", response.StatusCode, problem)
			}
			assertConstraintViolations(t, problem.Violations, tc.method, tc.want)
		})
	}
}

func assertConstraintViolations(t *testing.T, violations []dto.APIViolation, method string, wanted map[string][]string) {
	t.Helper()
	got := make(map[string]map[string]int)
	for _, violation := range violations {
		wantCode := expectedViolationCode(violation, method)
		if violation.Code != wantCode {
			t.Errorf("field %s code = %q, want %q", violation.Field, violation.Code, wantCode)
		}
		if got[violation.Field] == nil {
			got[violation.Field] = make(map[string]int)
		}
		got[violation.Field][violation.Message]++
	}
	for field, messages := range wanted {
		for _, message := range messages {
			if got[field][message] != 1 {
				t.Errorf("field %s message %q: got %v", field, message, got)
			}
			delete(got[field], message)
		}
		if len(got[field]) != 0 {
			t.Errorf("unexpected violations: %v", got)
		}
		delete(got, field)
	}
	if len(got) != 0 {
		t.Errorf("unexpected fields: %v", got)
	}
}

func expectedViolationCode(violation dto.APIViolation, method string) dto.ViolationCode {
	if violation.Message != "This field is required." || method == "PATCH" && violation.Field == "title" {
		return dto.ViolationCodeInvalidValue
	}
	if violation.Field == "password" {
		return dto.ViolationCodeEmpty
	}
	return dto.ViolationCodeRequired
}

func TestTypedMergePatchRejectsNullAndEmptyPatch(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	validToken, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{
		"Authorization": "Bearer " + validToken,
		"Content-Type":  "application/json",
	}
	for _, body := range []string{
		`{}`,
		`{"title":null}`,
		`{"completed":null}`,
		`{"title":"` + strings.Repeat("x", 201) + `"}`,
	} {
		response := fiberRequest(t, app, http.MethodPatch, "/api/todos/1", strings.NewReader(body), headers)
		assertProblem(t, response, http.StatusUnprocessableEntity, dto.APIErrorCodeValidationError)
	}
}

func fiberRequest(t *testing.T, app *fiber.App, method, path string, body io.Reader, headers map[string]string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, body)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("request %s %s failed: %v", method, path, err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

func assertProblem(t *testing.T, response *http.Response, status int, code dto.APIErrorCode) {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != status {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("response status = %d, want %d: %s", response.StatusCode, status, body)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/problem+json") {
		t.Fatalf("problem content type = %q", got)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read problem response: %v", err)
	}
	var problem dto.ProblemDetails
	if err := json.Unmarshal(body, &problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil {
		t.Fatalf("decode problem response members: %v", err)
	}
	if problem.Type != "about:blank" || problem.Status != status || problem.Code != code {
		t.Fatalf("problem details = %+v", problem)
	}
	if _, ok := members["instance"]; ok {
		t.Error("problem response must omit instance until a unique occurrence identifier exists")
	}
	if problem.Title != dto.ProblemForStatus(status).Title || problem.Detail == "" {
		t.Fatalf("problem title/detail = %+v", problem)
	}
	if problem.Timestamp.IsZero() || problem.Timestamp.Location() != time.UTC {
		t.Errorf("problem timestamp = %v, want a non-zero UTC instant", problem.Timestamp)
	}
	if code == dto.APIErrorCodeValidationError && problem.Detail != "One or more fields failed validation." {
		t.Errorf("validation problem detail = %q", problem.Detail)
	}
}

func readResponse(t *testing.T, response *http.Response) []byte {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestLoginResponsesAreNotCacheable(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	response := fiberRequest(t, app, http.MethodPost, "/api/auth/login", strings.NewReader(`{}`), map[string]string{"Content-Type": "application/json"})
	defer func() { _ = response.Body.Close() }()
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", response.Header.Get("Cache-Control"))
	}
}

func TestTurkishAcceptLanguage(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app.Get("/test-failure", func(c fiber.Ctx) error { return fiber.NewError(http.StatusInternalServerError) })
	cases := []struct {
		method, path, body, token string
		status                    int
		title, detail, violation  string
	}{
		{http.MethodGet, "/api/todos", "", "", 401, "Kimlik Doğrulaması Gerekli", "Kimlik doğrulaması gerekiyor.", ""},
		{http.MethodGet, "/api/admin/users", "", token, 403, "Erişim Yasak", "Bu kaynağa erişim izniniz yok.", ""},
		{http.MethodGet, "/missing", "", "", 404, "Bulunamadı", "İstenen kaynak bulunamadı.", ""},
		{http.MethodGet, "/test-failure", "", "", 500, "İç Sunucu Hatası", "İstek tamamlanamadı.", ""},
		{http.MethodPost, "/api/auth/login", `{"username":"","password":"secret"}`, "", 422, "İşlenemeyen İçerik", "Bir veya daha fazla alan doğrulamadan geçemedi.", "Bu alan boş bırakılamaz."},
	}
	for _, tc := range cases {
		headers := map[string]string{"Content-Type": "application/json", "Accept-Language": "tr-TR,tr;q=0.9,en;q=0.5"}
		if tc.token != "" {
			headers["Authorization"] = "Bearer " + tc.token
		}
		response := fiberRequest(t, app, tc.method, tc.path, strings.NewReader(tc.body), headers)
		var problem dto.ProblemDetails
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		if response.StatusCode != tc.status || problem.Title != tc.title || problem.Detail != tc.detail {
			t.Errorf("%s: status=%d title=%q detail=%q", tc.path, response.StatusCode, problem.Title, problem.Detail)
		}
		if tc.violation != "" && (len(problem.Violations) == 0 || problem.Violations[0].Message != tc.violation) {
			t.Errorf("%s: violations=%+v", tc.path, problem.Violations)
		}
	}
}

func TestLocalizedValidationKeepsMessageKeysInternal(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(testUserID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	for _, tc := range []struct{ path, language, expected string }{
		{"/api/todos?page=1000", "tr", "Bu alan 0 ile 999 arasında bir tam sayı olmalıdır."},
		{"/api/todos?page=1000", "en", "This field must be an integer between 0 and 999."},
		{"/api/todos?page=1000", "", "This field must be an integer between 0 and 999."},
		{"/api/todos?page=1000", "fr", "This field must be an integer between 0 and 999."},
		{"/api/todos?page=1000", "tr-TR,tr;q=0.9,en;q=0.5", "Bu alan 0 ile 999 arasında bir tam sayı olmalıdır."},
		{"/api/todos?page=1000", "fr, tr;q=0.8, en;q=0.5", "Bu alan 0 ile 999 arasında bir tam sayı olmalıdır."},
		{"/api/todos?page=1000", "en-US,en;q=0.9,tr;q=0.5", "This field must be an integer between 0 and 999."},
	} {
		response := fiberRequest(t, app, http.MethodGet, tc.path, nil, map[string]string{"Authorization": "Bearer " + token, "Accept-Language": tc.language})
		body := readResponse(t, response)
		if response.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("status %d, body %s", response.StatusCode, body)
		}
		var problem dto.ProblemDetails
		if err := json.Unmarshal(body, &problem); err != nil {
			t.Fatal(err)
		}
		if len(problem.Violations) != 1 || problem.Violations[0].Message != tc.expected {
			t.Fatalf("%s: %s", tc.language, body)
		}
		if strings.Contains(string(body), "messageKey") || strings.Contains(string(body), "validation.page") {
			t.Fatalf("message key leaked: %s", body)
		}
	}
}
