package controller

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/susimsek/todo-api/internal/dto"
)

var commonProblemResponses = map[string]struct{ name, description string }{
	"400": {"BadRequest", "Malformed request."},
	"401": {"Unauthorized", "Unauthorized."},
	"403": {"Forbidden", "Forbidden."},
	"404": {"TodoNotFound", "Todo not found."},
}

var validationExampleFields = map[string]string{
	"login":      "username",
	"listUsers":  "page",
	"listTodos":  "page",
	"createTodo": "title",
	"getTodo":    "id",
	"patchTodo":  "title",
	"updateTodo": "title",
	"deleteTodo": "id",
}

func customizeOperation(openapi *huma.OpenAPI, op *huma.Operation) {
	if openapi.Components.Parameters == nil {
		openapi.Components.Parameters = map[string]*huma.Param{}
	}
	openapi.Components.Parameters["AcceptLanguage"] = &huma.Param{
		Name: "Accept-Language", In: "header", Description: "Error message language; defaults to English.",
		Schema: &huma.Schema{Type: "string"}, Example: "en",
	}
	op.Parameters = append(op.Parameters, &huma.Param{Ref: "#/components/parameters/AcceptLanguage"})
	openapi.Components.Responses["Problem"] = &huma.Response{
		Description: "API error.",
		Content: map[string]*huma.MediaType{
			"application/problem+json": {Schema: &huma.Schema{Ref: "#/components/schemas/ProblemDetails"}},
		},
	}
	if _, exists := op.Responses["default"]; !exists {
		// Huma documents 500 automatically; the shared default response covers it.
		delete(op.Responses, "500")
		op.Responses["default"] = &huma.Response{Ref: "#/components/responses/Problem"}
	}
	for code, response := range op.Responses {
		if code == "422" {
			addValidationExample(response, op.OperationID)
		}
		if common, ok := commonProblemResponses[code]; ok {
			if code == "401" && op.OperationID == "login" {
				common.name = "InvalidCredentials"
				common.description = "Invalid credentials."
			} else if code == "401" && op.OperationID == "refreshToken" {
				common.name = "InvalidRefreshToken"
				common.description = "Invalid refresh token."
			}
			response.Description = common.description
			openapi.Components.Responses[common.name] = response
			op.Responses[code] = &huma.Response{Ref: "#/components/responses/" + common.name}
		}
	}
}

func addValidationExample(response *huma.Response, operationID string) {
	if field := validationExampleFields[operationID]; field != "" {
		response.Content["application/problem+json"].Examples = map[string]*huma.Example{
			"validationError": validationExample(field, operationID),
		}
	}
}

func validationExample(field, operationID string) *huma.Example {
	code := exampleViolationCode(field)
	if operationID == "patchTodo" {
		code = dto.ViolationCodeInvalidValue
	}
	return &huma.Example{
		Summary: "Validation error.",
		Value: map[string]any{
			"type":      "about:blank",
			"title":     "Unprocessable Content",
			"status":    http.StatusUnprocessableEntity,
			"detail":    dto.APIErrorCodeValidationError.Detail(),
			"code":      dto.APIErrorCodeValidationError,
			"timestamp": "2026-12-10T18:30:00Z",
			"violations": []map[string]string{{
				"field":   field,
				"code":    string(code),
				"message": dto.ValidationMessage(field),
			}},
		},
	}
}

func exampleViolationCode(field string) dto.ViolationCode {
	if field == "password" {
		return dto.ViolationCodeEmpty
	}
	if field == "username" || field == "title" {
		return dto.ViolationCodeRequired
	}
	return dto.ViolationCodeInvalidValue
}

func operation(id, method, path, tag, summary, description string, errors ...int) huma.Operation {
	errors = append(errors, http.StatusUnprocessableEntity)
	op := huma.Operation{OperationID: id, Method: method, Path: path, Tags: []string{tag}, Summary: summary, Description: description, Errors: errors}
	if method != http.MethodDelete {
		op.Middlewares = huma.Middlewares{requireJSON}
	}
	return op
}

func requireJSON(ctx huma.Context, next func(huma.Context)) {
	c := humafiber.Unwrap(ctx)
	if c.Accepts("application/json") == "" {
		_ = writeFiberProblem(c, dto.APIErrorCodeNotAcceptable)
		return
	}
	next(ctx)
}

func withSecurity(op huma.Operation) huma.Operation {
	op.Security = []map[string][]string{{"bearerAuth": {}}}
	return op
}

func withDefaultStatus(op huma.Operation, status int) huma.Operation {
	op.DefaultStatus = status
	return op
}
