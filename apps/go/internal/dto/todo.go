package dto

import (
	"time"
)

type TodoResponse struct {
	ID        int64     `json:"id" minimum:"1" format:"int64" example:"42" doc:"Unique todo identifier."`
	Title     string    `json:"title" minLength:"1" maxLength:"200" example:"Buy groceries" doc:"Todo title after trimming."`
	Completed bool      `json:"completed" example:"false" doc:"Whether the todo is complete."`
	CreatedAt time.Time `json:"createdAt" format:"date-time" example:"2026-01-15T12:30:00Z" doc:"Time the todo was created in UTC."`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time" example:"2026-01-15T12:30:00Z" doc:"Time the todo was last updated in UTC."`
}

type TodoPageResponse struct {
	Content []TodoResponse `json:"content" nullable:"false" doc:"Todos on the requested page."`
	Page    PageMetadata   `json:"page" doc:"Metadata describing the requested page and total result set."`
}

type PageMetadata struct {
	Size          int64 `json:"size" minimum:"1" example:"20" doc:"Maximum number of items in this page."`
	Number        int64 `json:"number" minimum:"0" example:"0" doc:"Zero-based page number."`
	TotalElements int64 `json:"totalElements" minimum:"0" example:"42" doc:"Total number of matching todos."`
	TotalPages    int64 `json:"totalPages" minimum:"0" example:"3" doc:"Total number of pages for the requested page size."`
}

type CreateTodoRequest struct {
	Title     string `json:"title" pattern:"\\S" example:"Buy groceries" doc:"Required non-blank title. It is trimmed before validation and storage and must contain 1 to 200 Unicode code points; U+0000 is not allowed."`
	Completed bool   `json:"completed,omitempty" default:"false" nullable:"true" example:"false" doc:"Completion state. Omitted or null values default to false."`
}

type UpdateTodoRequest struct {
	Title     string `json:"title" pattern:"\\S" doc:"Required non-blank title, trimmed before storage."`
	Completed *bool  `json:"completed" required:"true" nullable:"false" doc:"Required completion state."`
}

type PatchTodoRequest struct {
	Title     *string `json:"title,omitempty" minLength:"1" nullable:"true" example:"Buy groceries" doc:"Replacement title. It is trimmed before validation and storage and must contain 1 to 200 Unicode code points; U+0000 is not allowed; null leaves it unchanged."`
	Completed *bool   `json:"completed,omitempty" nullable:"true" example:"true" doc:"Replacement completion state. False is a valid update; null leaves it unchanged."`
}
