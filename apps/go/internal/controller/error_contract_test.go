package controller

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

func TestUnexpectedFiberErrorIsLoggedWithoutExposingDetails(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	server := &Server{}
	app := fiber.New(fiber.Config{ErrorHandler: server.fiberErrorHandler})
	app.Get("/failure", func(fiber.Ctx) error { return errors.New("internal diagnostic") })
	response := fiberRequest(t, app, http.MethodGet, "/failure", nil, nil)
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusInternalServerError || strings.Contains(string(body), "internal diagnostic") {
		t.Fatalf("response = %d %s", response.StatusCode, body)
	}
	if !strings.Contains(logs.String(), "internal diagnostic") {
		t.Fatalf("missing diagnostic in log: %q", logs.String())
	}
}

func TestValidationTypeAndUnknownPropertyPrecedence(t *testing.T) {
	unknown := &huma.ErrorDetail{Location: "body.extra", Message: validation.MsgUnexpectedProperty, Value: true}
	wrongType := &huma.ErrorDetail{Location: "body.completed", Message: validation.MsgExpectedBoolean, Value: "no"}
	required := &huma.ErrorDetail{Location: "body.title", Message: "expected string to match pattern \\S", Value: ""}
	for _, tc := range []struct {
		name           string
		errs           []error
		field, message string
	}{
		{"type after unknown", []error{unknown, required, wrongType}, "completed", "This field has an invalid value."},
		{"type before unknown", []error{wrongType, unknown}, "completed", "This field has an invalid value."},
		{"unknown before required", []error{unknown, required}, "extra", "This field is not allowed."},
		{"unknown after required", []error{required, unknown}, "extra", "This field is not allowed."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := validationViolations(tc.errs)
			if len(got) != 1 || got[0].Field != tc.field || got[0].Message != tc.message {
				t.Fatalf("violations = %+v", got)
			}
		})
	}
}

func TestMissingBodyFieldsRetainViolationCodes(t *testing.T) {
	for _, tc := range []struct {
		field string
		code  string
	}{
		{"username", "REQUIRED"},
		{"password", "EMPTY"},
		{"title", "REQUIRED"},
		{"completed", "REQUIRED"},
	} {
		err := &huma.ErrorDetail{Location: "body", Message: fmt.Sprintf(validation.MsgExpectedRequiredProperty, tc.field)}
		got := validationViolations([]error{err})
		if len(got) != 1 || got[0].Field != tc.field || string(got[0].Code) != tc.code {
			t.Errorf("%s: violations = %+v", tc.field, got)
		}
	}
}

func TestFiberErrorContract(t *testing.T) {
	f, err := os.Open("../../../../tests/error-statuses.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	server := &Server{}
	app := fiber.New(fiber.Config{ErrorHandler: server.fiberErrorHandler})
	for _, row := range rows {
		status, err := strconv.Atoi(row[0])
		if err != nil {
			t.Fatal(err)
		}
		tc := struct {
			status              int
			code, title, detail string
		}{status, row[1], row[2], row[3]}
		app.Get(fmt.Sprintf("/%d", tc.status), func(c fiber.Ctx) error { return fiber.NewError(tc.status) })
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			response := fiberRequest(t, app, http.MethodGet, fmt.Sprintf("/%d", tc.status), nil, nil)
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != tc.status || response.Header.Get("Content-Type") != "application/problem+json" {
				t.Fatalf("status/content-type = %d/%q", response.StatusCode, response.Header.Get("Content-Type"))
			}
			var got struct {
				Type      string    `json:"type"`
				Status    int       `json:"status"`
				Code      string    `json:"code"`
				Title     string    `json:"title"`
				Detail    string    `json:"detail"`
				Timestamp time.Time `json:"timestamp"`
			}
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if got.Type != "about:blank" || got.Status != tc.status || got.Code != tc.code || got.Title != tc.title || got.Detail != tc.detail || got.Timestamp.IsZero() || got.Timestamp.Location() != time.UTC {
				t.Fatalf("problem = %+v", got)
			}
			humaProblem := problemForRequestError(tc.status)
			if humaProblem.Status != tc.status || string(humaProblem.Code) != tc.code || humaProblem.Title != tc.title || humaProblem.Detail != tc.detail {
				t.Fatalf("Huma problem = %+v", humaProblem)
			}
		})
	}
}

func TestBearerChallengeForUnauthenticatedRequests(t *testing.T) {
	tokens, err := security.NewManager("0123456789abcdef0123456789abcdef", testIssuer, 1800, 604800)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(service.New(nil, tokens), tokens).Handler()
	for _, authorization := range []string{"", "Bearer invalid"} {
		response := fiberRequest(t, app, http.MethodGet, "/api/todos", nil, map[string]string{"Authorization": authorization})
		if response.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(response.Header.Get("WWW-Authenticate"), "Bearer") {
			t.Errorf("authorization %q: status %d, challenge %q", authorization, response.StatusCode, response.Header.Get("WWW-Authenticate"))
		}
		_ = response.Body.Close()
	}
	claims := jwt.RegisteredClaims{
		Issuer: testIssuer, Subject: "invalid", IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	badSubject, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	response := fiberRequest(t, app, http.MethodGet, "/api/todos", nil, map[string]string{"Authorization": "Bearer " + badSubject})
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(response.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Errorf("invalid subject: status %d, challenge %q", response.StatusCode, response.Header.Get("WWW-Authenticate"))
	}
}
