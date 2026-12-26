# Local benchmark runner

## Startup measurement

With PostgreSQL and LGTM already running and all three local artifacts built, measure startup independently of k6:

```sh
set -a
source .env
set +a
python3 scripts/measure-startup.py
```

The script starts each candidate ten times in rotated order and records process launch to the first successful readiness response with a monotonic clock and 10 ms probe interval. It saves external readiness samples, artifact hashes, and logs under `results/startup-<UTC timestamp>/`. After readiness, each process stays alive for six seconds so `application.started.time` and `application.ready.time` can export through OTLP; this wait is outside the measured time. For the December 12 run, Grafana query samples and their averages are saved as `grafana-startup-metrics.json` alongside the run. Spring readiness checks application state and database health; Go readiness checks database connectivity.

## Load benchmark

Run the sequential local sweep from the project root:

```sh
./scripts/run-benchmarks.sh
```

The runner reads `.env` (and creates it from `.env.example` if missing), checks for k6 v2.4.0, and uses the existing Homebrew PostgreSQL 19 data directory at `/opt/homebrew/var/postgresql@19`. If that exact cluster is stopped, it starts it once and leaves it running. It will not run `initdb`, create another cluster/database, or stop PostgreSQL. It verifies the server version, data directory, and existing benchmark database before proceeding.

For each selected candidate, the runner builds a host-platform artifact with `scripts/build-artifacts.sh`, resets the same PostgreSQL database using the checked-in schema and seed scripts, starts the app as a local process, and waits for `/actuator/health/readiness` on Spring or `/readyz` on Go. It then runs one 30-second constant-rate warm-up at each target and the configured measured repetitions at that target. Each successful k6 journey has 12 requests covering login, refresh, CRUD, a repeat read and logout. The offered rates default to 20, 40, and 60 journeys per second; defaults are three 60-second measured repetitions per rate.

To measure only 60 journeys/s after staged warm-up, set `PREWARM_RATES="20 40" PREWARM_SECONDS=15 LOAD_RATES=60`. Each prewarm level runs without a measured repetition; the usual 60 journeys/s warm-up and measurement follow. Prewarm outcomes remain in `runs.tsv` and threshold failures are reported. This prepares a warm measurement; it does not establish cold-start capacity.

The local benchmark defaults to `DB_POOL_MIN_CONNS=4` and `DB_POOL_MAX_CONNS=32` for each candidate. Re-evaluate waits, latency, error rates and the PostgreSQL connection budget when workload or deployment changes. HikariCP maintains its minimum idle setting; Go's `database/sql` pool uses different idle-connection semantics. Caller environment overrides allow comparing other limits without editing `.env`.

The default k6 VU allocation is based on twice the concurrency implied by the journey p99 threshold. To investigate sustained arrival rate when journeys take longer than that threshold, set `K6_PRE_ALLOCATED_VUS` before starting the runner. The limit is 1,000, matching the seeded accounts; these VUs are reserved in advance, and the configured arrival rate does not change. Record generator CPU and memory when changing this value. A larger reserve can prevent generator-side drops, but it does not fix slow responses or prove the service has enough capacity.

Set `TODO_CYCLES=3 LOAD_RATES=24` for a separate session workload with three Todo lifecycles per login, refresh and logout. Successful sessions make 30 requests each, so 24 sessions/s produce approximately 720 HTTP requests/s; individual operation rates and the login-to-CRUD mix differ from the default workload. Record them separately and compare like workloads across candidates.

The runner terminates only the candidate app and k6 processes. PostgreSQL remains running with the same database; the next candidate gets the same fixture by replaying the seed SQL. It does not build or start app runtime images, Compose services, or containers. CI packages published container images using separate Linux artifacts under `dist/linux/`.

By default, the candidate listens on `127.0.0.1:18080`. Set `APP_PORT` and `APP_BASE_URL` to override the app address. Application telemetry and, by default, k6 metrics are exported over OTLP to the local Collector (`http://127.0.0.1:4318` by default). Set `K6_OTEL_OUTPUT=false` to disable k6's OTLP output. `INCLUDE_ADMIN_LIST=true` enables an additional admin-list request for journeys using the seeded administrator; it is not guaranteed in a short run. No application endpoint is scraped. `environment.txt` records the app URL, OTLP endpoint, export setting, and installed `grafana-otel-lgtm` formula version.

Both applications use the standard `OTEL_TRACES_SAMPLER` and `OTEL_TRACES_SAMPLER_ARG` environment variables. The runner defaults to `parentbased_traceidratio` and `1.0` for both candidates. Set them before the run to change the sampling policy consistently, for example `OTEL_TRACES_SAMPLER=parentbased_traceidratio OTEL_TRACES_SAMPLER_ARG=0.25 scripts/run-benchmarks.sh`. Compose and both Helm charts pass the same variables to their application containers.

