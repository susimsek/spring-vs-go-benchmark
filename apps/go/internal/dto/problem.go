package dto

import (
	"net/http"
	"strconv"
	"time"

	"github.com/susimsek/todo-api/internal/message"
)

// APIErrorCode is a stable application error identifier paired with an HTTP status.
type APIErrorCode string

const (
	validationRequired = "validation.required"
	errorMessagePrefix = "error."
)

const (
	APIErrorCodeBadRequest           APIErrorCode = "BAD_REQUEST"
	APIErrorCodePaymentRequired      APIErrorCode = "PAYMENT_REQUIRED"
	APIErrorCodeTooManyRequests      APIErrorCode = "TOO_MANY_REQUESTS"
	APIErrorCodeValidationError      APIErrorCode = "VALIDATION_ERROR"
	APIErrorCodeUnauthorized         APIErrorCode = "UNAUTHORIZED"
	APIErrorCodeForbidden            APIErrorCode = "FORBIDDEN"
	APIErrorCodeNotFound             APIErrorCode = "NOT_FOUND"
	APIErrorCodeMethodNotAllowed     APIErrorCode = "METHOD_NOT_ALLOWED"
	APIErrorCodeNotAcceptable        APIErrorCode = "NOT_ACCEPTABLE"
	APIErrorCodeRequestTimeout       APIErrorCode = "REQUEST_TIMEOUT"
	APIErrorCodeContentTooLarge      APIErrorCode = "CONTENT_TOO_LARGE"
	APIErrorCodeUnsupportedMediaType APIErrorCode = "UNSUPPORTED_MEDIA_TYPE"
	APIErrorCodeInternalError        APIErrorCode = "INTERNAL_ERROR"
	APIErrorCodeServiceUnavailable   APIErrorCode = "SERVICE_UNAVAILABLE"
)

type errorDefinition struct {
	status int
}

// errorCatalog keeps each public code, HTTP status and message together.
var errorCatalog = map[APIErrorCode]errorDefinition{
	APIErrorCodeBadRequest:           {http.StatusBadRequest},
	APIErrorCodePaymentRequired:      {http.StatusPaymentRequired},
	APIErrorCodeTooManyRequests:      {http.StatusTooManyRequests},
	APIErrorCodeValidationError:      {http.StatusUnprocessableEntity},
	APIErrorCodeUnauthorized:         {http.StatusUnauthorized},
	APIErrorCodeForbidden:            {http.StatusForbidden},
	APIErrorCodeNotFound:             {http.StatusNotFound},
	APIErrorCodeMethodNotAllowed:     {http.StatusMethodNotAllowed},
	APIErrorCodeNotAcceptable:        {http.StatusNotAcceptable},
	APIErrorCodeRequestTimeout:       {http.StatusRequestTimeout},
	APIErrorCodeContentTooLarge:      {http.StatusRequestEntityTooLarge},
	APIErrorCodeUnsupportedMediaType: {http.StatusUnsupportedMediaType},
	APIErrorCodeInternalError:        {http.StatusInternalServerError},
	APIErrorCodeServiceUnavailable:   {http.StatusServiceUnavailable},
}

var errorCodeByStatus = func() map[int]APIErrorCode {
	codes := make(map[int]APIErrorCode, len(errorCatalog))
	for code, definition := range errorCatalog {
		codes[definition.status] = code
	}
	return codes
}()

var validationMessageByField = map[string]string{
	"username": validationRequired, "password": validationRequired, "title": validationRequired,
	"page": "validation.page", "size": "validation.size", "id": "validation.id",
	"completed": "validation.completed", "request": "validation.request.patch", "refreshToken": "validation.refreshToken",
}

func (code APIErrorCode) definition() errorDefinition {
	if definition, ok := errorCatalog[code]; ok {
		return definition
	}
	return errorCatalog[APIErrorCodeInternalError]
}

// HTTPStatus returns the status associated with the error code.
func (code APIErrorCode) HTTPStatus() int { return code.definition().status }

