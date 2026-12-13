# ToDo API Runtime Benchmark Goal

## Objective

Build and run a reproducible local comparison of the same authenticated ToDo REST API in three production-style variants:

1. Spring Boot 4.2.0 on a JVM.
2. The same Spring Boot 4.2.0 code compiled as a GraalVM Native Image.
3. Go 1.27.5.

All variants use one shared PostgreSQL 19.0 server, schema, indexes, seeded dataset, BCrypt password hashes (work factor 10), JWT format, API contract, and k6 workload. The measured data path uses Spring Data JPA/Hibernate in both Spring variants and GORM in Go. Runtime-specific performance settings may differ, but each candidate gets the same host and database conditions and its settings are frozen before the comparison runs. The current measurement phase runs the binaries and PostgreSQL directly on the Mac; Compose remains a later packaging/CI path and is not required for this local run.

The API is a real ToDo application: login, list and fetch tasks, create, partially update with `PATCH`, and delete. Requests perform authentication, ownership checks, SQL reads/writes, and response serialization; no in-memory or hard-coded API responses are part of the measured path.

## Acceptance criteria

- Code follows clean architecture, clean code, and SOLID principles proportionately: HTTP adapters translate protocol concerns, services own use-case orchestration, and repositories own persistence. Keep existing layer boundaries; add an abstraction only for a distinct responsibility or a contract requirement.
- Request and response contracts use named typed models in Spring and Go. Use narrowly scoped custom JSON handling only where required to preserve strict field types or PATCH's omitted-versus-null semantics; do not use generic request maps.
- Prefer framework-native Spring Boot, Fiber, and Huma facilities when they preserve the shared contract. Keep custom error handling limited to the shared RFC 9457 fields and security/filter behavior; keep avoidable response normalization, route parsing, and other per-request work off successful request paths.
- Names are concise and idiomatic; do not add redundant `Schema` suffixes or speculative utility layers.
- Each implementation generates its OpenAPI documentation from code: Springdoc for Spring Boot and Fiber/Huma for Go. The endpoint and success-response behavior is kept equivalent; no checked-in static OpenAPI YAML is required.
- PostgreSQL DDL, indexes, and deterministic seed data are shared by every run. Test passwords are stored only as BCrypt hashes.
- User and ToDo IDs use shared, explicitly named PostgreSQL sequences with database defaults; sequence ownership, seed IDs, and reset behavior are validated. Hibernate's allocation size matches the sequence increment.
- The Spring JVM and Spring Native variants are built from identical Java sources. The Go variant implements the same API behavior and SQL semantics.
- The request path uses an ORM in each language: Hibernate/JPA for Spring and GORM for Go. ORM products, versions, connection pools, statement caching, transaction policy, and relevant tuning are recorded; the measured CRUD path does not bypass the ORM with handwritten JDBC/SQL calls.
- Spring's Lombok annotations run during compilation only and do not add runtime work to the measured service.
- Operational health and metrics use framework-supported components: Spring Boot Actuator/Micrometer and Fiber healthcheck plus the Fiber v3 Prometheus middleware. Spring readiness includes the built-in PostgreSQL datasource health indicator; Go's readiness probe checks its existing PostgreSQL pool. Prometheus scrapes Spring at `/actuator/prometheus` and Go at `/metrics` for LGTM. These operational endpoints are not part of the business OpenAPI contract or measured journey.
- The local macOS observability stack is installed from the published `susimsek/otel-lgtm` Homebrew tap using `brew tap susimsek/otel-lgtm` and `brew install susimsek/otel-lgtm/grafana-otel-lgtm`. The benchmark checkout contains no local formula or service wrapper. Homebrew Services and the published formula's helper command manage its lifecycle. Mimir is not part of this stack.
- The local runner starts one selected candidate at a time against the same already-running PostgreSQL 19 service and resets/reseeds the same benchmark database between candidates. It neither creates a temporary PostgreSQL cluster nor requires Docker/Podman for the Mac measurement phase. Compose remains available for the later container/CI phase.
- k6 runs the same open-arrival login-to-CRUD journey for each candidate at 20, 40, and 60 journeys per second, with configurable ramp, hold, and repetition settings. The measured journey consists only of successful operations: login, create, list, get, `PATCH`, get-after-patch, and delete. It verifies persisted state after `PATCH`; it does not send an extra request expecting a 404.
- Results include per-request and journey latency percentiles, achieved throughput, failures, application CPU/RSS, and PostgreSQL load. Startup time is recorded separately from warmed steady-state throughput.
- Latest stable versions and all performance-affecting build/runtime settings are recorded with official source links. PGO/tuned builds are labeled separately from baseline builds.
- The current implementation phase ends with clean builds and code-level contract checks; it does not run k6 or replace the preserved historical results. Run the benchmark only when the user requests it.

