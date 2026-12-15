package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/entity"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Cache stores owner-scoped todos and login users in process memory.
type Cache struct {
	cache        *ristretto.Cache[string, dto.TodoResponse]
	users        *ristretto.Cache[string, entity.User]
	registration metric.Registration
	locks        [256]sync.Mutex
	ttl          time.Duration
}

func NewCache(ttl time.Duration) (*Cache, error) {
	cache, err := ristretto.NewCache(&ristretto.Config[string, dto.TodoResponse]{
		NumCounters: 100_000, MaxCost: 10_000, BufferItems: 64, Metrics: true, IgnoreInternalCost: true,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize todo cache: %w", err)
	}
	users, err := ristretto.NewCache(&ristretto.Config[string, entity.User]{
		NumCounters: 100_000, MaxCost: 10_000, BufferItems: 64, Metrics: true, IgnoreInternalCost: true,
	})
	if err != nil {
		cache.Close()
		return nil, fmt.Errorf("initialize user cache: %w", err)
	}
	result := &Cache{cache: cache, users: users, ttl: ttl}
	if err := result.registerMetrics(); err != nil {
		users.Close()
		cache.Close()
		return nil, fmt.Errorf("register todo cache metrics: %w", err)
	}
	return result, nil
}

func (c *Cache) registerMetrics() error {
	meter := otel.Meter("github.com/susimsek/todo-api/cache")
	gets, err := meter.Int64ObservableCounter("cache.gets")
	if err != nil {
		return err
	}
	evictions, err := meter.Int64ObservableCounter("cache.evictions")
	if err != nil {
		return err
	}
	dropped, err := meter.Int64ObservableCounter("cache.sets.dropped")
	if err != nil {
		return err
	}
	registration, err := meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		for _, entry := range []struct {
			name    string
			metrics *ristretto.Metrics
		}{{"todos", c.cache.Metrics}, {"users", c.users.Metrics}} {
			name := attribute.String("cache.name", entry.name)
			observer.ObserveInt64(gets, int64(min(entry.metrics.Hits(), math.MaxInt64)), metric.WithAttributes(name, attribute.String("result", "hit")))
			observer.ObserveInt64(gets, int64(min(entry.metrics.Misses(), math.MaxInt64)), metric.WithAttributes(name, attribute.String("result", "miss")))
			observer.ObserveInt64(evictions, int64(min(entry.metrics.KeysEvicted(), math.MaxInt64)), metric.WithAttributes(name))
			observer.ObserveInt64(dropped, int64(min(entry.metrics.SetsDropped(), math.MaxInt64)), metric.WithAttributes(name))
		}
		return nil
	}, gets, evictions, dropped)
	if err != nil {
		return err
	}
	c.registration = registration
	return nil
}

func (c *Cache) Close() {
	_ = c.registration.Unregister()
	c.cache.Close()
	c.users.Close()
}

func todoCacheKey(owner uuid.UUID, id int64) string {
	return owner.String() + ":" + strconv.FormatInt(id, 10)
}

// lock serializes cached reads and committed writes for the same item.
func (c *Cache) lock(id int64) func() {
	lock := &c.locks[id&255]
	lock.Lock()
	return lock.Unlock
}

func (c *Cache) invalidate(owner uuid.UUID, id int64) {
	c.cache.Del(todoCacheKey(owner, id))
	// Ristretto writes are asynchronous. Drain prior writes before unlocking.
	c.cache.Wait()
}
