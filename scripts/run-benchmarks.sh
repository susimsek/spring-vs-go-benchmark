#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ ! -f .env ]]; then
  cp .env.example .env
  printf 'Created %s/.env from .env.example. Values are local benchmark credentials only.\n' "$ROOT_DIR"
fi

# Preserve caller overrides while loading local defaults.
declare -a inherited_env=()
while IFS= read -r env_line; do
  if [[ "$env_line" =~ ^([A-Za-z_][A-Za-z0-9_]*)= ]]; then
    env_key="${BASH_REMATCH[1]}"
    if [[ ${!env_key+x} ]]; then inherited_env+=("$env_key" "${!env_key}"); fi
  fi
done < .env
set -a
# shellcheck disable=SC1091
. ./.env
set +a
for ((env_index = 0; env_index < ${#inherited_env[@]}; env_index += 2)); do
  env_key="${inherited_env[env_index]}"
  printf -v "$env_key" '%s' "${inherited_env[env_index + 1]}"
  export "${env_key?}"
done

OUTPUT_ROOT="${RUN_OUTPUT_DIR:-results}"
mkdir -p "$OUTPUT_ROOT"
OUTPUT_ROOT="$(cd "$OUTPUT_ROOT" && pwd -P)"
APP_PORT="${APP_PORT:-18080}"
APP_BASE_URL="${APP_BASE_URL:-http://127.0.0.1:${APP_PORT}}"
OTEL_EXPORTER_OTLP_ENDPOINT="${OTEL_EXPORTER_OTLP_ENDPOINT:-http://127.0.0.1:4318}"
OTEL_TRACES_SAMPLER="${OTEL_TRACES_SAMPLER:-parentbased_traceidratio}"
OTEL_TRACES_SAMPLER_ARG="${OTEL_TRACES_SAMPLER_ARG:-1.0}"
OTEL_GO_X_RUNTIME_METRICS_OPTIN="${OTEL_GO_X_RUNTIME_METRICS_OPTIN:-go.memory.gc.pause.duration,go.memory.gc.cycles}"
export OTEL_EXPORTER_OTLP_ENDPOINT OTEL_TRACES_SAMPLER OTEL_TRACES_SAMPLER_ARG OTEL_GO_X_RUNTIME_METRICS_OPTIN
OBSERVABILITY_STACK_VERSION="not-installed"
PROCESS_COLLECTOR=""
if command -v brew >/dev/null 2>&1; then
  lgtm_formula_info="$(brew list --versions grafana-otel-lgtm 2>/dev/null || true)"
  if [[ -n "$lgtm_formula_info" ]]; then
    OBSERVABILITY_STACK_VERSION="${lgtm_formula_info##* }"
    PROCESS_COLLECTOR="$(brew --prefix grafana-otel-lgtm)/libexec/bin/otelcol-contrib"
  fi
fi
detect_host_logical_cpus() {
  local detected=""
  if command -v sysctl >/dev/null 2>&1; then
    detected="$(sysctl -n hw.logicalcpu 2>/dev/null || true)"
  fi
  if [[ ! "$detected" =~ ^[1-9][0-9]*$ ]] && command -v getconf >/dev/null 2>&1; then
    detected="$(getconf _NPROCESSORS_ONLN 2>/dev/null || true)"
  fi
  if [[ ! "$detected" =~ ^[1-9][0-9]*$ ]]; then
    printf 'Could not detect the host logical CPU count; set APP_PROCESSORS explicitly.\n' >&2
    return 1
  fi
  printf '%s' "$detected"
}
HOST_LOGICAL_CPUS="$(detect_host_logical_cpus)"
APP_PROCESSORS="${APP_PROCESSORS:-$HOST_LOGICAL_CPUS}"
POSTGRES_HOST="${POSTGRES_HOST:-127.0.0.1}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_DB="${POSTGRES_DB:-todo_benchmark}"
POSTGRES_USER="${POSTGRES_USER:-benchmark}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:?Copy .env.example and set POSTGRES_PASSWORD first}"
JWT_SECRET="${JWT_SECRET:?Copy .env.example and set JWT_SECRET first}"
JWT_ISSUER="${JWT_ISSUER:-todo-runtime-benchmark}"
JWT_TTL_SECONDS="${JWT_TTL_SECONDS:-1800}"
DB_POOL_MIN_CONNS="${DB_POOL_MIN_CONNS:-4}"
DB_POOL_MAX_CONNS="${DB_POOL_MAX_CONNS:-32}"
PGDATA="${PGDATA:-/opt/homebrew/var/postgresql@19}"
PG19_BIN="${PG19_BIN:-/opt/homebrew/opt/postgresql@19/bin}"
K6_BIN="${K6_BIN:-$(command -v k6 || true)}"
K6_REQUIRED_VERSION=2.4.0
K6_OTEL_OUTPUT="${K6_OTEL_OUTPUT:-true}"
INCLUDE_ADMIN_LIST="${INCLUDE_ADMIN_LIST:-false}"
TODO_CYCLES="${TODO_CYCLES:-1}"
if [[ "$K6_OTEL_OUTPUT" != true && "$K6_OTEL_OUTPUT" != false ]]; then
  printf 'K6_OTEL_OUTPUT must be true or false.\n' >&2
  exit 2
fi
if [[ "$INCLUDE_ADMIN_LIST" != true && "$INCLUDE_ADMIN_LIST" != false ]]; then
  printf 'INCLUDE_ADMIN_LIST must be true or false.\n' >&2
  exit 2
fi
warmup_seconds="${WARMUP_SECONDS:-30}"
prewarm_seconds="${PREWARM_SECONDS:-15}"
hold_seconds="${HOLD_SECONDS:-60}"
iterations="${ITERATIONS:-3}"

for duration in "$warmup_seconds" "$prewarm_seconds" "$hold_seconds"; do
  if [[ ! "$duration" =~ ^[0-9]+$ ]] || (( duration < 1 )); then
    printf 'WARMUP_SECONDS, PREWARM_SECONDS and HOLD_SECONDS must be positive whole seconds.\n' >&2
    exit 2
  fi
done
if [[ ! "$iterations" =~ ^[1-9][0-9]*$ || ! "$APP_PROCESSORS" =~ ^[1-9][0-9]*$ || ! "$TODO_CYCLES" =~ ^[1-9][0-9]*$ ]]; then
  printf 'ITERATIONS, APP_PROCESSORS, or TODO_CYCLES has an invalid value.\n' >&2
  exit 2
fi
if [[ -z "$K6_BIN" || ! -x "$K6_BIN" ]]; then
  printf 'k6 v%s is required. Install the pinned local binary and set K6_BIN if it is not on PATH.\n' "$K6_REQUIRED_VERSION" >&2
  exit 127
fi
k6_version_output="$("$K6_BIN" version 2>&1)"
if [[ "$k6_version_output" != *"k6 v$K6_REQUIRED_VERSION "* ]]; then
  printf 'Expected k6 v%s, found: %s\n' "$K6_REQUIRED_VERSION" "$k6_version_output" >&2
  exit 2
fi
for utility in curl date ps python3 brew; do
  if ! command -v "$utility" >/dev/null 2>&1; then
    printf 'Required local command not found: %s\n' "$utility" >&2
    exit 127
  fi
done

read -r -a candidates <<< "${CANDIDATES:-spring-jvm spring-native go}"
read -r -a load_rates <<< "${LOAD_RATES:-20 40 60}"
prewarm_count=0
if [[ "${PREWARM_RATES:-}" =~ [^[:space:]] ]]; then
  read -r -a prewarm_rates <<< "$PREWARM_RATES"
  prewarm_count=${#prewarm_rates[@]}
fi
if (( ${#candidates[@]} == 0 || ${#load_rates[@]} == 0 )); then
  printf 'CANDIDATES and LOAD_RATES must include at least one entry.\n' >&2
  exit 2
fi
for candidate in "${candidates[@]}"; do
  case "$candidate" in spring-jvm|spring-native|go) ;; *) printf 'Unknown candidate: %s\n' "$candidate" >&2; exit 2 ;; esac
done
for rate in ${prewarm_rates[@]+"${prewarm_rates[@]}"} "${load_rates[@]}"; do
  if [[ ! "$rate" =~ ^[1-9][0-9]*$ ]]; then
    printf 'Invalid load rate: %s (use positive journey/s integers).\n' "$rate" >&2
    exit 2
  fi
done

PG_CTL="$PG19_BIN/pg_ctl"
PG_PSQL="$PG19_BIN/psql"
if [[ ! -x "$PG_CTL" || ! -x "$PG_PSQL" || ! -d "$PGDATA" ]]; then
  printf 'PostgreSQL 19 Homebrew binaries/data directory are required. Expected PGDATA=%s and PG19_BIN=%s. The runner will not initialize a new cluster.\n' "$PGDATA" "$PG19_BIN" >&2
  exit 2
fi

psql_benchmark() {
  PGPASSWORD="$POSTGRES_PASSWORD" PGGSSENCMODE=disable PGSSLMODE=disable PGCONNECT_TIMEOUT=3 "$PG_PSQL" -w -X -v ON_ERROR_STOP=1 \
    -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"
}

ensure_postgres_19() {
  if ! "$PG_CTL" -D "$PGDATA" status >/dev/null 2>&1; then
    printf 'Starting the existing Homebrew PostgreSQL 19 cluster at %s; it will remain running.\n' "$PGDATA"
    "$PG_CTL" -D "$PGDATA" -l "$PGDATA/benchmark-postgres.log" start
  fi

  local attempt server_version data_directory expected_directory running_port
  server_version=""
  for ((attempt = 1; attempt <= 30; attempt++)); do
    server_version="$(psql_benchmark -Atqc 'SHOW server_version_num' 2>/dev/null || true)"
    [[ -n "$server_version" ]] && break
    sleep 1
  done
  if [[ -z "$server_version" ]]; then
    printf 'The existing PostgreSQL cluster did not become ready on %s:%s.\n' "$POSTGRES_HOST" "$POSTGRES_PORT" >&2
    return 1
  fi
  if [[ "${server_version:0:2}" != 19 ]]; then
    printf 'Expected PostgreSQL 19, found server_version_num=%s. The runner will not switch or reset another server.\n' "$server_version" >&2
    return 1
  fi

  data_directory="$(sed -n '2p' "$PGDATA/postmaster.pid")"
  expected_directory="$(cd "$PGDATA" && pwd -P)"
  if [[ "$(cd "$data_directory" && pwd -P)" != "$expected_directory" ]]; then
    printf 'PostgreSQL 19 is serving from %s, expected the existing Homebrew directory %s.\n' "$data_directory" "$expected_directory" >&2
    return 1
  fi
  running_port="$(sed -n '4p' "$PGDATA/postmaster.pid")"
  if [[ "$running_port" != "$POSTGRES_PORT" ]]; then
    printf 'The existing Homebrew PostgreSQL cluster listens on port %s, expected POSTGRES_PORT=%s.\n' "$running_port" "$POSTGRES_PORT" >&2
    return 1
  fi

  psql_benchmark -Atqc 'SELECT 1' >/dev/null || {
    printf 'The existing PostgreSQL 19 cluster is ready, but benchmark database/user %s/%s is unavailable. The runner will not create another database or cluster.\n' "$POSTGRES_DB" "$POSTGRES_USER" >&2
    return 1
  }
  printf 'Using PostgreSQL %s at %s:%s with existing database %s.\n' \
    "$(psql_benchmark -Atqc 'SHOW server_version')" "$data_directory" "$running_port" "$POSTGRES_DB"
}

reseed_database() {
  local existing_schema
  existing_schema="$(psql_benchmark -Atqc "SELECT to_regclass('public.app_user') IS NOT NULL")" || return 1
  if [[ "$existing_schema" == f ]]; then
    psql_benchmark -f infra/postgres/init/001_schema.sql >/dev/null || return 1
  fi
  local hash_column_length
  hash_column_length="$(psql_benchmark -Atqc "SELECT character_maximum_length FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'app_user' AND column_name = 'password_hash'")" || return 1
  if [[ "$hash_column_length" != 60 ]]; then
    printf 'The existing database uses an older password schema; create a fresh benchmark database using the current schema.\n' >&2
    return 1
  fi
  psql_benchmark -f infra/postgres/init/002_seed.sql >/dev/null || return 1
  local counts
  counts="$(psql_benchmark -Atqc 'SELECT (SELECT count(*) FROM app_user), (SELECT count(*) FROM todo)')"
  if [[ "$counts" != '1000|50000' ]]; then
    printf 'Expected 1000 seeded users and 50000 todos; PostgreSQL returned %s.\n' "$counts" >&2
    return 1
  fi
}

RUN_ID_BASE="$(date -u '+%Y%m%dT%H%M%SZ')_$$"
RUN_ROOT="$OUTPUT_ROOT/$RUN_ID_BASE"
mkdir -p "$RUN_ROOT"
APP_PID=""
K6_PID=""
RESOURCE_SAMPLER_PID=""
PROCESS_COLLECTOR_PID=""

stop_process() {
  local pid="${1:-}"
  [[ -n "$pid" ]] || return 0
  if kill -0 "$pid" 2>/dev/null; then
    kill -TERM "$pid" 2>/dev/null || true
    for ((wait_count = 1; wait_count <= 30; wait_count++)); do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.2
    done
    kill -KILL "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
}

stop_candidate() {
  if [[ -n "$PROCESS_COLLECTOR_PID" ]]; then
    stop_process "$PROCESS_COLLECTOR_PID"
    PROCESS_COLLECTOR_PID=""
  fi
  if [[ -n "$APP_PID" ]]; then
    stop_process "$APP_PID"
    APP_PID=""
  fi
}

start_process_metrics() {
  local candidate="$1" log_path="$2" process_name
  if [[ ! -x "$PROCESS_COLLECTOR" ]]; then
    printf 'LGTM process collector unavailable; CPU and RSS remain available in resource CSV files.\n' >&2
    return 0
  fi
  process_name="$(ps -p "$APP_PID" -o comm= | xargs basename)"
  TODO_PROCESS_PID="$APP_PID" TODO_PROCESS_NAME="$process_name" TODO_METRIC_SERVICE="todo-api-$candidate" \
    "$PROCESS_COLLECTOR" --config infra/observability/process-metrics.yaml >> "$log_path" 2>&1 &
  PROCESS_COLLECTOR_PID=$!
  sleep 1
  if ! kill -0 "$PROCESS_COLLECTOR_PID" 2>/dev/null; then
    wait "$PROCESS_COLLECTOR_PID" || true
    PROCESS_COLLECTOR_PID=""
    printf 'Process metrics collector failed to start; inspect %s.\n' "$log_path" >&2
    return 1
  fi
}

stop_sampler() {
  if [[ -n "$RESOURCE_SAMPLER_PID" ]]; then
    kill "$RESOURCE_SAMPLER_PID" >/dev/null 2>&1 || true
    wait "$RESOURCE_SAMPLER_PID" >/dev/null 2>&1 || true
    RESOURCE_SAMPLER_PID=""
  fi
}

cleanup_on_exit() {
  local result=$?
  trap - EXIT INT TERM
  stop_sampler
  stop_process "$K6_PID"
  stop_candidate
  exit "$result"
}
trap cleanup_on_exit EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

start_candidate() {
  local candidate="$1" log_path="$2" app_processors="$APP_PROCESSORS"
  local db_url_go="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@$POSTGRES_HOST:$POSTGRES_PORT/$POSTGRES_DB?sslmode=disable"
  local db_url_spring="jdbc:postgresql://$POSTGRES_HOST:$POSTGRES_PORT/$POSTGRES_DB?sslmode=disable&gssEncMode=disable"
  case "$candidate" in
    spring-jvm)
      OTEL_SERVICE_NAME="todo-api-$candidate" PORT="$APP_PORT" DATABASE_URL="$db_url_spring" DATABASE_USER="$POSTGRES_USER" \
      DATABASE_PASSWORD="$POSTGRES_PASSWORD" JWT_SECRET="$JWT_SECRET" JWT_ISSUER="$JWT_ISSUER" JWT_TTL_SECONDS="$JWT_TTL_SECONDS" \
      DB_POOL_MIN_CONNS="$DB_POOL_MIN_CONNS" DB_POOL_MAX_CONNS="$DB_POOL_MAX_CONNS" \
        java -Dorg.apache.commons.logging.LogFactory=org.apache.commons.logging.impl.Slf4jLogFactory \
          -XX:+UseG1GC -XX:MaxRAMPercentage=75.0 \
          -XX:ActiveProcessorCount="$app_processors" -jar dist/local/spring-jvm/app.jar >> "$log_path" 2>&1 &
      APP_PID=$!
      ;;
    spring-native)
      OTEL_SERVICE_NAME="todo-api-$candidate" PORT="$APP_PORT" DATABASE_URL="$db_url_spring" DATABASE_USER="$POSTGRES_USER" \
      DATABASE_PASSWORD="$POSTGRES_PASSWORD" JWT_SECRET="$JWT_SECRET" JWT_ISSUER="$JWT_ISSUER" JWT_TTL_SECONDS="$JWT_TTL_SECONDS" \
      DB_POOL_MIN_CONNS="$DB_POOL_MIN_CONNS" DB_POOL_MAX_CONNS="$DB_POOL_MAX_CONNS" \
        dist/local/spring-native/todo-api \
          -XX:ActiveProcessorCount="$app_processors" >> "$log_path" 2>&1 &
      APP_PID=$!
      ;;
    go)
      OTEL_SERVICE_NAME="todo-api-$candidate" PORT="$APP_PORT" DATABASE_URL="$db_url_go" JWT_SECRET="$JWT_SECRET" JWT_ISSUER="$JWT_ISSUER" JWT_TTL_SECONDS="$JWT_TTL_SECONDS" \
      DB_POOL_MIN_CONNS="$DB_POOL_MIN_CONNS" DB_POOL_MAX_CONNS="$DB_POOL_MAX_CONNS" GOMAXPROCS="$app_processors" \
        dist/local/go/todo-api >> "$log_path" 2>&1 &
      APP_PID=$!
      ;;
  esac
}

wait_for_ready() {
  local label="$1" url="$2" attempt
  for ((attempt = 1; attempt <= 1200; attempt++)); do
    if ! kill -0 "$APP_PID" 2>/dev/null; then
      printf '%s exited before readiness; inspect its app log.\n' "$label" >&2
      return 1
    fi
    if curl --connect-timeout 2 --max-time 5 --silent --fail "$url" >/dev/null 2>&1; then
      printf '%s is ready at %s.\n' "$label" "$url"
      return 0
    fi
    sleep 0.1
  done
  printf 'Timed out waiting for %s at %s.\n' "$label" "$url" >&2
  return 1
}

run_k6() {
  local phase="$1" rate="$2" run_id="$3" log_path="$4" candidate="$5" results_dir endpoint insecure
  local -a k6_command=("$K6_BIN" run --summary-mode=full)
  endpoint="${OTEL_EXPORTER_OTLP_ENDPOINT%/}"
  insecure=false
  if [[ "$endpoint" == http://* ]]; then insecure=true; fi
  endpoint="${endpoint#http://}"
  endpoint="${endpoint#https://}"
  if [[ "$K6_OTEL_OUTPUT" == true ]]; then k6_command+=(--out opentelemetry); fi
  results_dir="$RUN_ROOT/$run_id"
  mkdir -p "$results_dir"
  RUN_ID="$run_id" RUN_PHASE="$phase" JOURNEYS_PER_SEC="$rate" TODO_CYCLES="$TODO_CYCLES" \
  WARMUP_SECONDS="$warmup_seconds" HOLD_SECONDS="$hold_seconds" \
  JOURNEY_P99_LIMIT_MS=500 BASE_URL="$APP_BASE_URL" RESULTS_DIR="$results_dir" \
  JWT_TTL_SECONDS="$JWT_TTL_SECONDS" INCLUDE_ADMIN_LIST="$INCLUDE_ADMIN_LIST" \
  BCRYPT_COST=10 SEED_BCRYPT_COST=10 \
  K6_OTEL_SERVICE_NAME="k6-todo-api-$candidate" K6_OTEL_METRIC_PREFIX=k6_ \
  K6_OTEL_EXPORTER_PROTOCOL=http/protobuf K6_OTEL_HTTP_EXPORTER_ENDPOINT="$endpoint" \
  K6_OTEL_HTTP_EXPORTER_INSECURE="$insecure" K6_OTEL_EXPORT_INTERVAL=5s \
    "${k6_command[@]}" \
      --tag "candidate=$candidate" --tag "phase=$phase" --tag "target_journeys_per_sec=$rate" \
      "$ROOT_DIR/load/k6/todo-lifecycle.js" > "$log_path" 2>&1 &
  K6_PID=$!
}

sample_local_resources() {
  local app_pid="$1" k6_pid="$2" process_csv="$3" database_csv="$4"
  printf 'timestamp,service,pid,cpu_percent,rss_kb\n' > "$process_csv"
  printf 'timestamp,active_backends,total_connections,max_connections,active_waiting,lock_waiting,lwlock_waiting,io_waiting,idle_in_transaction,oldest_idle_transaction_ms,oldest_transaction_ms,io_wait_events\n' > "$database_csv"
  (
    while kill -0 "$k6_pid" 2>/dev/null; do
      local now service pid stats cpu rss db_stats
      now="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
      for service in app k6; do
        if [[ "$service" == app ]]; then pid="$app_pid"; else pid="$k6_pid"; fi
        [[ -n "$pid" ]] || continue
        stats="$(ps -p "$pid" -o %cpu= -o rss= 2>/dev/null | awk '{printf "%s,%s", $1, $2}')"
        [[ -n "$stats" ]] || continue
        IFS=, read -r cpu rss <<< "$stats"
        printf '%s,%s,%s,%s,%s\n' "$now" "$service" "$pid" "$cpu" "$rss" >> "$process_csv"
      done
      db_stats="$(psql_benchmark -AtF, -qc "SELECT count(*) FILTER (WHERE state = 'active'), count(*), current_setting('max_connections')::int, count(*) FILTER (WHERE state = 'active' AND wait_event_type IS NOT NULL), count(*) FILTER (WHERE state = 'active' AND wait_event_type = 'Lock'), count(*) FILTER (WHERE state = 'active' AND wait_event_type = 'LWLock'), count(*) FILTER (WHERE state = 'active' AND wait_event_type = 'IO'), count(*) FILTER (WHERE state LIKE 'idle in transaction%'), coalesce(max(extract(epoch FROM clock_timestamp() - state_change)) FILTER (WHERE state LIKE 'idle in transaction%') * 1000, 0)::bigint, coalesce(max(extract(epoch FROM clock_timestamp() - xact_start)) * 1000, 0)::bigint, coalesce(string_agg(DISTINCT wait_event, '|' ORDER BY wait_event) FILTER (WHERE state = 'active' AND wait_event_type = 'IO'), '') FROM pg_stat_activity WHERE datname = current_database() AND pid <> pg_backend_pid()" 2>/dev/null || true)"
      [[ -n "$db_stats" ]] && printf '%s,%s\n' "$now" "$db_stats" >> "$database_csv"
      sleep 2
    done
  ) &
  RESOURCE_SAMPLER_PID=$!
}

ensure_postgres_19 || exit 2
reseed_database || exit 2
pg_data_directory="$(sed -n '2p' "$PGDATA/postmaster.pid")"
pg_server_version="$(psql_benchmark -Atqc 'SHOW server_version')"
seed_bcrypt_cost="$(psql_benchmark -Atqc 'SELECT DISTINCT split_part(password_hash, chr(36), 3) FROM app_user ORDER BY 1 LIMIT 1')"
if [[ "$seed_bcrypt_cost" != 10 ]]; then
  printf 'Expected BCrypt cost 10 seed hashes.\n' >&2
  exit 2
fi

{
  printf 'started_utc=%s\n' "$RUN_ID_BASE"
  printf 'host_os=%s\nhost_arch=%s\n' "$(uname -s)" "$(uname -m)"
  printf 'app_port=%s\napp_base_url=%s\n' "$APP_PORT" "$APP_BASE_URL"
  printf 'observability_stack=grafana-otel-lgtm\nobservability_stack_version=%s\notlp_endpoint=%s\n' \
    "$OBSERVABILITY_STACK_VERSION" "$OTEL_EXPORTER_OTLP_ENDPOINT"
  printf 'otel_traces_sampler=%s\notel_traces_sampler_arg=%s\n' \
    "$OTEL_TRACES_SAMPLER" "$OTEL_TRACES_SAMPLER_ARG"
  printf 'load_generator=k6\nk6_version=%s\nk6_binary=%s\n' "$K6_REQUIRED_VERSION" "$K6_BIN"
  printf 'k6_pre_allocated_vus=%s\n' "${K6_PRE_ALLOCATED_VUS:-automatic}"
  printf 'candidate_order=%s\nload_rates_journeys_per_second=%s\niterations=%s\n' \
    "${candidates[*]}" "${load_rates[*]}" "$iterations"
  printf 'warmup_seconds=%s\nramp_seconds=0\nhold_seconds=%s\n' "$warmup_seconds" "$hold_seconds"
  printf 'prewarm_rates_journeys_per_second=%s\nprewarm_seconds=%s\n' "${PREWARM_RATES:-}" "$prewarm_seconds"
  printf 'bcrypt_cost=10\nseed_hash_cost=%s\ndb_pool_min_connections=%s\ndb_pool_max_connections=%s\n' \
    "$seed_bcrypt_cost" "$DB_POOL_MIN_CONNS" "$DB_POOL_MAX_CONNS"
  printf 'postgres_version=%s\npostgres_data_directory=%s\npostgres_host=%s\npostgres_port=%s\npostgres_database=%s\n' \
    "$pg_server_version" "$pg_data_directory" "$POSTGRES_HOST" "$POSTGRES_PORT" "$POSTGRES_DB"
  printf 'host_logical_cpus=%s\napplication_cpu_visibility=%s\napplication_cpu_quota=unbounded-host\napplication_memory_limit=unbounded-host\nload_generator_resource_limit=unbounded-host\n' \
    "$HOST_LOGICAL_CPUS" "$APP_PROCESSORS"
  printf 'journey_requests=%s\ntodo_cycles=%s\nadmin_list_optional=%s\nk6_otlp_output=%s\narrival_model=constant-arrival-rate\n' \
    "$((3 + 9 * TODO_CYCLES))" "$TODO_CYCLES" "$INCLUDE_ADMIN_LIST" "$K6_OTEL_OUTPUT"
} > "$RUN_ROOT/environment.txt"

printf 'candidate\tphase\tjourneys_per_sec\trepetition\trun_id\trun_start_epoch\trun_end_epoch\thold_start_epoch\thold_end_epoch\texit_code\n' > "$RUN_ROOT/runs.tsv"
printf 'candidate\tapp_start_epoch\tready_epoch\tstartup_to_ready_seconds\tstartup_to_ready_milliseconds\n' > "$RUN_ROOT/startup.tsv"
printf 'candidate\tstage\tresult\n' > "$RUN_ROOT/candidate-status.tsv"

sweep_failures=0
for candidate in "${candidates[@]}"; do
  printf '\n=== Candidate: %s ===\n' "$candidate"
  candidate_assertion_failures=0
  candidate_root="$RUN_ROOT/$candidate"
  mkdir -p "$candidate_root/logs"

  if ! scripts/build-artifacts.sh "$candidate" > "$candidate_root/logs/artifact-build.log" 2>&1; then
    sweep_failures=1
    printf '%s\tartifact-build\tfailed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
    printf 'Artifact build failed for %s; see %s. Continuing to the next candidate.\n' "$candidate" "$candidate_root/logs/artifact-build.log" >&2
    continue
  fi
  printf '%s\tartifact-build\tpassed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
  if [[ -f "dist/local/$candidate/build-metadata.txt" ]]; then
    cp "dist/local/$candidate/build-metadata.txt" "$candidate_root/build-metadata.txt"
  fi

  if ! reseed_database; then
    sweep_failures=1
    printf '%s\tdatabase-reset\tfailed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
    printf 'Database reset failed for %s; not starting its service.\n' "$candidate" >&2
    continue
  fi

  app_log="$candidate_root/logs/app.log"
  app_start_epoch="$(date +%s)"
  app_start_ns="$(python3 -c 'import time; print(time.monotonic_ns())')"
  start_candidate "$candidate" "$app_log"
  readiness_path="/actuator/health/readiness"
  if [[ "$candidate" == go ]]; then readiness_path="/readyz"; fi
  if ! wait_for_ready "$candidate" "$APP_BASE_URL$readiness_path"; then
    sweep_failures=1
    printf '%s\tstartup\tfailed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
    stop_candidate
    continue
  fi
  ready_epoch="$(date +%s)"
  ready_ns="$(python3 -c 'import time; print(time.monotonic_ns())')"
  printf '%s\t%s\t%s\t%s\t%s\n' "$candidate" "$app_start_epoch" "$ready_epoch" \
    "$((ready_epoch - app_start_epoch))" "$(((ready_ns - app_start_ns) / 1000000))" >> "$RUN_ROOT/startup.tsv"

  if ! start_process_metrics "$candidate" "$candidate_root/logs/process-collector.log"; then
    sweep_failures=1
    printf '%s\tprocess-metrics\tfailed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
    stop_candidate
    continue
  fi

  configured_warmup_seconds="$warmup_seconds"
  all_rates=(${prewarm_rates[@]+"${prewarm_rates[@]}"} "${load_rates[@]}")
  for ((rate_index = 0; rate_index < ${#all_rates[@]}; rate_index++)); do
    rate="${all_rates[$rate_index]}"
    phase=warmup
    warmup_seconds="$configured_warmup_seconds"
    if (( rate_index < prewarm_count )); then
      phase=prewarm
      warmup_seconds="$prewarm_seconds"
    fi
    warmup_id="${candidate}_${rate}journeys_s_${phase}_${RUN_ID_BASE}"
    warmup_start="$(date +%s)"
    run_k6 warmup "$rate" "$warmup_id" "$candidate_root/logs/$warmup_id.log" "$candidate"
    sample_local_resources "$APP_PID" "$K6_PID" \
      "$candidate_root/resource-usage-${rate}jps-${phase}.csv" \
      "$candidate_root/database-activity-${rate}jps-${phase}.csv"
    warmup_status=0
    wait "$K6_PID" || warmup_status=$?
    K6_PID=""
    stop_sampler
    warmup_end="$(date +%s)"
    printf '%s\t%s\t%s\t0\t%s\t%s\t%s\t-\t-\t%s\n' \
      "$candidate" "$phase" "$rate" "$warmup_id" "$warmup_start" "$warmup_end" "$warmup_status" >> "$RUN_ROOT/runs.tsv"
    if (( warmup_status != 0 )); then
      candidate_assertion_failures=1
      printf 'k6 warm-up thresholds failed for %s at %s journeys/s; report retained.\n' "$candidate" "$rate" >&2
    fi

    if [[ "$phase" == prewarm ]]; then continue; fi

    for ((iteration = 1; iteration <= iterations; iteration++)); do
      run_id="${candidate}_${rate}journeys_s_r${iteration}_${RUN_ID_BASE}"
      start_epoch="$(date +%s)"
      run_k6 measure "$rate" "$run_id" "$candidate_root/logs/$run_id.log" "$candidate"
      sample_local_resources "$APP_PID" "$K6_PID" \
        "$candidate_root/resource-usage-${rate}jps-r${iteration}.csv" \
        "$candidate_root/database-activity-${rate}jps-r${iteration}.csv"
      run_status=0
      wait "$K6_PID" || run_status=$?
      K6_PID=""
      stop_sampler
      end_epoch="$(date +%s)"
      hold_start_epoch=$((end_epoch - hold_seconds))
      (( hold_start_epoch >= start_epoch )) || hold_start_epoch="$start_epoch"
      printf '%s\tmeasure\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
        "$candidate" "$rate" "$iteration" "$run_id" "$start_epoch" "$end_epoch" \
        "$hold_start_epoch" "$end_epoch" "$run_status" >> "$RUN_ROOT/runs.tsv"
      if [[ ! -s "$RUN_ROOT/$run_id/summary.json" ]]; then
        printf '%s\tk6-report\tmissing\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
        printf 'k6 produced no summary for %s; inspect %s.\n' "$run_id" "$candidate_root/logs/$run_id.log" >&2
        candidate_assertion_failures=1
      elif (( run_status != 0 )); then
        candidate_assertion_failures=1
        printf 'k6 thresholds failed for %s; report retained and later repetitions will continue.\n' "$run_id" >&2
      fi
    done
  done

  stop_candidate
  if (( candidate_assertion_failures )); then
    sweep_failures=1
    printf '%s\trun\tthresholds_failed\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
  else
    printf '%s\trun\tcompleted\n' "$candidate" >> "$RUN_ROOT/candidate-status.tsv"
  fi
done

printf '\nLocal benchmark sweep finished. Results: %s\n' "$RUN_ROOT"
printf 'The existing PostgreSQL 19 cluster remains running at %s. No Compose or candidate runtime image was started.\n' "$pg_data_directory"
if (( sweep_failures )); then
  printf 'One or more candidates failed a required stage or threshold; inspect candidate-status.tsv.\n' >&2
  exit 1
fi