## Measurement rule

The load levels are complete login-to-delete journeys per second, not raw HTTP requests per second. Each journey makes seven sequential API requests. Before scoring, use these working acceptance limits unless they are deliberately changed before the run: journey-group p95 <= 250 ms, p99 <= 500 ms, and failed journey/request ratio <= 0.1%; all three repetitions at a level must meet the limits for that level to count as sustained. k6 checks the expected success status and response data for each operation; deliberate negative/error-contract requests are outside the measured benchmark workload.

The primary comparison is the highest tested journey rate each candidate sustains under the same host conditions; with the default sweep, 60 journeys/s is only the top tested point, not a claim of absolute maximum capacity. At each rate, report all three repetitions, their median and spread, k6's completed successful journey throughput, the offered start rate, per-request and group p95/p99, and errors. This measures each ecosystem's production-style ORM stack as part of the service. Also show application CPU/RSS and PostgreSQL saturation signals so a database bottleneck is not attributed to a runtime. Do not call a winner if PostgreSQL or the k6 generator is saturated before the candidate service.

## Status

- Fiber exports Spring-compatible `application.started.time` and `application.ready.time` OTLP metrics. All three Grafana dashboards show these startup metrics; the current 10-start Grafana averages are 3,279.4 ms (Spring JVM), 282.8 ms (Spring Native), and 22.7 ms (Go Fiber). Raw samples are in `results/startup-20261212T200106Z/grafana-startup-metrics.json`; no k6 run was performed.
- A prior local Mac benchmark completed for all three candidates. Its results remain preserved as historical evidence.
- The code-only refactor is complete: Spring and Go use singular layer packages, typed request/response models, Spring Data Specifications/MapStruct, and Fiber/Huma/GORM-native behavior where it preserves the shared contract. Architecture notes record the remaining contract-specific code and why it stays.
- RFC 9457 error responses now use English UPPER_SNAKE_CASE catalog codes, 422 for validation, 400 for malformed JSON, a UTC `timestamp` extension, and no non-unique `instance`. `about:blank` errors use the HTTP status phrase for `title`; a validation-specific title requires a stable documented problem-type URI. Spring uses framework-native ProblemDetail handling, has no status-to-code lookup map, and uses current Spring 7 names `CONTENT_TOO_LARGE` and `UNPROCESSABLE_CONTENT`.
- Verification after the error-contract changes: `go test ./...`, Go artifact build, Spring Maven compile/test, Spring JVM artifact build, and Spring Native Image build completed successfully. The Spring Maven build has no test sources. No k6 run was started; historical result directories and values remain unchanged.
- The Java source scan found no deprecated Spring status constants. Compilation still emits the JDK 25 terminally-deprecated `sun.misc.Unsafe::objectFieldOffset` warning from Lombok's `lombok.permit.Permit`; Lombok 1.18.48 is the current release, so this is a dependency warning rather than a project call site.
- The published `susimsek/otel-lgtm` Homebrew formula is installed and its helper reports Grafana, Prometheus, Tempo, Loki, Pyroscope, and the OpenTelemetry Collector ready. The local `.env` and `results/` data were preserved.
- Docker CLI and a running Podman machine are unavailable here, so Compose containers were not built or started. Compose configuration was parsed, and its LGTM healthcheck inheritance was checked against the pinned upstream image.
