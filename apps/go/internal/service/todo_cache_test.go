package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
)

type cacheTestRepository struct {
	Repository
	mu          sync.Mutex
	todo        entity.Todo
	reads       int
	readStarted chan struct{}
	releaseRead chan struct{}
}

func (r *cacheTestRepository) TodoByID(_ context.Context, userID uuid.UUID, id int64) (entity.Todo, error) {
	r.mu.Lock()
	r.reads++
	todo := r.todo
	started, release := r.readStarted, r.releaseRead
	r.mu.Unlock()
	if started != nil {
		close(started)
		<-release
	}
	if todo.ID != id || todo.UserID != userID {
		return entity.Todo{}, entity.ErrNotFound
	}
	return todo, nil
}

func (r *cacheTestRepository) PatchTodo(_ context.Context, userID uuid.UUID, id int64, title *string, _ *bool) (entity.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.todo.ID != id || r.todo.UserID != userID {
		return entity.Todo{}, entity.ErrNotFound
	}
	if title != nil {
		r.todo.Title = *title
	}
	return r.todo, nil
}

func (r *cacheTestRepository) DeleteTodo(_ context.Context, userID uuid.UUID, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.todo.ID != id || r.todo.UserID != userID {
		return entity.ErrNotFound
	}
	r.todo = entity.Todo{}
	return nil
}

func TestTodoCacheOwnerAndInvalidation(t *testing.T) {
	owner := uuid.New()
	repo := &cacheTestRepository{todo: entity.Todo{ID: 42, UserID: owner, Title: "before"}}
	cache, err := NewCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	app := NewWithCache(repo, nil, cache)
	ctx := context.Background()
	if _, err := app.GetTodo(ctx, owner, 42); err != nil {
		t.Fatal(err)
	}
	cache.cache.Wait()
	if _, err := app.GetTodo(ctx, owner, 42); err != nil {
		t.Fatal(err)
	}
	if repo.reads != 1 {
		t.Fatalf("expected a cache hit, got %d database reads", repo.reads)
	}
	if _, err := app.GetTodo(ctx, uuid.New(), 42); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unexpected owner result: %v", err)
	}
	title := "after"
	if _, err := app.PatchTodo(ctx, owner, 42, dto.PatchTodoRequest{Title: &title}); err != nil {
		t.Fatal(err)
	}
	got, err := app.GetTodo(ctx, owner, 42)
	if err != nil || got.Title != title {
		t.Fatalf("stale result after update: %+v, %v", got, err)
	}
	if err := app.DeleteTodo(ctx, owner, 42); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GetTodo(ctx, owner, 42); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unexpected result after delete: %v", err)
	}
}

func TestTodoCacheReadUpdateRace(t *testing.T) {
	owner := uuid.New()
	repo := &cacheTestRepository{todo: entity.Todo{ID: 42, UserID: owner, Title: "before"}, readStarted: make(chan struct{}), releaseRead: make(chan struct{})}
	cache, err := NewCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	app := NewWithCache(repo, nil, cache)
	readDone := make(chan error, 1)
	go func() { _, err := app.GetTodo(context.Background(), owner, 42); readDone <- err }()
	<-repo.readStarted
	writeDone := make(chan error, 1)
	go func() {
		title := "after"
		_, err := app.PatchTodo(context.Background(), owner, 42, dto.PatchTodoRequest{Title: &title})
		writeDone <- err
	}()
	close(repo.releaseRead)
	if err := <-readDone; err != nil {
		t.Fatal(err)
	}
	if err := <-writeDone; err != nil {
		t.Fatal(err)
	}
	repo.mu.Lock()
	repo.readStarted = nil
	repo.mu.Unlock()
	got, err := app.GetTodo(context.Background(), owner, 42)
	if err != nil || got.Title != "after" {
		t.Fatalf("stale result after concurrent update: %+v, %v", got, err)
	}
}

func TestTodoCachePendingSetInvalidation(t *testing.T) {
	cache, err := NewCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	owner := uuid.New()
	key := todoCacheKey(owner, 1)
	for range 100 {
		cache.cache.SetWithTTL(key, dto.TodoResponse{ID: 1}, 1, time.Hour)
		cache.invalidate(owner, 1)
		if _, ok := cache.cache.Get(key); ok {
			t.Fatal("pending set survived invalidation")
		}
	}
}

func TestTodoCacheConfiguredTTL(t *testing.T) {
	owner := uuid.New()
	repo := &cacheTestRepository{todo: entity.Todo{ID: 42, UserID: owner, Title: "test"}}
	cache, err := NewCache(45 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	app := NewWithCache(repo, nil, cache)
	if _, err := app.GetTodo(context.Background(), owner, 42); err != nil {
		t.Fatal(err)
	}
	cache.cache.Wait()
	ttl, ok := cache.cache.GetTTL(todoCacheKey(owner, 42))
	if !ok || ttl <= 40*time.Second || ttl > 45*time.Second {
		t.Fatalf("unexpected cache TTL: %v, exists: %v", ttl, ok)
	}
}
