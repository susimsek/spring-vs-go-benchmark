package controller

import (
	"fmt"
	"strings"
	"unicode"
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
	ID   int64                 `path:"id" minimum:"1" doc:"Todo ID."`
	Body dto.UpdateTodoRequest `contentType:"application/json" nameHint:"UpdateTodoRequest"`
}

func (in *UpdateTodoInput) Resolve(huma.Context) []error {
	return requiredTitleErrors(&in.Body.Title)
}

func requiredTitleErrors(title *string) []error {
	if *title != "" && isBlankTitle(*title) && hasNonRegexWhitespace(*title) {
		return []error{&huma.ErrorDetail{
			Location: titleLocation, Message: fmt.Sprintf(validation.MsgExpectedMatchPattern, `\S`), Value: *title,
		}}
	}
	return titleErrors(*title)
}

func isBlankTitle(title string) bool {
	for _, character := range title {
		if !unicode.IsSpace(character) {
			return false
		}
	}
	return true
}

func hasNonRegexWhitespace(title string) bool {
	for _, character := range title {
		if unicode.IsSpace(character) && character != ' ' && character != '\t' &&
			character != '\n' && character != '\f' && character != '\r' {
			return true
		}
	}
	return false
}

type PatchTodoInput struct {
	ID   int64                `path:"id" minimum:"1" doc:"Todo ID."`
	Body dto.PatchTodoRequest `contentType:"application/json" nameHint:"PatchTodoRequest"`
}

func (in *PatchTodoInput) Resolve(huma.Context) []error {
	if in.Body.Title == nil {
		return nil
	}
	title := *in.Body.Title
	errs := titleErrors(title)
	if title != "" && isBlankTitle(title) {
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
	Page      int32  `query:"page" default:"0" minimum:"0" maximum:"999" doc:"Page number."`
	Size      int32  `query:"size" default:"20" minimum:"1" maximum:"100" doc:"Page size."`
	Completed string `query:"completed" enum:"true,false" doc:"Optional true/false filter; empty includes all."`
}

type TodoIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"Todo ID."`
}

type LoginOutput struct{ Body dto.LoginResponse }
type TodoOutput struct{ Body dto.TodoResponse }
type CreatedTodoOutput struct {
	Location string `header:"Location" doc:"Created todo URI."`
	Body     dto.TodoResponse
}
type ListUsersInput struct {
	Page int32 `query:"page" default:"0" minimum:"0" maximum:"999" doc:"Page number."`
	Size int32 `query:"size" default:"20" minimum:"1" maximum:"100" doc:"Page size."`
}
type TodoPageOutput struct{ Body dto.TodoPageResponse }
type NoContentOutput struct{}
