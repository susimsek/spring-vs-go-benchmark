# Spring vs Go Benchmark

[![CI](https://github.com/susimsek/spring-vs-go-benchmark/actions/workflows/ci.yml/badge.svg)](https://github.com/susimsek/spring-vs-go-benchmark/actions/workflows/ci.yml)
[![Spring Boot Quality Gate](https://img.shields.io/sonar/quality_gate/susimsek_spring-vs-go-benchmark-spring?server=https%3A%2F%2Fsonarcloud.io&label=Spring%20Boot%20Quality%20Gate)](https://sonarcloud.io/summary/new_code?id=susimsek_spring-vs-go-benchmark-spring&branch=main)
[![Spring Boot Coverage](https://img.shields.io/sonar/coverage/susimsek_spring-vs-go-benchmark-spring?server=https%3A%2F%2Fsonarcloud.io&label=Spring%20Boot%20Coverage)](https://sonarcloud.io/summary/new_code?id=susimsek_spring-vs-go-benchmark-spring&branch=main)
[![Go Fiber Quality Gate](https://img.shields.io/sonar/quality_gate/susimsek_spring-vs-go-benchmark-go?server=https%3A%2F%2Fsonarcloud.io&label=Go%20Fiber%20Quality%20Gate)](https://sonarcloud.io/summary/new_code?id=susimsek_spring-vs-go-benchmark-go&branch=main)
[![Go Fiber Coverage](https://img.shields.io/sonar/coverage/susimsek_spring-vs-go-benchmark-go?server=https%3A%2F%2Fsonarcloud.io&label=Go%20Fiber%20Coverage)](https://sonarcloud.io/summary/new_code?id=susimsek_spring-vs-go-benchmark-go&branch=main)
[![Spring JVM Image Size](https://img.shields.io/docker/image-size/suayb/spring-vs-go-benchmark/spring-jvm?arch=amd64&label=Spring%20JVM%20Image%20Size)](https://hub.docker.com/r/suayb/spring-vs-go-benchmark)
[![Spring Native Image Size](https://img.shields.io/docker/image-size/suayb/spring-vs-go-benchmark/spring-native?arch=amd64&label=Spring%20Native%20Image%20Size)](https://hub.docker.com/r/suayb/spring-vs-go-benchmark)
[![Go Fiber Image Size](https://img.shields.io/docker/image-size/suayb/spring-vs-go-benchmark/go?arch=amd64&label=Go%20Fiber%20Image%20Size)](https://hub.docker.com/r/suayb/spring-vs-go-benchmark)
[![Grafana](https://img.shields.io/badge/Grafana-Observability-F46800?logo=grafana&logoColor=white)](https://grafana.com/)
[![Java](https://img.shields.io/badge/Java-25-ED8B00?logo=openjdk&logoColor=white)](https://openjdk.org/)
[![GraalVM](https://img.shields.io/badge/GraalVM-25-FF6600?logo=graalvm)](https://www.graalvm.org/)
[![Spring Boot](https://img.shields.io/badge/Spring%20Boot-4.2.1-6DB33F?logo=springboot&logoColor=white)](https://spring.io/projects/spring-boot/)
[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-3.8.0-00ACD7?logo=go&logoColor=white)](https://gofiber.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-19-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![k6](https://img.shields.io/badge/k6-2.4.0-7D64FF?logo=k6&logoColor=white)](https://grafana.com/oss/k6/)
[![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-OTLP-000000?logo=opentelemetry&logoColor=white)](https://opentelemetry.io/)
[![Docker](https://img.shields.io/badge/Docker-Containerized-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)
[![Docker Compose](https://img.shields.io/badge/Docker_Compose-Orchestration-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![Helm](https://img.shields.io/badge/Helm-Charts-0F1689?logo=helm&logoColor=white)](https://helm.sh/)

An end-to-end benchmark comparing Spring Boot JVM, Spring Boot Native, and Go Fiber using equivalent PostgreSQL-backed Todo APIs, a shared k6 workload, and OpenTelemetry observability.

![Overview of the benchmark candidates, PostgreSQL and observability](img/ovr.png)

Each candidate runs separately during measurement.

## Table of Contents

1. [Requirements](#requirements)
2. [Run Locally](#run-locally)
3. [Workload and Interpretation](#workload-and-interpretation)
4. [Application Standards](#application-standards)
5. [Shared API and Operations](#shared-api-and-operations)
6. [Docker Compose Support](#docker-compose-support)
7. [Helm](#helm)
8. [Test Environment](#test-environment)
   - [Application Technologies](#application-technologies)
9. [Results](#results)
10. [API Results](#api-results)

## Requirements

For the local macOS benchmark:

- Homebrew and PostgreSQL `19` with an existing benchmark database
- SDKMAN and GraalVM Community `25.6.5.1` (Java `25`)
- Maven and Go `1.27.5`
- k6 `2.4.0`, Python `3`, and `curl`
- Grafana OTel LGTM _(for local observability)_
- Docker and Docker Compose _(optional, for container deployment)_
- Kubernetes `1.24+` and Helm `3` _(optional, for Kubernetes deployment)_

## Run Locally

The native macOS runner starts PostgreSQL if needed and resets and reseeds the benchmark database before each candidate.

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

## Application standards

The Spring Boot and Go implementations share these conventions:

| Area | Convention |
|---|---|
| API documentation | OpenAPI |
| Authentication | JWT |
| Authorization | Role-based access control (RBAC) |
| Password hashing | BCrypt (cost 10) |
| Database | PostgreSQL |
| Cache | In-memory |
| Observability | OpenTelemetry (OTLP) |
| Error handling | [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) Problem Details |
| Input validation | 400 malformed input; 422 invalid fields |
| Internationalization | `Accept-Language`: English and Turkish |
| JSON | `camelCase`; optional null fields omitted |
| Date and time | UTC, [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) |
| Pagination | Zero-based: page 0–999, size 1–100 (default 20) |

## Shared API and operations

- All candidates use the same PostgreSQL schema and seed data. Spring JVM and Native share the same Java source.
- Springdoc and Huma generate the OpenAPI documentation.
- Both applications export telemetry over OTLP. The [observability guide](infra/observability/README.md) covers dashboards and the local LGTM setup.
- SonarCloud analyzes Spring and Go as separate projects using their `sonar-project.properties` files. CI requires a `SONAR_TOKEN` with access to both projects.

## Docker Compose Support

Create `.env` from `.env.example` and set the required passwords and JWT secret. Compose pulls published images and starts PostgreSQL and Grafana OTel LGTM alongside the selected application.

```sh
test -f .env || cp .env.example .env
docker compose --profile spring-jvm up -d
```

Select one application at a time; all three use port `8080`:

```sh
docker compose --profile spring-native up -d
docker compose --profile go up -d
```

Stop the current application before starting another, for example with `docker compose stop spring-jvm`. Check services with `docker compose ps`. Run the optional k6 workload against the running application with:

```sh
docker compose --profile load run --rm k6
```

Stop the stack with `docker compose --profile spring-jvm down`, replacing `spring-jvm` with the selected profile. PostgreSQL data persists in the Compose volume.

## Helm

The charts deploy Spring Boot JVM, Spring Boot Native, and Go Fiber as separate releases. PostgreSQL, its schema, the Kubernetes Secret, and the OTLP collector must be configured separately; see the [Helm guide](helm/README.md) for prerequisites and optional k6 Jobs.

Lint and render the charts:

```sh
helm lint ./helm/spring-boot -f ./helm/spring-boot/values-jvm.yaml
helm lint ./helm/spring-boot -f ./helm/spring-boot/values-native.yaml
helm lint ./helm/go-fiber
helm template spring-jvm ./helm/spring-boot -f ./helm/spring-boot/values-jvm.yaml
helm template spring-native ./helm/spring-boot -f ./helm/spring-boot/values-native.yaml
helm template go-fiber ./helm/go-fiber
```

Install or upgrade after configuring the prerequisites:

```sh
helm upgrade --install spring-jvm ./helm/spring-boot -f ./helm/spring-boot/values-jvm.yaml --wait
helm upgrade --install spring-native ./helm/spring-boot -f ./helm/spring-boot/values-native.yaml --wait
helm upgrade --install go-fiber ./helm/go-fiber --wait
```

Check releases with `helm list` and remove one with `helm uninstall <release>`.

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
| Framework | Spring Boot 4.2.1 | Spring Boot 4.2.1 | Fiber 3.8.0 |
| Runtime | GraalVM CE JVM, Java 25 | GraalVM CE Native Image | Go 1.27.5 |
| HTTP server | Tomcat | Tomcat | FastHTTP |
| Concurrency | Virtual threads | Virtual threads | Goroutines |
| ORM | Spring Data JPA / Hibernate | Spring Data JPA / Hibernate | GORM |
| Connection pool | HikariCP | HikariCP | database/sql |
| Cache | Caffeine | Caffeine | Ristretto |
| Telemetry | OpenTelemetry (OTLP) | OpenTelemetry (OTLP) | OpenTelemetry (OTLP) |
| Linter | Checkstyle | Checkstyle | GolangCI-Lint |
| Code quality | SonarCloud | SonarCloud | SonarCloud |

## Results

The application technology table describes the current checkout. The preserved benchmark results below were measured with the versions listed in the [benchmark report](docs/benchmark-results.md); they have not been rerun after these dependency updates.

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
| Docker image size (MiB) | 135.0 | 77.0 | 13.8 |

Startup times were measured separately from the load test; Spring and Go use different lifecycle boundaries. Image sizes are compressed Linux/amd64 Docker Hub download sizes checked on December 14, 2026; the local benchmark did not use these images. The results describe this workload and do not establish maximum capacity.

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