Install LGTM from the published Homebrew tap; this benchmark checkout does not maintain its own formula:

```sh
brew tap susimsek/otel-lgtm
brew install susimsek/otel-lgtm/grafana-otel-lgtm
brew services start grafana-otel-lgtm
```

Manage the service with `brew services start|stop|restart grafana-otel-lgtm`. The published formula also provides `grafana-otel-lgtm status`, `upgrade`, and `uninstall` helpers. The benchmark runner expects the formula to be installed and records its version; it does not install or update the observability stack itself.

All measured traffic and the PostgreSQL connection stay on the same Mac. The local PostgreSQL clients disable GSS encryption and TLS so a machine without Kerberos does not stall while negotiating a GSS channel; Spring JDBC and Go use the same unencrypted loopback transport. PostgreSQL documents `PGGSSENCMODE` as the environment equivalent of `gssencmode`; pgJDBC exposes `gssEncMode` and `sslmode` connection properties. This setting is specific to the loopback benchmark.

## Local artifacts and configuration

The host artifacts are written to ignored `dist/local/` paths:

- `dist/local/spring-jvm/app.jar`
- `dist/local/spring-native/todo-api`
- `dist/local/go/todo-api`

The JVM and Spring Native candidates use SDKMAN GraalVM Community 25.6.5.1 and Maven. From the project root, activate the pinned SDKMAN environment with `sdk env`; `.sdkmanrc` selects the local toolchain without changing the default version for other projects. Go builds for the host operating system and architecture. The macOS Native Image and Go artifacts are not Linux runtime-image inputs.

The runner fixes BCrypt cost at 10, checks the shared fixture cost, and records both in the run metadata.

Useful shell overrides:

```sh
CANDIDATES="spring-jvm go" LOAD_RATES="20 40" ITERATIONS=1 \
WARMUP_SECONDS=5 HOLD_SECONDS=10 ./scripts/run-benchmarks.sh
```

`PGDATA`, `PG19_BIN`, `POSTGRES_HOST`, `POSTGRES_PORT`, and `POSTGRES_DB` can select the existing local PG19 cluster/database. Keep them pointed at the one intended instance. `K6_BIN` can point to a local k6 v2.4.0 binary if it is not on `PATH`. By default, `APP_PROCESSORS` is the host logical CPU count, detected once and used for every candidate (`ActiveProcessorCount` for Spring and `GOMAXPROCS` for Go). Set it explicitly to freeze a different common value. This controls runtime CPU visibility/scheduling; it is not a hard CPU quota. The local processes can use the whole host, which is recorded as unbounded CPU and memory in `environment.txt`.

## Results

Each sweep is saved below `results/<UTC timestamp>_<pid>/`. It includes `environment.txt`, `runs.tsv`, `startup.tsv`, `candidate-status.tsv`, per-run `summary.json` and `run-metadata.json`, app/k6 logs, process CPU/RSS samples, and PostgreSQL active/total connection samples. Startup records include monotonic elapsed milliseconds from process launch to successful readiness; readiness is polled approximately every 100 ms, so the value is not an exact internal startup timestamp. A nonzero k6 exit records a failed threshold and retains the summary so later repetitions and candidates can continue. After all candidates, the runner exits nonzero if any candidate failed a required stage or threshold.

PostgreSQL samples also count active backends waiting on any event, `Lock`, `LWLock` or `IO`, record observed I/O event names, and count connections idle in a transaction. The longest sampled transaction age and idle-in-transaction duration are in milliseconds. They are point-in-time `pg_stat_activity` observations approximately two seconds apart, not query-latency measurements; short waits may be missed. Visibility depends on the database role's monitoring privileges. See the [PostgreSQL monitoring documentation](https://www.postgresql.org/docs/current/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW).

The runner must not be described as a completed three-way comparison when a candidate fails its build or readiness check. A short smoke run validates build/start/API flow; it does not replace the full 20/40/60 journey-rate sweep.

## Connection references

- PostgreSQL 19 [libpq environment variables](https://www.postgresql.org/docs/19/libpq-envars.html) documents `PGGSSENCMODE` as the environment equivalent of the `gssencmode` connection parameter.
- pgJDBC's [connection setup documentation](https://jdbc.postgresql.org/documentation/use/) lists `gssEncMode` and `sslmode` as connection properties.

Application metrics, traces, and logs use OTLP; Prometheus remains the metrics backend. The Compose configuration separately scrapes the PostgreSQL exporter.
