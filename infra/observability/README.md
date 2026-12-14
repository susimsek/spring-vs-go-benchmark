# Local observability

Install the published Grafana OTel LGTM Homebrew formula. The benchmark checkout does not contain a local formula or service wrapper.

From the project root, install and start the stack:

```sh
brew tap susimsek/otel-lgtm
brew install susimsek/otel-lgtm/grafana-otel-lgtm
brew services start grafana-otel-lgtm
```

Use `brew services stop|restart grafana-otel-lgtm` to manage the service. The formula's `grafana-otel-lgtm status` command reports component readiness; `upgrade` and `uninstall` manage the package. Both services export metrics, traces, and logs to the Collector over OTLP/HTTP. The Collector forwards them to Prometheus, Tempo, and Loki respectively; application metric scraping is not used. The installed formula version is recorded with each run.

Data lives under `~/Library/Application Support/grafana-otel-lgtm` and is preserved when the formula is removed. The stack binds its services to loopback. Grafana is available at <http://127.0.0.1:3000>, Prometheus at <http://127.0.0.1:9090>, Tempo at <http://127.0.0.1:3200>, Loki at <http://127.0.0.1:3100>, and Pyroscope at <http://127.0.0.1:4040>. OTLP gRPC/HTTP is accepted by the collector on ports 4317/4318. Local Grafana credentials default to `admin` / `admin`; set `GRAFANA_ADMIN_USER` and `GRAFANA_ADMIN_PASSWORD` to override them.

## Dashboards

Docker Compose provisions the four checked-in dashboards automatically in its LGTM container. Spring JVM, Spring Native, and Go containers use their respective dashboard service names. These dashboards are separate from any installed in the local Homebrew Grafana instance.

Install the project dashboard after starting Grafana:

```sh
python3 infra/observability/install-dashboard.py
```

The command creates or updates the Spring JVM, Spring Native, Go Fiber and separate k6 Load Test dashboards; it does not replace unrelated dashboards or delete data. The rendered JSON files are in `grafana/dashboards`, generated from `grafana/dashboard-template.json`. It connects to local Grafana with the credentials above. Set `GRAFANA_URL`, `GRAFANA_ADMIN_USER`, and `GRAFANA_ADMIN_PASSWORD` when using a different endpoint or credentials. The three application dashboards group HTTP request rate, 4xx and 5xx rates, p95 and p99 latency, cache hits/misses and evictions, active, idle and maximum database connections, SQL operation rate, mean duration and errors, and process CPU and resident memory by service. k6 metrics appear only in the k6 dashboard, which uses a Runtime selector. Go exports its existing `database/sql` pool statistics through the OpenTelemetry `otelsql` instrumentation; Spring exports HikariCP statistics. Spring and Go HTTP latency histograms use different bucket boundaries, so percentiles are estimates and can differ in precision. The SQL panels compare Spring JDBC query observations with Go `database/sql` query and exec operations; their instrumentation boundaries differ and result-set iteration is measured separately. SQL duration is a mean, not a percentile. Open Grafana Explore to investigate traces in Tempo and logs in Loki. Rate calculations require multiple metric exports; error panels show zero when requests are observed but no errors have occurred.

The application dashboards use the runner's fixed `OTEL_SERVICE_NAME` values `todo-api-go`, `todo-api-spring-jvm`, and `todo-api-spring-native`. When starting Spring manually, set `OTEL_SERVICE_NAME` to the matching value; its shared default `todo-api-spring` does not distinguish JVM from Native. The Native dashboard shows virtual-thread pin and start-failure events; the JVM dashboard also shows scheduler state when the JVM exposes it. The Go dashboard shows goroutines. These concurrency metrics have different semantics and are not directly equivalent.

The HTTP section includes mean response duration, p95 and p99 estimates, and request rates by route and status, following the Kitezh dashboard's layout. Means are computed from the rate of the duration sum divided by the rate of the request count; no requests means no mean. Spring also exports a rolling-window HTTP maximum. It is not the maximum over the entire test. The current Go OTLP histogram is converted to a Prometheus histogram without a minimum or maximum series, so the Go dashboard does not claim a maximum or minimum. k6's end-of-run summary provides the observed client-side minimum and maximum for its run; client and server timings are different measurements.

