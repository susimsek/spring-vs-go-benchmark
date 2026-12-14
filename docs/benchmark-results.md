# Spring vs Go Benchmark

**Date:** December 12, 2026 · **Tool:** k6 2.4.0 · **Load:** 60 user journeys/s · **Repetitions:** 3 rounds

## Executive summary

Spring Boot JVM, Spring Boot Native, and Go Fiber were measured three times each using the same user journey of 12 HTTP requests at a target of 60 journeys/s. All nine measurements achieved approximately 720 HTTP RPS, with no failed requests, failed checks, or dropped iterations. In this workload, Go Fiber had lower HTTP and journey latency and lower application CPU and memory use. Native used less memory than the JVM candidate. These results compare the candidates at this load on this machine; they do not show maximum capacity.

## Results

RPS is the achieved HTTP request rate. Latency values are medians of the corresponding statistics from the three repetitions. The p50/p95/p99 values are medians of per-run percentiles, not percentiles computed over pooled samples. HTTP durations include k6 send, wait, and receive time, and combine all API steps. Individual repetitions are shown below.

| Metric | Spring Boot JVM | Spring Boot Native | Go Fiber |
|---|---:|---:|---:|
| Target user journeys (journeys/s) | 60 | 60 | 60 |
| HTTP throughput (RPS) | 719.66 | 719.66 | 719.79 |
| HTTP average (ms) | 9.24 | 8.69 | 5.97 |
| HTTP p50 (ms) | 1.88 | 1.02 | 0.62 |
| HTTP p95 (ms) | 87.79 | 89.87 | 62.24 |
| HTTP p99 (ms) | 93.32 | 92.96 | 62.93 |
| HTTP errors (%) | 0.00 | 0.00 | 0.00 |
| Failed checks / dropped iterations | 0 / 0 | 0 / 0 | 0 / 0 |
| Average CPU use (cores) | 5.91 | 5.64 | 3.89 |
| Average memory use (MiB) | 590.2 | 270.8 | 62.4 |
| Startup time (ms) | 3,279 | 283 | 23 |
| Docker image size (MiB) | 135.0 | 77.0 | 13.8 |

CPU and RSS were sampled from application processes approximately every two seconds; 100% CPU is roughly one fully utilized core. Resource values compare the per-run mean usage. Startup time is the average of ten `application.ready.time` samples per candidate from Grafana, measured separately from the load test. Spring and Go use different lifecycle boundaries; Go measures from application initialization to its listener starting. [Startup samples](../results/startup-20261212T200106Z/grafana-startup-metrics.json).

Compressed Linux/amd64 Docker Hub download sizes were checked on December 14, 2026, for the published `spring-jvm`, `spring-native`, and `go` tags. These images were not used in the local benchmark; unpacked disk usage can differ and tags can change.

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

## Method

Each application ran separately against the same PostgreSQL 19 cluster, schema, indexes, and seed data. The database was reseeded with the same fixture before each candidate. A successful user journey consists of 12 HTTP requests covering login, refresh, Todo create/list/read, PATCH, PUT, verification reads, delete, and logout. BCrypt cost was 10, and the database connection-pool limits were 4/32.

Before measurement, each candidate received 15 seconds at 20 journeys/s, 15 seconds at 40 journeys/s, and 30 seconds of warm-up at 60 journeys/s. Measurement then held 60 journeys/s for 180 seconds. Each candidate was measured three times, rotating candidate order between rounds: JVM → Native → Go; Native → Go → JVM; Go → JVM → Native. Profiling was disabled. The applications, k6, PostgreSQL, and LGTM ran on the same machine; 60 k6 VUs were preallocated for measured runs. Each run used a separate application process.

Run results and time windows: [Round 1](../results/20261212T180446Z_27396/environment.txt), [Round 2](../results/20261212T181930Z_35785/environment.txt), and [Round 3](../results/20261212T183415Z_44354/environment.txt). The k6 summaries, run manifests, application/k6 resource samples, and PostgreSQL activity samples are in each run directory.

## Acceptance criteria and limitations

All nine measurements achieved the target rate; `dropped_iterations`, failed HTTP requests, and failed checks were zero. This shows that the candidates sustained this 60 journeys/s workload during the measured windows. Since no higher load was tested, these results do not establish maximum capacity. k6, PostgreSQL, and LGTM shared the same machine and its resources; results may differ on other hardware or deployment setups. Because profiling was disabled, this run is not a profiler-based bottleneck diagnosis.

## Repetition results

| Candidate | Round | HTTP RPS | HTTP p95 (ms) | Journey p95 (ms) | Errors / dropped iterations | Status |
|---|---:|---:|---:|---:|---:|---|
| Spring Boot JVM | 1 | 719.69 | 83.94 | 97 | 0 / 0 | Passed |
| Spring Boot JVM | 2 | 719.64 | 87.79 | 124 | 0 / 0 | Passed |
| Spring Boot JVM | 3 | 719.66 | 88.14 | 136 | 0 / 0 | Passed |
| Spring Boot Native | 1 | 719.66 | 89.87 | 129 | 0 / 0 | Passed |
| Spring Boot Native | 2 | 719.67 | 89.82 | 127 | 0 / 0 | Passed |
| Spring Boot Native | 3 | 719.61 | 97.10 | 187 | 0 / 0 | Passed |
| Go Fiber | 1 | 719.78 | 62.22 | 83 | 0 / 0 | Passed |
| Go Fiber | 2 | 719.79 | 62.24 | 82 | 0 / 0 | Passed |
| Go Fiber | 3 | 719.79 | 63.15 | 86 | 0 / 0 | Passed |

## Throughput by API

Each standard single API step received approximately 60 requests/s. Since a journey contains four GET requests, the combined Todo read rate is approximately 240 requests/s. Values are medians across the three runs.

| API | Spring Boot JVM | Spring Boot Native | Go Fiber |
|---|---:|---:|---:|
| Login | 59.97 | 59.97 | 59.98 |
| Refresh token | 59.97 | 59.97 | 59.98 |
| Create Todo | 59.97 | 59.97 | 59.98 |
| List Todos | 59.97 | 59.97 | 59.98 |
| Read Todo (four GETs combined) | 239.90 | 239.87 | 239.93 |
| Partially update Todo | 59.97 | 59.97 | 59.98 |
| Update Todo | 59.97 | 59.97 | 59.98 |
| Delete Todo | 59.97 | 59.97 | 59.98 |
| Logout | 59.97 | 59.97 | 59.98 |

## API results

Latencies are in milliseconds and show the median of each statistic across the three runs. Each API step is reported separately; p50, p95, and p99 are summarized independently.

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
