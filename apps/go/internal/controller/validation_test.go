package controller

import (
	"errors"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/susimsek/todo-api/internal/dto"
)

type emptyErrorDetail struct{}

func (emptyErrorDetail) Error() string                  { return "missing detail" }
func (emptyErrorDetail) ErrorDetail() *huma.ErrorDetail { return nil }

func TestValidationIgnoresErrorsWithoutDetails(t *testing.T) {
	violations := validationViolations([]error{errors.New("unexpected"), emptyErrorDetail{}})
	if len(violations) != 0 {
		t.Fatalf("violations = %+v, want none", violations)
	}
}

func TestLoginValidationCountsUTF16UnitsAndUTF8Bytes(t *testing.T) {
	for _, test := range []struct {
		name, password, message string
	}{
		{"supplementary characters exceed UTF-16 limit", strings.Repeat("😀", 33), "validation.maxLength64"},
		{"multibyte characters exceed bcrypt limit", strings.Repeat("界", 25), "validation.passwordBytes"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := &LoginInput{Body: dto.LoginRequest{Username: "alice", Password: test.password}}
			errs := input.Resolve(nil)
			if len(errs) != 1 {
				t.Fatalf("validation errors = %v, want one", errs)
			}
			var detail *huma.ErrorDetail
			if !errors.As(errs[0], &detail) || detail.Message != test.message {
				t.Fatalf("validation error = %v, want %s", errs[0], test.message)
			}
		})
	}
}

func TestValidationUsesRequestForUnknownBodyField(t *testing.T) {
	violations := validationViolations([]error{&huma.ErrorDetail{Location: "body", Message: validation.MsgUnexpectedProperty}})
	if len(violations) != 1 || violations[0].Field != "request" || violations[0].Code != dto.ViolationCodeInvalidValue {
		t.Fatalf("unexpected violations: %+v", violations)
	}
}

func TestValidationUsesRequestForGenericBodyError(t *testing.T) {
	violations := validationViolations([]error{&huma.ErrorDetail{Location: "body", Message: "invalid body"}})
	if len(violations) != 1 || violations[0].Field != "request" || violations[0].MessageKey != "validation.invalid" {
		t.Fatalf("unexpected violations: %+v", violations)
	}
}
