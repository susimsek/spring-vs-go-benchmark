package controller

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/gofiber/fiber/v3"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/message"
	"github.com/susimsek/todo-api/internal/service"
)

type apiError struct {
	code       dto.APIErrorCode
	violations []dto.APIViolation
}

func (e *apiError) Error() string { return e.code.Detail() }

func newAPIError(code dto.APIErrorCode, violations ...dto.APIViolation) *apiError {
	return &apiError{code: code, violations: violations}
}

func mapApplicationError(ctx context.Context, err error) error {
	if inputError, ok := errors.AsType[*service.InputValidationError](err); ok {
		field := inputError.Field
		keys := inputError.MessageKeys
		if len(keys) == 0 {
			keys = []string{dto.ValidationMessageKey(field)}
		}
		code := dto.ViolationCodeInvalidValue
		if inputError.Required {
			code = dto.ViolationCodeRequired
		}
		violations := make([]dto.APIViolation, 0, len(keys))
		for _, key := range keys {
			violations = append(violations, dto.APIViolation{Field: field, Code: code, Message: message.Text(key), MessageKey: key})
		}
		return newAPIError(dto.APIErrorCodeValidationError, violations...)
	}

	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return newAPIError(dto.APIErrorCodeValidationError, dto.APIViolation{
			Field: "request", Code: dto.ViolationCodeInvalidValue, Message: dto.ValidationMessage("request"), MessageKey: dto.ValidationMessageKey("request"),
		})
	case errors.Is(err, service.ErrUnauthorized):
		return newAPIError(dto.APIErrorCodeUnauthorized)
	case errors.Is(err, service.ErrNotFound):
		return newAPIError(dto.APIErrorCodeNotFound)
	default:
		slog.ErrorContext(ctx, "application request failed", "error", err)
		return newAPIError(dto.APIErrorCodeInternalError)
	}
}

func (s *Server) fiberErrorHandler(c fiber.Ctx, err error) error {
	status := errorStatus(err)
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(c.Context(), "HTTP request failed", "error", err)
	}
	problem := dto.ProblemForStatus(status)
	localizeProblem(problem, c)
	return c.Status(problem.Status).JSON(problem, "application/problem+json")
}

func writeFiberProblem(c fiber.Ctx, code dto.APIErrorCode) error {
	problem := dto.ProblemForStatus(code.HTTPStatus())
	localizeProblem(problem, c)
	return c.Status(code.HTTPStatus()).JSON(problem, "application/problem+json")
}

func errorStatus(err error) int {
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) && fiberErr != nil {
		return fiberErr.Code
	}
	if statusError, ok := errors.AsType[huma.StatusError](err); ok {
		return statusError.GetStatus()
	}
	return http.StatusInternalServerError
}

func problemForRequestError(status int, errs ...error) *dto.ProblemDetails {
	// Spring MVC treats a JSON null request body as a missing required body.
	if status == http.StatusUnprocessableEntity && hasNullBodyError(errs) {
		return dto.ProblemForStatus(http.StatusBadRequest)
	}
	problem := dto.ProblemForStatus(status)
	code := problem.Code
	var violations []dto.APIViolation
	for _, err := range errs {
		if apiErr, ok := errors.AsType[*apiError](err); ok {
			code = apiErr.code
			violations = append(violations, apiErr.violations...)
		}
	}
	if code == dto.APIErrorCodeValidationError {
		violations = append(violations, validationViolations(errs)...)
	}
	if code != problem.Code {
		problem = dto.ProblemForStatus(code.HTTPStatus())
	}
	problem.Violations = violations
	return problem
}

func hasNullBodyError(errs []error) bool {
	for _, err := range errs {
		var detailer huma.ErrorDetailer
		if errors.As(err, &detailer) {
			detail := detailer.ErrorDetail()
			if detail != nil && detail.Location == "body" && detail.Value == nil && detail.Message == validation.MsgExpectedObject {
				return true
			}
		}
	}
	return false
}

func localizeProblem(problem *dto.ProblemDetails, ctx fiber.Ctx) {
	titleKey := "error." + string(problem.Code) + ".title"
	if title := message.Localize(ctx, titleKey); title != titleKey {
		problem.Title = title
	}
	detailKey := "error." + string(problem.Code) + ".detail"
	if detail := message.Localize(ctx, detailKey); detail != detailKey {
		problem.Detail = detail
	} else {
		problem.Detail = message.Localize(ctx, "error.http.detail")
	}
	for i := range problem.Violations {
		if key := problem.Violations[i].MessageKey; key != "" {
			problem.Violations[i].Message = message.Localize(ctx, key)
		}
	}
}
