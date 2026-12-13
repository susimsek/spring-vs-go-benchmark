# Spring vs Go Benchmark

This project compares one PostgreSQL-backed ToDo API in three production-style variants:

| Candidate | Runtime | Data access |
| --- | --- | --- |
| `spring-jvm` | Spring Boot 4.2.0 on Java 25 | Spring Data JPA / Hibernate 7.4.15.Final (Boot-managed) |
| `spring-native` | The same Spring source compiled to a GraalVM Native Image | Spring Data JPA / Hibernate 7.4.15.Final (Boot-managed) |
| `go` | Go 1.27.5 with Fiber v3.7.0 | GORM 1.31.2 |

The benchmark measures the full service path: BCrypt login, JWT-protected CRUD, ORM access, PostgreSQL, and JSON serialization. It compares the selected framework stacks under one workload; it is not a language-only microbenchmark.

Both applications use layered packages and share the PostgreSQL schema.

## Container images

The CI builds and smoke-tests the JVM, Native Image, Go, and k6 containers for both Linux/amd64 and Linux/arm64 in parallel. Pull requests build without publishing; pushes to `main` and manual runs on `main` publish multi-architecture Docker Hub tags:

- `docker.io/<username>/spring-vs-go-benchmark:spring-jvm`
- `docker.io/<username>/spring-vs-go-benchmark:spring-native`
- `docker.io/<username>/spring-vs-go-benchmark:go`
- `docker.io/<username>/spring-vs-go-benchmark:k6`

The Native amd64 container uses a fully static musl executable in `scratch`; the arm64 executable uses GraalVM's mostly-static glibc mode and a Debian 13 distroless base because GraalVM Community does not support musl static linking on arm64. Both include the CA bundle and health probe. The Go container is a statically linked scratch image with CA certificates for TLS connections. The k6 container copies the official statically linked k6 2.4.0 binary into scratch and includes CA certificates plus a writable default summary directory. CI smoke tests execute the static k6 binary and verify it can write a summary. For a custom `RUN_ID` in the k6 container, mount or create the matching writable `results/<RUN_ID>` directory. Native container artifacts are built on native architecture runners with the `native` plus `native-static` (amd64) or `native-mostly-static` (arm64) Maven profiles and staged under `dist/linux/`; host benchmark builds remain unchanged.