// ErrorCodeForStatus returns the code associated with a known HTTP status.
func ErrorCodeForStatus(status int) APIErrorCode {
	if code, ok := errorCodeByStatus[status]; ok {
		return code
	}
	if definition, ok := standardHTTPProblems[status]; ok {
		return definition.code
	}
	return APIErrorCode("HTTP_" + strconv.Itoa(status))
}

// ProblemForStatus preserves framework-provided statuses even outside the catalog.
func ProblemForStatus(status int) *ProblemDetails {
	code := ErrorCodeForStatus(status)
	if _, ok := errorCatalog[code]; ok {
		return &ProblemDetails{Type: "about:blank", Title: message.Text(errorMessagePrefix + string(code) + ".title"), Status: status,
			Detail: message.Text(errorMessagePrefix + string(code) + ".detail"), Code: code, Timestamp: time.Now().UTC()}
	}
	title := "HTTP Error"
	if definition, ok := standardHTTPProblems[status]; ok {
		title = definition.title
	}
	return &ProblemDetails{Type: "about:blank", Title: title, Status: status,
		Detail: message.Text("error.http.detail"), Code: code, Timestamp: time.Now().UTC()}
}

// Detail returns the default human-readable detail for the error code.
func (code APIErrorCode) Detail() string {
	return message.Text(errorMessagePrefix + string(code) + ".detail")
}

// ValidationMessage returns the shared English message for an invalid input field.
func ValidationMessageKey(field string) string {
	if key, ok := validationMessageByField[field]; ok {
		return key
	}
	return "validation.invalid"
}

func ValidationMessage(field string) string { return message.Text(ValidationMessageKey(field)) }

// ViolationCode identifies the category of a field-level validation error.
type ViolationCode string

const (
	ViolationCodeRequired     ViolationCode = "REQUIRED"
	ViolationCodeEmpty        ViolationCode = "EMPTY"
	ViolationCodeInvalidValue ViolationCode = "INVALID_VALUE"
)

// APIViolation describes one invalid request field or parameter.
type APIViolation struct {
	Field      string        `json:"field" example:"title" doc:"JSON field name or query/path parameter name that failed validation."`
	Code       ViolationCode `json:"code" enum:"REQUIRED,EMPTY,INVALID_VALUE" example:"REQUIRED" doc:"Stable field-level validation code."`
	Message    string        `json:"message" example:"This field is required." doc:"Localized validation message; English by default."`
	MessageKey string        `json:"-"`
}

// ProblemDetails is the RFC 9457 response model used by the API.
type ProblemDetails struct {
	Type       string         `json:"type" format:"uri-reference" example:"about:blank" doc:"Problem type URI. about:blank indicates that the problem has no semantics beyond its HTTP status."`
	Title      string         `json:"title" example:"Unprocessable Content" doc:"Localized HTTP status phrase; English by default."`
	Status     int            `json:"status" format:"int32" minimum:"100" maximum:"599" example:"422" doc:"HTTP status code; it matches the response status."`
	Detail     string         `json:"detail" example:"One or more fields failed validation." doc:"Localized human-readable explanation; English by default."`
	Code       APIErrorCode   `json:"code" pattern:"^[A-Z][A-Z0-9_]*$" example:"VALIDATION_ERROR" doc:"Stable UPPER_SNAKE_CASE application code; unknown HTTP statuses use HTTP_<status>."`
	Timestamp  time.Time      `json:"timestamp" format:"date-time" example:"2026-12-10T18:30:00Z" doc:"UTC time when the problem response was generated; an API extension."`
	Violations []APIViolation `json:"violations,omitempty" nullable:"false" minItems:"1" doc:"Optional field-level validation violations. Present for HTTP 422 responses."`
}

func (p *ProblemDetails) Error() string             { return p.Detail }
func (p *ProblemDetails) GetStatus() int            { return p.Status }
func (p *ProblemDetails) ContentType(string) string { return "application/problem+json" }
