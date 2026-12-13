package telemetry

import "testing"

func TestProfilingDisabledWithoutServer(t *testing.T) {
	t.Setenv("PYROSCOPE_SERVER_ADDRESS", "")
	stop, err := StartProfiling()
	if err != nil {
		t.Fatal(err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestProfilingRejectsInvalidServer(t *testing.T) {
	t.Setenv("PYROSCOPE_SERVER_ADDRESS", "://invalid")
	if _, err := StartProfiling(); err == nil {
		t.Fatal("expected invalid profiling server address to fail")
	}
}