Each image also receives a candidate-specific commit tag, such as `spring-jvm-<commit-sha>`. Configure the repository Actions variable `DOCKERHUB_USERNAME` and secret `DOCKERHUB_TOKEN` with a Docker Hub access token that can push images. The workflow follows the Docker Hub variable/secret pattern used by [Kitezh](https://github.com/susimsek/kitezh).

## Local run

The current measurement phase runs natively on the Mac. It needs SDKMAN GraalVM Community 25.6.5.1 (`sdk env` reads the project `.sdkmanrc`), Go 1.27.5, k6 2.4.0, and the existing Homebrew PostgreSQL 19 installation. The runner starts that PostgreSQL service if it is stopped, uses the same existing benchmark database, and resets/reseeds it before each candidate. It does not create or delete a cluster and does not require Docker or Podman.

Create a local environment file if needed and run the sweep:

```sh
source "$HOME/.sdkman/bin/sdkman-init.sh"
sdk env
[[ -f .env ]] || cp .env.example .env
./scripts/run-benchmarks.sh
```

The default sweep builds and runs the three candidates one at a time. It offers 20, 40, and 60 complete journeys per second; at each rate it runs a separate 30-second warm-up followed by three 60-second measured holds. A successful journey makes 12 HTTP requests: login, refresh, create, list, read twice, `PATCH`, read, `PUT`, read, delete and logout. That offers approximately 240, 480 and 720 requests/second, excluding the optional admin request and failed or interrupted journeys. BCrypt uses the shared cost-10 seed hashes in all candidates.

By default, the runner detects the host logical CPU count once and sets the same runtime CPU visibility for each candidate (`ActiveProcessorCount` on Spring and `GOMAXPROCS` on Go). You can freeze a different value with `APP_PROCESSORS`. Local execution does not impose an OS CPU quota, so record CPU usage and do not interpret processor visibility as an exclusive core limit.

See [scripts/README.md](scripts/README.md) for the host prerequisites, runner behavior, settings, and result files. Keep host conditions and benchmark settings fixed across candidates. The runner records the observed environment and outcomes; it does not claim an unmeasured candidate as a winner.

## Workload and interpretation

The k6 `constant-arrival-rate` profile measures offered journey starts rather than closed-loop virtual-user throughput. Every step checks its expected successful status and response data; the final step is DELETE returning `204`. Health checks are setup operations outside the measured journey; OTLP telemetry export runs asynchronously. Spring uses `/actuator/health/readiness` and Go uses `/readyz` only before a run.

Spring uses virtual threads for request handling; Go uses goroutines. Single-todo reads and login user lookups use in-memory caches: Spring uses Caffeine and Go uses Ristretto, with a default one-hour write TTL and a maximum of 10,000 entries per cache per process. Both use `CACHE_TTL_SECONDS` to configure the TTL. Todo entries are owner-scoped; successful updates and deletes invalidate the affected entry. BCrypt verification still runs on each login; tokens are not cached. Caches are local to each process: changes made by another process or directly in PostgreSQL, including password and authority changes, can remain invisible until the entry expires. Ristretto's asynchronous admission and the runtimes' concurrency behavior differ, so neither cache is assumed faster without measurement.

The standard journey repeats a read before an update, providing an opportunity for a cache hit; actual admission and hits must be checked in application metrics. A separate, more read-heavy scenario is described in [the k6 notes](load/k6/README.md). Install the local [LGTM dashboards](infra/observability/README.md) to inspect application telemetry and k6 output. [Diagnostic profiling](infra/observability/profiling.md) is opt-in and should be reported separately from baseline measurements.

Working acceptance limits are journey p95 <= 250 ms, p99 <= 500 ms, and failed journey/request ratio <= 0.1%; all three repetitions at a rate must meet them for that rate to count as sustained. Report offered rate, completed journey throughput, per-request and journey percentiles, errors, application CPU/RSS, and PostgreSQL load. Do not call a winner if PostgreSQL or k6 saturates before the service.

## Shared API and operations

- PostgreSQL 19 uses the same DDL, indexes, todo sequence, and fixture for all candidates. It has 1,000 cost-10 BCrypt user hashes and 50,000 ToDos; user UUIDs are regenerated on each seed reset.
- Spring JVM and Native use identical Java sources. Go uses Fiber/Huma and GORM against the same schema and database.
- Spring uses Actuator/Micrometer and the Spring Boot OpenTelemetry starter; Go uses Fiber health checks and its OpenTelemetry middleware. Both export metrics, traces, and logs over OTLP/HTTP to the Collector, which forwards them to Prometheus, Tempo, and Loki. Spring exposes `/actuator/health/liveness` and `/actuator/health/readiness`; Go exposes `/livez` and `/readyz`. These routes are outside the business OpenAPI document and k6 journey.
- Springdoc and Huma generate OpenAPI from their respective source declarations. No static OpenAPI YAML is maintained.
- Fiber and Huma use their default request-body limits. Spring has no project-specific general JSON body limit; its built-in multipart defaults are separate. The current API does not expose file-upload endpoints.
- Spring and Go use their default transaction and database operation timeouts; Go propagates the incoming context. Spring allows 10 seconds per shutdown phase, and Go allows 10 seconds for HTTP graceful shutdown.
- Todo and admin listings use zero-based `page` from 0 through 999 and `size` from 1 through 100 (default 20), with the same Spring Data `PagedModel` response shape in both implementations. Pages beyond 999 return a 422 validation error even when additional records exist.
- Local observability uses the published [`susimsek/otel-lgtm` Homebrew tap](https://github.com/susimsek/homebrew-otel-lgtm). Install the formula with `brew tap susimsek/otel-lgtm` and `brew install susimsek/otel-lgtm/grafana-otel-lgtm`; manage it with Homebrew Services. Compose pulls the published multi-architecture images directly. After creating `.env`, run `docker compose pull` and start one candidate with `docker compose --profile spring-jvm up -d` (or use `spring-native` or `go`); run k6 with `docker compose --profile load run --rm k6`. Compose selects the host architecture from the image manifest.

## Results and implementation notes

The latest measured comparison and its raw evidence are linked in the [benchmark report](docs/benchmark-results.md). See the [k6 workload notes](load/k6/README.md) for scenario details.

### Error message localization

API error titles, details, and validation messages are available in English and Turkish; English is the default. Spring uses
`apps/spring/src/main/resources/i18n/messages.properties`; add a corresponding
`messages_<language>.properties` file for another language. The Go application
uses embedded catalogs under `apps/go/internal/message/i18n/<language>.json`;
add a catalog there, register the language in the Go message package, and rebuild the application. Both select available translations
from the request's `Accept-Language` header and fall back to English for missing
translations. Keep equivalent message keys and meanings in both catalogs. Error
codes and response structure remain language-independent. OpenAPI examples describe
the English default.
