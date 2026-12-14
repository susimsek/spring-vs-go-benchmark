# ToDo API Runtime Benchmark Goal

## Objective

Build and run a reproducible local comparison of the same authenticated ToDo REST API in three production-style variants:

1. Spring Boot 4.2.0 on a JVM.
2. The same Spring Boot 4.2.0 code compiled as a GraalVM Native Image.
3. Go 1.27.5.

All variants use one shared PostgreSQL 19.0 server, schema, indexes, seeded dataset, BCrypt password hashes (work factor 10), JWT format, API contract, and k6 workload. The measured data path uses Spring Data JPA/Hibernate in both Spring variants and GORM in Go. Runtime-specific performance settings may differ, but each candidate gets the same host and database conditions and its settings are frozen before the comparison runs. The current measurement phase runs the binaries and PostgreSQL directly on the Mac; Compose and Helm are available for container deployments; neither is required for the local run.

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
- Operational health and metrics use framework-supported components: Spring Boot Actuator/Micrometer and Fiber healthcheck and OpenTelemetry middleware. Spring readiness includes the built-in PostgreSQL datasource health indicator; Go's readiness probe checks its existing PostgreSQL pool. Both services export telemetry to LGTM over OTLP. These operational endpoints are not part of the business OpenAPI contract or measured journey.
- The local macOS observability stack is installed from the published `susimsek/otel-lgtm` Homebrew tap using `brew tap susimsek/otel-lgtm` and `brew install susimsek/otel-lgtm/grafana-otel-lgtm`. The benchmark checkout contains no local formula or service wrapper. Homebrew Services and the published formula's helper command manage its lifecycle. Mimir is not part of this stack.
- The local runner starts one selected candidate at a time against the same already-running PostgreSQL 19 service and resets/reseeds the same benchmark database between candidates. It neither creates a temporary PostgreSQL cluster nor requires Docker/Podman for the Mac measurement phase. Compose and Helm are available for container deployments.
- k6 runs the same open-arrival login-to-CRUD journey for each candidate at 20, 40, and 60 journeys per second, with configurable ramp, hold, and repetition settings. A successful journey makes 12 HTTP requests covering login, refresh, Todo CRUD, verification reads, and logout. Negative tests are outside the measured workload.
- Results include per-request and journey latency percentiles, achieved throughput, failures, application CPU/RSS, and PostgreSQL load. Startup time is recorded separately from warmed steady-state throughput.
- Latest stable versions and all performance-affecting build/runtime settings are recorded with official source links. PGO/tuned builds are labeled separately from baseline builds.
- The current implementation phase ends with clean builds and code-level contract checks; it does not run k6 or replace the preserved historical results. Run the benchmark only when the user requests it.

## Measurement rule

The load levels are complete login-to-delete journeys per second, not raw HTTP requests per second. Each successful journey makes 12 sequential HTTP requests. Before scoring, use these working acceptance limits unless they are deliberately changed before the run: journey-group p95 <= 250 ms, p99 <= 500 ms, and failed journey/request ratio <= 0.1%; all three repetitions at a level must meet the limits for that level to count as sustained. k6 checks the expected success status and response data for each operation; deliberate negative/error-contract requests are outside the measured benchmark workload.

The primary comparison is the highest tested journey rate each candidate sustains under the same host conditions; with the default sweep, 60 journeys/s is only the top tested point, not a claim of absolute maximum capacity. At each rate, report all three repetitions, their median and spread, k6's completed successful journey throughput, the offered start rate, per-request and group p95/p99, and errors. This measures each ecosystem's production-style ORM stack as part of the service. Also show application CPU/RSS and PostgreSQL saturation signals so a database bottleneck is not attributed to a runtime. Do not call a winner if PostgreSQL or the k6 generator is saturated before the candidate service.

## Status

- The historical three-candidate comparison is documented in [benchmark results](docs/benchmark-results.md); raw run data remains local under `results/`.
- The repository provides Compose and Helm deployment configurations and a CI workflow for multi-architecture images. See the [Helm chart guide](helm/spring-vs-go-benchmark/README.md) and [observability guide](infra/observability/README.md).
- Run a new benchmark only when explicitly requested. Preserve local `.env`, benchmark results, and observability data.
