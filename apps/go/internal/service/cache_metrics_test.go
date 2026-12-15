package service

import (
	"testing"
	"time"

	"github.com/susimsek/todo-api/internal/dto"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestCachePublishesMetrics(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	t.Cleanup(func() {
		otel.SetMeterProvider(previous)
		_ = provider.Shutdown(t.Context())
	})
	cache, err := NewCache(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.Close)
	cache.cache.Set("todo", dto.TodoResponse{ID: 42}, 1)
	cache.cache.Wait()
	cache.cache.Get("todo")
	cache.cache.Get("missing")

	var metrics metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &metrics); err != nil {
		t.Fatal(err)
	}
	results := todoCacheResults(metrics)
	if results["hit"] != 1 || results["miss"] != 1 {
		t.Fatalf("cache.gets = %v, want one hit and one miss", results)
	}
}

func todoCacheResults(metrics metricdata.ResourceMetrics) map[string]int64 {
	results := make(map[string]int64)
	for _, scope := range metrics.ScopeMetrics {
		for _, measurement := range scope.Metrics {
			if measurement.Name == "cache.gets" {
				for _, point := range measurement.Data.(metricdata.Sum[int64]).DataPoints {
					name, _ := point.Attributes.Value("cache.name")
					result, _ := point.Attributes.Value("result")
					if name.AsString() == "todos" {
						results[result.AsString()] = point.Value
					}
				}
			}
		}
	}
	return results
}
