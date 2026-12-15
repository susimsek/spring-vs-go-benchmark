package controller

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/susimsek/todo-api/internal/dto"
)

const titleLocation = "body.title"

type LoginInput struct {
	Body dto.LoginRequest `contentType:"application/json" nameHint:"LoginRequest"`
}

func (in *LoginInput) Resolve(huma.Context) []error {
	var errs []error
	if strings.IndexByte(in.Body.Username, 0) >= 0 {
		errs = append(errs, &huma.ErrorDetail{Location: "body.username", Message: "validation.noNullCharacter", Value: in.Body.Username})
	}
	// Match Jakarta @Size, which counts UTF-16 code units, before the password byte limit.
	units := 0
	for _, r := range in.Body.Password {
		units++
		if r > 0xffff {
			units++
		}
	}
	if units > 64 && utf8.RuneCountInString(in.Body.Password) <= 64 {
		errs = append(errs, &huma.ErrorDetail{Location: "body.password", Message: "validation.maxLength64", Value: in.Body.Password})
	} else if units <= 64 && len(in.Body.Password) > 72 {
		errs = append(errs, &huma.ErrorDetail{Location: "body.password", Message: "validation.passwordBytes", Value: in.Body.Password})
	}
	return errs
}

type CreateTodoInput struct {
	Body dto.CreateTodoRequest `contentType:"application/json" nameHint:"CreateTodoRequest"`
}

func (in *CreateTodoInput) Resolve(huma.Context) []error {
	return requiredTitleErrors(&in.Body.Title)
}

type UpdateTodoInput struct {
	ID   int64                 `path:"id" minimum:"1" doc:"Positive todo ID."`
	Body dto.UpdateTodoRequest `contentType:"application/json" nameHint:"UpdateTodoRequest"`
}

func (in *UpdateTodoInput) Resolve(huma.Context) []error {
	return requiredTitleErrors(&in.Body.Title)
}

func requiredTitleErrors(title *string) []error {
	original := *title
	*title = strings.TrimSpace(original)
	// Huma validates the raw value against RE2's ASCII-only \S first. Only
	// add a blank error when that pattern would accept the now-empty title.
	if *title == "" && strings.Trim(original, " \t\n\f\r") != "" {
		return []error{&huma.ErrorDetail{
			Location: titleLocation, Message: fmt.Sprintf(validation.MsgExpectedMatchPattern, `\S`), Value: original,
		}}
	}
	return titleErrors(*title)
}

type PatchTodoInput struct {
	ID   int64                `path:"id" minimum:"1" doc:"Positive ID of a todo owned by the authenticated user."`
	Body dto.PatchTodoRequest `contentType:"application/json" nameHint:"PatchTodoRequest"`
}

func (in *PatchTodoInput) Resolve(huma.Context) []error {
	if in.Body.Title == nil {
		return nil
	}
	title := *in.Body.Title
	trimmed := strings.TrimSpace(title)
	in.Body.Title = &trimmed
	errs := titleErrors(trimmed)
	if title != "" && trimmed == "" {
		errs = append(errs, &huma.ErrorDetail{Location: titleLocation, Message: "validation.required", Value: title})
	}
	return errs
}

func titleErrors(title string) []error {
	var errs []error
	if utf8.RuneCountInString(title) > 200 {
		errs = append(errs, &huma.ErrorDetail{Location: titleLocation, Message: "validation.maxLength200", Value: title})
	}
	if strings.IndexByte(title, 0) >= 0 {
		errs = append(errs, &huma.ErrorDetail{Location: titleLocation, Message: "validation.noNullCharacter", Value: title})
	}
	return errs
}

type ListTodosInput struct {
	Page      int32  `query:"page" default:"0" minimum:"0" maximum:"999" doc:"Zero-based page index, at most 999."`
	Size      int32  `query:"size" default:"20" minimum:"1" maximum:"100" doc:"Maximum number of todos to return in one page."`
	Completed string `query:"completed" enum:"true,false" doc:"Optional completion filter. Use true or false; omit or leave empty to include both states."`
}

type TodoIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"Positive ID of a todo owned by the authenticated user."`
}

type LoginOutput struct{ Body dto.LoginResponse }
type TodoOutput struct{ Body dto.TodoResponse }
type CreatedTodoOutput struct {
	Location string `header:"Location" doc:"URI of the created todo."`
	Body     dto.TodoResponse
}
type ListUsersInput struct {
	Page int32 `query:"page" default:"0" minimum:"0" maximum:"999" doc:"Zero-based page index, at most 999."`
	Size int32 `query:"size" default:"20" minimum:"1" maximum:"100" doc:"Maximum users per page."`
}
type TodoPageOutput struct{ Body dto.TodoPageResponse }
type NoContentOutput struct{}