The database section shows HikariCP's current pending requests and acquisition timeouts for Spring, and database/sql's cumulative wait events as a rate for Go. Mean acquisition time covers all HikariCP acquisitions but only waited acquisitions in Go; do not compare those numbers as identical populations. The Go mean has no value until at least one acquisition waits. Cache hit ratios are shown when there are lookups; cache entry counts are currently Spring-only, and dropped cache sets are Go-only. JVM GC pause and allocation panels are omitted from Native and Go, because the tested Native build did not emit equivalent GC pause metrics and Go's runtime metrics have different semantics. These are selected diagnostic panels, not an inventory of every exported metric.

The runtime panels include Spring managed heap and platform thread states for JVM and Native. Go includes its processor limit, memory categories, GC heap goal, goroutines and allocation rates. These panels follow the [OpenTelemetry Go runtime dashboard](https://github.com/open-telemetry/opentelemetry-go-compile-instrumentation/blob/main/demo/infrastructure/docker-compose/grafana/dashboards/dashboards/go-runtime-otel.json); the HTTP and pool sections also draw on the [Kitezh dashboard](https://github.com/susimsek/kitezh/blob/main/src/main/docker/observability/grafana/kitezh.json) and [Grafana's HikariCP dashboard](https://grafana.com/grafana/dashboards/20729-spring-boot-jdbc-hikaricp/).

The local benchmark runner starts an additional instance of the Collector bundled with the Homebrew LGTM package for each candidate. Its process receiver selects the candidate PID and exports OS CPU time and resident memory to the shared dashboard. It is stopped with the candidate. This collection adds host overhead; apply the same setup to each run. The runner also retains its existing OS process CSV samples. If the bundled collector is unavailable, the runner reports that dashboard process metrics are unavailable and continues recording CSV samples. When launching a service manually, the process panels require the same receiver to be started separately with the PID, process name and service name set in `infra/observability/process-metrics.yaml`.

The runtime memory panels are diagnostic, not directly equivalent process RSS measurements. Do not compare JVM heap with Go runtime memory as if they were equal RSS measurements. Profiling is separately opt-in; see [diagnostic profiling](profiling.md).

Both implementations export HTTP server traces and database spans; Spring also exports security observations. Spring uses Datasource Micrometer, the separate JDBC instrumentation project recommended by Spring Boot, and Go uses `otelsql` for `database/sql`. Spring Boot's own OpenTelemetry starter does not automatically instrument JDBC queries. Query spans are children of the request trace and can be inspected in Tempo through Grafana Explore. Bind parameter values are not included by default, but SQL query text can be exported; keep sensitive values in parameters rather than SQL literals. The pool metrics above describe connection usage, not query latency. Instrumentation adds work to both services, so compare candidates with the same telemetry settings and record those settings with the results.

Spring dashboards include repository invocation rates and mean durations by repository and method. Go instead shows database/sql operation rates and mean durations by operation type. These differ in scope and should not be treated as the same measurement. The tested Spring JDBC histogram exports only an infinite bucket, so it cannot produce a meaningful p95; Go's finite database/sql buckets support an estimated SQL p95. Individual statements belong in Tempo rather than metric labels. GC graphs may remain empty until a collection occurs.

Micrometer's Java 21 binder supplies virtual-thread metrics. The Native build explicitly enables JFR because the binder cannot start without it; JFR is not enabled by default in Native Image. The JVM scheduler MXBean metrics are not exposed by the tested Native runtime. Profiling and virtual-thread event capture have overhead; keep the same Native build settings throughout a comparison.

Go scheduler wait and GC pause histograms use the OpenTelemetry runtime producer. The benchmark runner opts into GC pause and cycle metrics with `OTEL_GO_X_RUNTIME_METRICS_OPTIN`; a manual launch must set that variable before starting Go. These runtime conventions are experimental. Endpoint duration panels group by route; telemetry age describes the runner process collector.
