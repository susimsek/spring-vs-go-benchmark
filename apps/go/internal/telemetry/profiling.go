package telemetry

import (
	"fmt"
	"os"

	pyroscope "github.com/grafana/pyroscope-go"
)

// StartProfiling enables diagnostic CPU profiling only when a server is configured.
func StartProfiling() (func() error, error) {
	address := os.Getenv("PYROSCOPE_SERVER_ADDRESS")
	if address == "" {
		return func() error { return nil }, nil
	}
	name := os.Getenv("PYROSCOPE_APPLICATION_NAME")
	if name == "" {
		name = "todo-api-go"
	}
	profiler, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: name,
		ServerAddress:   address,
		Logger:          pyroscope.StandardLogger,
		ProfileTypes:    []pyroscope.ProfileType{pyroscope.ProfileCPU},
	})
	if err != nil {
		return nil, fmt.Errorf("initialize profiling: %w", err)
	}
	return profiler.Stop, nil
}
