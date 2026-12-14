# Spring vs Go Benchmark

[![CI](https://github.com/susimsek/spring-vs-go-benchmark/actions/workflows/ci.yml/badge.svg)](https://github.com/susimsek/spring-vs-go-benchmark/actions/workflows/ci.yml)
[![Java](https://img.shields.io/badge/Java-25-ED8B00?logo=openjdk&logoColor=white)](https://openjdk.org/)
[![Spring Boot](https://img.shields.io/badge/Spring%20Boot-4.2.0-6DB33F?logo=springboot&logoColor=white)](https://spring.io/projects/spring-boot/)
[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-3.7.0-00ACD7?logo=go&logoColor=white)](https://gofiber.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-19-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![k6](https://img.shields.io/badge/k6-2.4.0-7D64FF?logo=k6&logoColor=white)](https://grafana.com/oss/k6/)

This project compares one PostgreSQL-backed ToDo API in three production-style variants:

| Candidate | Runtime | Data access |
| --- | --- | --- |
| `spring-jvm` | Spring Boot 4.2.0 on Java 25 | Spring Data JPA / Hibernate 7.4.15.Final (Boot-managed) |
| `spring-native` | The same Spring source compiled to a GraalVM Native Image | Spring Data JPA / Hibernate 7.4.15.Final (Boot-managed) |
| `go` | Go 1.27.5 with Fiber v3.7.0 | GORM 1.31.2 |

The benchmark measures the full service path: BCrypt login, JWT-protected CRUD, ORM access, PostgreSQL, and JSON serialization. It compares the selected framework stacks under one workload; it is not a language-only microbenchmark.

Both applications use layered packages and share the PostgreSQL schema.

<p align="center">
  <img src="https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/java.svg" alt="Java" width="48" />
  &nbsp;&nbsp;
  <img src="https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/go.svg" alt="Go" width="48" />
  &nbsp;&nbsp;
  <img src="https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/postgresql.svg" alt="PostgreSQL" width="48" />
  &nbsp;&nbsp;
  <img src="https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/grafana.svg" alt="Grafana" width="48" />
</p>

<p align="center"><sub>Icons from <a href="https://github.com/homarr-labs/dashboard-icons">Dashboard Icons</a>.</sub></p>

## Table of Contents

1. [Container Images](#container-images)
2. [Local Run](#local-run)
3. [Workload and Interpretation](#workload-and-interpretation)
4. [Shared API and Operations](#shared-api-and-operations)
5. [Test Environment](#test-environment)
   - [Application Technologies](#application-technologies)
6. [Results](#results)
7. [API Results](#api-results)
8. [Error Message Localization](#error-message-localization)

## Container images

The CI builds and smoke-tests the JVM, Native Image, Go, and k6 containers for both Linux/amd64 and Linux/arm64 in parallel. Pull requests build without publishing; pushes to `main` and manual runs on `main` publish multi-architecture Docker Hub tags:

- `docker.io/<username>/spring-vs-go-benchmark:spring-jvm`
- `docker.io/<username>/spring-vs-go-benchmark:spring-native`
- `docker.io/<username>/spring-vs-go-benchmark:go`
- `docker.io/<username>/spring-vs-go-benchmark:k6`

The Native amd64 image uses a static musl executable in `scratch`; arm64 uses a mostly static executable with a distroless glibc base. Go and k6 use `scratch`. Each image also has a commit-specific tag. Configure the Actions variable `DOCKERHUB_USERNAME` and secret `DOCKERHUB_TOKEN` to publish images.

The Linux/amd64 k6 image has a compressed download size of 16.5 MiB, checked December 14, 2026. For a custom k6 `RUN_ID`, mount or create the matching writable `results/<RUN_ID>` directory.

## Local run

The native macOS runner requires SDKMAN GraalVM Community 25.6.5.1, Go 1.27.5, k6 2.4.0, and Homebrew PostgreSQL 19. It starts PostgreSQL if needed and resets and reseeds the benchmark database before each candidate.

Create a local environment file if needed and run the sweep:

```sh
source "$HOME/.sdkman/bin/sdkman-init.sh"
sdk env
[[ -f .env ]] || cp .env.example .env
./scripts/run-benchmarks.sh
```

The default sweep runs each candidate separately at 20, 40, and 60 journeys/s, with a 30-second warm-up and three 60-second measurements at each rate. Each completed journey sends 12 HTTP requests, giving approximately 240, 480, and 720 requests/s respectively.

See [runner documentation](scripts/README.md) for prerequisites, settings, and result files.

## Workload and interpretation

k6 uses a constant arrival rate to start journeys covering login, token refresh, Todo CRUD, and logout. Readiness checks run outside the measured workload.

Spring uses virtual threads and Caffeine; Go uses goroutines and Ristretto. Both cache Todo reads and user lookups with a configurable one-hour default TTL. Caches are process-local, so external database changes may remain invisible until expiry. Password verification runs on every login.

See the [k6 workload notes](load/k6/README.md), [observability setup](infra/observability/README.md), and [benchmark report](docs/benchmark-results.md) for scenario and measurement details.

## Shared API and operations

- All candidates use the same PostgreSQL schema and seed data. Spring JVM and Native share the same Java source.
- Springdoc and Huma generate the OpenAPI documentation. API errors support English and Turkish.
- Both applications export telemetry over OTLP. The [observability guide](infra/observability/README.md) covers dashboards and the local LGTM setup.
- Compose pulls published images. After creating `.env`, run `docker compose pull`, then `docker compose --profile spring-jvm up -d` (or select `spring-native` or `go`). Run k6 with `docker compose --profile load run --rm k6`.

## Test environment

| Property | Value |
|---|---|
| Processor | Apple M2 Pro, 12 logical CPUs |
| Memory | 32 GiB RAM |
| Operating system | macOS 26.3 |
| Load generator | k6 2.4.0 |
| Database | PostgreSQL 19.0 |
| Observability | Grafana OTel LGTM 0.42.0 |

### Application technologies

| Layer | Spring Boot JVM | Spring Boot Native | Go Fiber |
|---|---|---|---|
| Framework | Spring Boot 4.2.0 | Spring Boot 4.2.0 | Fiber 3.7.0 |
| Runtime | GraalVM CE JVM, Java 25 | GraalVM CE Native Image | Go 1.27.5 |
| HTTP server | Tomcat | Tomcat | FastHTTP |
| Concurrency | Virtual threads | Virtual threads | Goroutines |
| ORM | Spring Data JPA / Hibernate | Spring Data JPA / Hibernate | GORM |
| Connection pool | HikariCP | HikariCP | database/sql |
| Cache | Caffeine | Caffeine | Ristretto |
| Telemetry | OpenTelemetry (OTLP) | OpenTelemetry (OTLP) | OpenTelemetry (OTLP) |

## Results

This comparison used a target load of 60 user journeys/s. Each journey contains 12 HTTP requests. Latencies are medians of the corresponding statistics from three repetitions; the full method and raw evidence are in the [benchmark report](docs/benchmark-results.md).

| Metric | Spring Boot JVM | Spring Boot Native | Go Fiber |
|---|---:|---:|---:|
| HTTP throughput (RPS) | 719.66 | 719.66 | 719.79 |
| HTTP average (ms) | 9.24 | 8.69 | 5.97 |
| HTTP p50 (ms) | 1.88 | 1.02 | 0.62 |
| HTTP p95 (ms) | 87.79 | 89.87 | 62.24 |
| HTTP p99 (ms) | 93.32 | 92.96 | 62.93 |
| HTTP errors (%) | 0.00 | 0.00 | 0.00 |
| Average CPU use (cores) | 5.91 | 5.64 | 3.89 |
| Average memory use (MiB) | 590.2 | 270.8 | 62.4 |
| Startup time (ms) | 3,279 | 283 | 23 |
| Docker image download size, Linux/amd64 (MiB) | 135.0 | 77.0 | 13.8 |

Startup times were measured separately from the load test; Spring and Go use different lifecycle boundaries. Image sizes are compressed Docker Hub download sizes checked on December 14, 2026; the local benchmark did not use these images. The results describe this workload and do not establish maximum capacity.

## API results

API latency is in milliseconds. Each value is the median of that statistic across the three runs. See the [full benchmark report](docs/benchmark-results.md) for per-run results and throughput by API.

| API step | Metric | Spring Boot JVM | Spring Boot Native | Go Fiber |
|---|---|---:|---:|---:|
| Login | Average | 89.56 | 91.86 | 62.50 |
|  | p50 | 88.62 | 90.12 | 62.34 |
|  | p95 | 95.74 | 112.53 | 63.24 |
|  | p99 | 101.82 | 118.29 | 64.45 |
| Refresh token | Average | 3.17 | 1.70 | 1.49 |
|  | p50 | 2.99 | 1.48 | 1.44 |
|  | p95 | 4.83 | 2.57 | 2.06 |
|  | p99 | 6.77 | 5.27 | 2.99 |
| Create Todo | Average | 1.90 | 1.09 | 0.79 |
|  | p50 | 1.75 | 0.94 | 0.75 |
|  | p95 | 3.04 | 1.60 | 1.03 |
|  | p99 | 4.81 | 4.26 | 1.48 |
| List Todos | Average | 2.30 | 1.51 | 0.54 |
|  | p50 | 2.16 | 1.30 | 0.50 |
|  | p95 | 3.57 | 2.37 | 0.65 |
|  | p99 | 5.06 | 5.13 | 1.02 |
| Read Todo (first GET) | Average | 1.71 | 0.99 | 0.52 |
|  | p50 | 1.57 | 0.84 | 0.38 |
|  | p95 | 2.82 | 1.59 | 0.55 |
|  | p99 | 4.54 | 4.18 | 8.31 |
| Partially update Todo | Average | 2.44 | 1.35 | 1.59 |
|  | p50 | 2.29 | 1.16 | 0.91 |
|  | p95 | 3.80 | 2.38 | 8.86 |
|  | p99 | 5.67 | 4.73 | 12.56 |
| Update Todo | Average | 2.36 | 1.37 | 1.18 |
|  | p50 | 2.23 | 1.14 | 0.88 |
|  | p95 | 3.75 | 2.46 | 1.69 |
|  | p99 | 5.40 | 4.91 | 11.00 |
| Delete Todo | Average | 1.79 | 1.02 | 0.70 |
|  | p50 | 1.66 | 0.85 | 0.66 |
|  | p95 | 2.94 | 1.79 | 1.05 |
|  | p99 | 4.51 | 4.13 | 1.87 |
| Logout | Average | 1.64 | 0.95 | 0.68 |
|  | p50 | 1.51 | 0.79 | 0.64 |
|  | p95 | 2.76 | 1.67 | 1.05 |
|  | p99 | 4.38 | 4.03 | 1.77 |

See the [k6 workload notes](load/k6/README.md) for scenario details.

## Error message localization

API error titles, details, and validation messages are available in English and Turkish; English is the default. Spring uses
`apps/spring/src/main/resources/i18n/messages.properties`; add a corresponding
`messages_<language>.properties` file for another language. The Go application
uses embedded catalogs under `apps/go/internal/message/i18n/<language>.json`;
add a catalog there, register the language in the Go message package, and rebuild the application. Both select available translations
from the request's `Accept-Language` header and fall back to English for missing
translations. Keep equivalent message keys and meanings in both catalogs. Error
codes and response structure remain language-independent. OpenAPI examples describe
the English default.
