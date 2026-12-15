package controller

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/service"
)

func TestMapApplicationErrorKeepsValidationDetails(t *testing.T) {
	for _, test := range []struct {
		name      string
		err       error
		code      dto.APIErrorCode
		field     string
		fieldCode dto.ViolationCode
	}{
		{"required", &service.InputValidationError{Field: "title", Required: true}, dto.APIErrorCodeValidationError, "title", dto.ViolationCodeRequired},
		{"invalid", &service.InputValidationError{Field: "page", MessageKeys: []string{"validation.page"}}, dto.APIErrorCodeValidationError, "page", dto.ViolationCodeInvalidValue},
		{"generic", service.ErrInvalidInput, dto.APIErrorCodeValidationError, "request", dto.ViolationCodeInvalidValue},
		{"unauthorized", service.ErrUnauthorized, dto.APIErrorCodeUnauthorized, "", ""},
		{"not found", service.ErrNotFound, dto.APIErrorCodeNotFound, "", ""},
		{"unexpected", errors.New("storage failed"), dto.APIErrorCodeInternalError, "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var result *apiError
			if !errors.As(mapApplicationError(t.Context(), test.err), &result) || result.code != test.code {
				t.Fatalf("unexpected mapped error: %+v", result)
			}
			if test.field != "" && (len(result.violations) != 1 || result.violations[0].Field != test.field || result.violations[0].Code != test.fieldCode) {
				t.Fatalf("unexpected violations: %+v", result.violations)
			}
		})
	}
}

func TestAPIErrorMessageUsesCodeDetail(t *testing.T) {
	err := newAPIError(dto.APIErrorCodeUnauthorized)
	if err.Error() != dto.APIErrorCodeUnauthorized.Detail() {
		t.Fatalf("error = %q, want %q", err.Error(), dto.APIErrorCodeUnauthorized.Detail())
	}
}

func TestProblemForRequestErrorUsesSpecificCodeAndRejectsNullBody(t *testing.T) {
	nullBody := &huma.ErrorDetail{Location: "body", Message: validation.MsgExpectedObject, Value: nil}
	problem := problemForRequestError(http.StatusUnprocessableEntity, nullBody)
	if problem.Status != http.StatusBadRequest || problem.Code != dto.APIErrorCodeBadRequest {
		t.Fatalf("null body problem = %+v, want bad request", problem)
	}
	problem = problemForRequestError(http.StatusBadRequest, newAPIError(dto.APIErrorCodeUnauthorized))
	if problem.Status != http.StatusUnauthorized || problem.Code != dto.APIErrorCodeUnauthorized {
		t.Fatalf("mapped problem = %+v, want unauthorized", problem)
	}
}

func TestErrorStatusRecognizesHumaAndUnexpectedErrors(t *testing.T) {
	if status := errorStatus(huma.Error400BadRequest("bad request")); status != http.StatusBadRequest {
		t.Fatalf("Huma error status = %d, want 400", status)
	}
	if status := errorStatus(errors.New("unexpected")); status != http.StatusInternalServerError {
		t.Fatalf("unexpected error status = %d, want 500", status)
	}
}
