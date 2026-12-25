package dto

import (
	"time"
)

type TodoResponse struct {
	ID        int64     `json:"id" minimum:"1" format:"int64" example:"42" doc:"Todo ID."`
	Title     string    `json:"title" minLength:"1" maxLength:"200" example:"Buy groceries" doc:"Todo title."`
	Completed bool      `json:"completed" example:"false" doc:"Completion state."`
	CreatedAt time.Time `json:"createdAt" format:"date-time" example:"2026-01-15T12:30:00Z" doc:"Creation time."`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time" example:"2026-01-15T12:30:00Z" doc:"Update time."`
}

type TodoPageResponse struct {
	Content []TodoResponse `json:"content" nullable:"false" doc:"Todos."`
	Page    PageMetadata   `json:"page" doc:"Pagination metadata."`
}

type PageMetadata struct {
	Size          int64 `json:"size" minimum:"1" example:"20" doc:"Page size."`
	Number        int64 `json:"number" minimum:"0" example:"0" doc:"Page number."`
	TotalElements int64 `json:"totalElements" minimum:"0" example:"42" doc:"Total items."`
	TotalPages    int64 `json:"totalPages" minimum:"0" example:"3" doc:"Total pages."`
}

type CreateTodoRequest struct {
	Title     string `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00]*[^\\s\\x00][^\\x00]*$" example:"Buy groceries" doc:"Todo title."`
	Completed bool   `json:"completed,omitempty" default:"false" nullable:"true" example:"false" doc:"Completion state."`
}

type UpdateTodoRequest struct {
	Title     string `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00]*[^\\s\\x00][^\\x00]*$" doc:"Todo title."`
	Completed *bool  `json:"completed" required:"true" nullable:"false" doc:"Completion state."`
}

type PatchTodoRequest struct {
	Title     *string `json:"title,omitempty" minLength:"1" maxLength:"200" pattern:"^([^\\x00]*[^\\s\\x00][^\\x00]*)$" nullable:"true" example:"Buy groceries" doc:"Replacement title; null leaves unchanged."`
	Completed *bool   `json:"completed,omitempty" nullable:"true" example:"true" doc:"Completion state; null leaves it unchanged."`
}
