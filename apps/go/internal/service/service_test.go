package service

import (
	"github.com/susimsek/todo-api/internal/entity"
	"testing"
	"time"
)

func TestTodoResponseUsesUTC(t *testing.T) {
	local := time.Date(2026, 1, 1, 12, 0, 0, 0, time.FixedZone("local", 3*60*60))
	todo := entity.Todo{}
	todo.CreatedAt, todo.UpdatedAt = local, local
	response := todoResponse(todo)
	if response.CreatedAt.Location() != time.UTC || response.UpdatedAt.Location() != time.UTC || !response.CreatedAt.Equal(local) {
		t.Fatalf("timestamps = %v %v", response.CreatedAt, response.UpdatedAt)
	}
}
