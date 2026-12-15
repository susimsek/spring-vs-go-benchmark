package controller

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	jwtware "github.com/gofiber/contrib/v3/jwt"
	fiberotel "github.com/gofiber/contrib/v3/otel"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
)

type Server struct {
	application *service.Application
	tokens      *security.Manager
	api         huma.API
}

type userIDContextKey struct{}

const (
	todoIDPath       = "/api/todos/{id}"
	authAllowMethods = "POST,OPTIONS"
)

func init() {
	// Match Spring/Jackson's case-sensitive request property names.
	huma.ValidateStrictCasing = true
	// Huma's error factories produce the shared RFC 9457 model without adding
	// response-normalizing middleware to successful requests.
	huma.NewError = func(status int, _ string, errs ...error) huma.StatusError {
		return problemForRequestError(status, errs...)
	}
}

func NewServer(application *service.Application, tokens *security.Manager) *Server {
	return &Server{application: application, tokens: tokens}
}

func (s *Server) Handler() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:       "Todo API",
		CaseSensitive: true,
		ErrorHandler:  s.fiberErrorHandler,
	})
	app.Use(fiberotel.New())

	// Authenticate all API paths except the public login endpoint, including
	// unknown paths, just as the Spring Security filter chain does.
	jwtHandler := s.jwtMiddleware()
	app.Use("/api", func(c fiber.Ctx) error {
		if c.Path() == "/api/auth/login" || c.Path() == "/api/auth/refresh" || c.Path() == "/api/auth/logout" {
			c.Set(fiber.HeaderCacheControl, "no-store")
			return c.Next()
		}
		return jwtHandler(c)
	})
	app.Use("/api/admin", func(c fiber.Ctx) error {
		claims, _ := jwtware.FromContext(c).Claims.(*security.Claims)
		if claims != nil && slices.Contains(claims.Authorities, security.RoleAdmin) {
			return c.Next()
		}
		c.Set(fiber.HeaderWWWAuthenticate, `Bearer error="insufficient_scope", error_description="The request requires higher privileges than provided by the access token.", error_uri="https://tools.ietf.org/html/rfc6750#section-3.1"`)
		return writeFiberProblem(c, dto.APIErrorCodeForbidden)
	})

	config := huma.DefaultConfig("Todo API", "1.0.0")
	config.Info.Description = "An API for authenticating users and managing their todo items."
	// Huma's default create hook adds a `$schema` field to response bodies.
	// Keep the wire representation aligned with the shared schema, which uses
	// additionalProperties: false and contains no `$schema` member.
	config.CreateHooks = nil
	config.Transformers = append(config.Transformers, func(ctx huma.Context, _ string, value any) (any, error) {
		if problem, ok := value.(*dto.ProblemDetails); ok {
			localizeProblem(problem, humafiber.Unwrap(ctx))
		}
		return value, nil
	})
	config.Servers = []*huma.Server{{URL: "http://localhost:8080", Description: "Local development server."}}
	config.Tags = []*huma.Tag{
		{Name: "Authentication", Description: "Authenticate a user and issue an access token."},
		{Name: "Todos", Description: "Create and manage todos owned by the authenticated user."},
		{Name: "Administration", Description: "Administrative operations."},
	}
	config.Components.Responses = map[string]*huma.Response{}
	config.OnAddOperation = append(config.OnAddOperation, customizeOperation)
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "HS256 bearer JWT. Send it in the Authorization header as Bearer <token>. Tokens expire after the configured lifetime.",
		},
	}
	s.api = humafiber.New(app, config)

	huma.Register(s.api, operation(
		"login",
		http.MethodPost,
		"/api/auth/login",
		"Authentication",
		"Log in",
		"Authenticates a user and returns an access token and a refresh token.",
		http.StatusBadRequest,
		http.StatusUnauthorized,
	), s.login)

	huma.Register(s.api, operation(
		"refreshToken", http.MethodPost, "/api/auth/refresh", "Authentication", "Refresh tokens",
		"Issues a new access token and refresh token. The previous refresh token is invalidated.",
		http.StatusBadRequest, http.StatusUnauthorized,
	), s.refresh)

	huma.Register(s.api, withDefaultStatus(operation(
		"logout", http.MethodPost, "/api/auth/logout", "Authentication", "Log out",
		"Revokes the refresh token. Issued access tokens remain valid until expiry. Unknown or already revoked tokens are accepted.",
		http.StatusBadRequest,
	), http.StatusNoContent), s.logout)

	adminOperation := withSecurity(huma.Operation{
		OperationID: "listUsers", Method: http.MethodGet, Path: "/api/admin/users",
		Middlewares: huma.Middlewares{requireJSON},
		Tags:        []string{"Administration"}, Summary: "List users",
		Description: "Returns a zero-based page of users ordered by ID. Requires ROLE_ADMIN.",
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	})
	huma.Register(s.api, adminOperation, s.listUsers)

	listOperation := withSecurity(operation(
		"listTodos",
		http.MethodGet,
		"/api/todos",
		"Todos",
		"List todos",
		"Returns the authenticated user's todos, ordered by creation time and ID in descending order. Use completed to filter by completion state.",
		http.StatusUnauthorized,
	))
	huma.Register(s.api, listOperation, s.listTodos)

	createOperation := withDefaultStatus(withSecurity(operation(
		"createTodo",
		http.MethodPost,
		"/api/todos",
		"Todos",
		"Create a todo",
		"Creates a todo for the authenticated user. The title is trimmed; completed defaults to false when omitted or null.",
		http.StatusBadRequest,
		http.StatusUnauthorized,
	)), http.StatusCreated)
	huma.Register(s.api, createOperation, s.createTodo)

	getOperation := withSecurity(operation(
		"getTodo",
		http.MethodGet,
		todoIDPath,
		"Todos",
		"Get a todo",
		"Returns a todo owned by the authenticated user.",
		http.StatusUnauthorized,
		http.StatusNotFound,
	))
	huma.Register(s.api, getOperation, func(ctx context.Context, input *TodoIDInput) (*TodoOutput, error) {
		return s.getTodo(ctx, input.ID)
	})

	updateOperation := withSecurity(operation(
		"updateTodo", http.MethodPut, todoIDPath, "Todos", "Replace a todo",
		"Replaces the title and completion state of a todo owned by the authenticated user. Both fields are required.",
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound,
	))
	huma.Register(s.api, updateOperation, s.updateTodo)

	patchOperation := withSecurity(operation(
		"patchTodo",
		http.MethodPatch,
		todoIDPath,
		"Todos",
		"Update a todo",
		"Updates supplied fields of a todo owned by the authenticated user. Omitted or null fields remain unchanged; an empty update is rejected.",
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusNotFound,
	))
	patchOperation.Middlewares = append(patchOperation.Middlewares, s.requireJSONContentType)
	huma.Register(s.api, patchOperation, s.patchTodo)

	deleteOperation := withSecurity(operation(
		"deleteTodo",
		http.MethodDelete,
		todoIDPath,
		"Todos",
		"Delete a todo",
		"Deletes a todo owned by the authenticated user.",
		http.StatusUnauthorized,
		http.StatusNotFound,
	))
	huma.Register(s.api, deleteOperation, func(ctx context.Context, input *TodoIDInput) (*NoContentOutput, error) {
		if err := s.deleteTodo(ctx, input.ID); err != nil {
			return nil, err
		}
		return nil, nil
	})

	app.Get(healthcheck.LivenessEndpoint, healthcheck.New(healthcheck.Config{
		ResponseFormat: healthcheck.FormatJSON,
	}))
	app.Get(healthcheck.ReadinessEndpoint, healthcheck.New(healthcheck.Config{
		ResponseFormat: healthcheck.FormatJSON,
		Probe: func(c fiber.Ctx) bool {
			ctx, cancel := context.WithTimeout(c.Context(), time.Second)
			defer cancel()
			return s.application.Ping(ctx) == nil
		},
	}))

	// OPTIONS responses advertise the methods available on each API resource.
	app.Options("/api/todos", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, "GET,HEAD,POST,OPTIONS")
		return c.Send(nil)
	})
	app.Options("/api/todos/:id", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, "GET,HEAD,DELETE,PATCH,PUT,OPTIONS")
		return c.Send(nil)
	})
	app.Options("/api/auth/refresh", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, authAllowMethods)
		return c.Send(nil)
	})
	app.Options("/api/auth/logout", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, authAllowMethods)
		return c.SendStatus(http.StatusOK)
	})
	app.Options("/api/auth/login", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, authAllowMethods)
		return c.Send(nil)
	})
	app.Options("/api/admin/users", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderAllow, "GET,HEAD,OPTIONS")
		return c.Send(nil)
	})
	return app
}
