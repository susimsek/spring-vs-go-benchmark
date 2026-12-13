# ToDo API Benchmark Plan

## Status: RFC error contract aligned; next k6 run deferred

The prior local Mac comparison is complete and preserved in `docs/benchmark-results.md`. The Spring and Go API cleanup is complete, framework-native patterns and contract-required custom code are reflected in the application sources, and the existing historical result values were not changed.

Go tests and builds, Spring JVM and Native builds, the static `linux/arm64` healthcheck-probe build, and Compose configuration parsing completed. The latest RFC 9457 work keeps `about:blank` titles aligned with the HTTP status phrase; a custom validation title needs a stable, documented type URI. The published Homebrew LGTM service is running and reports every component ready. No k6 benchmark was run, in line with the user's request to defer it. The `.env`, historical `results/`, and LGTM user data remain in place.

## Verification and limits

- `go test ./...` passed after the RFC 9457/OpenAPI updates; the Go, Spring JVM, and Spring Native artifact builds also completed. The latest Native Image used GraalVM CE 25.0.2+10.1, Serial GC, and macOS/arm64. Spring Maven test completed successfully but found no Java test sources.
- Spring source no longer references the deprecated `PAYLOAD_TOO_LARGE` or `UNPROCESSABLE_ENTITY` constants; the current names are `CONTENT_TOO_LARGE` and `UNPROCESSABLE_CONTENT`. The build still prints a JDK 25 `sun.misc.Unsafe` deprecation warning from Lombok 1.18.48's annotation-processing internals.
- `podman-compose -f compose.yaml config` succeeded without starting containers. Docker CLI is absent and the Podman machine is stopped, so container build/startup and in-container probes remain unverified.
- `grafana-otel-lgtm status` reports Grafana, Prometheus, Tempo, Loki, Pyroscope, and the Collector ready.

## Deferred next step

Run the configured k6 benchmark only after the user explicitly asks for it. Reuse the existing runner and results policy; do not replace the prior evidence until a new run is authorized and completed.

## Execution constraints

- Keep all benchmark artifacts under this directory; the parent workspace is the game project and its active goal remains separate.
- Run one candidate at a time against the same reset PostgreSQL fixture and one persistent local PostgreSQL 19 server. Never compare candidates running concurrently on the same host; do not create or delete a temporary PG cluster.
- Keep results and generated profiles out of source control unless they are small, intentional benchmark evidence; keep local secrets out of tracked files.
- Report only measurements actually produced. A short smoke run is not a substitute for the configured steady-state comparison.
- The next performance run is deferred until the user explicitly requests it.
