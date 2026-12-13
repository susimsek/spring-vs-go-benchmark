package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
)

var (
	ErrInvalidInput = errors.New("invalid application input")
	ErrUnauthorized = errors.New("authentication required")
	ErrNotFound     = errors.New("resource not found")
)

type InputValidationError struct {
	Field       string
	MessageKeys []string
	Required    bool
}

func (e *InputValidationError) Error() string {
	return ErrInvalidInput.Error()
}

func (e *InputValidationError) Unwrap() error {
	return ErrInvalidInput
}

func invalidInput(field string, keys ...string) error {
	return &InputValidationError{Field: field, MessageKeys: keys}
}

type Application struct {
	repository Repository
	tokens     TokenIssuer
	cache      *Cache
}

type Repository interface {
	Ping(context.Context) error
	UserByUsername(context.Context, string) (entity.User, error)
	CreateRefreshToken(context.Context, entity.RefreshToken) error
	RotateRefreshToken(context.Context, string, string, time.Duration) (entity.User, error)
	RevokeRefreshToken(context.Context, string) error
	ListUsers(context.Context, int64, int64) ([]entity.User, int64, error)
	ListTodos(context.Context, uuid.UUID, int64, int64, *bool) ([]entity.Todo, int64, error)
	CreateTodo(context.Context, uuid.UUID, string, bool) (entity.Todo, error)
	TodoByID(context.Context, uuid.UUID, int64) (entity.Todo, error)
	PatchTodo(context.Context, uuid.UUID, int64, *string, *bool) (entity.Todo, error)
	DeleteTodo(context.Context, uuid.UUID, int64) error
}

type TokenIssuer interface {
	Issue(uuid.UUID, time.Time, ...string) (string, error)
	TTLSeconds() int64
	RefreshTTLSeconds() int64
}

func New(data Repository, tokens TokenIssuer) *Application {
	return &Application{repository: data, tokens: tokens}
}

func NewWithCache(data Repository, tokens TokenIssuer, cache *Cache) *Application {
	return &Application{repository: data, tokens: tokens, cache: cache}
}

func (s *Application) Ping(ctx context.Context) error {
	if s.repository == nil {
		return errors.New("database store is unavailable")
	}
	return s.repository.Ping(ctx)
}

func pageMetadata(page, size, total int64) dto.PageMetadata {
	pages := total / size
	if total%size != 0 {
		pages++
	}
	return dto.PageMetadata{Size: size, Number: page, TotalElements: total, TotalPages: pages}
}
