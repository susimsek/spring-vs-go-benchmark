# Go ToDo API

The Go candidate implements the shared PostgreSQL-backed ToDo API with Go 1.27.5, bcrypt cost 10, and HS256 bearer JWTs. Its HTTP runtime is Fiber v3.8.0 with the official Huma Fiber adapter, Huma v2.41.0. Huma registers the API operations on Fiber and generates OpenAPI 3.1 and the docs UI from the Go operation and type definitions. The measured API routes use the Fiber v3 adapter; the optional pprof listener is separate and disabled unless `PPROF_ADDR` is set.

The Go operation definitions and request/response types are the source for its API documentation. Huma generates OpenAPI 3.1 at `/openapi.yaml` and serves the docs UI at `/docs`; no checked-in OpenAPI YAML is used by the Go service. API errors use RFC 9457 `application/problem+json` with `type: about:blank`, the English HTTP status phrase, and an `APIErrorCode` in `UPPER_SNAKE_CASE`. Malformed JSON returns 400. Well-formed body, path, and query values that fail type conversion or validation return 422. Unsupported media type and unacceptable response format return 415 and 406. Error details and the optional `violations` array (`field` and `message`) are in English. `timestamp` is a UTC API extension, not an RFC 9457 standard member. The response omits `instance` because the route path does not uniquely identify an error occurrence.

Error codes map to statuses as follows: `BAD_REQUEST` 400, `UNAUTHORIZED` 401, `FORBIDDEN` 403, `NOT_FOUND` 404, `METHOD_NOT_ALLOWED` 405, `NOT_ACCEPTABLE` 406, `REQUEST_TIMEOUT` 408, `CONTENT_TOO_LARGE` 413, `UNSUPPORTED_MEDIA_TYPE` 415, `VALIDATION_ERROR` 422, `INTERNAL_ERROR` 500, and `SERVICE_UNAVAILABLE` 503.

## Package structure

The executable is wired in `cmd/todo-api`. The implementation is kept in singular, responsibility-based packages under `internal`: `config` loads environment settings, `controller` configures Fiber/Huma and handles HTTP, `dto` defines the typed Huma inputs and outputs, `entity` holds shared persistence/application records, `repository` owns GORM and PostgreSQL access, `security` issues and verifies JWTs, and `service` coordinates application use cases. The service depends on a small repository interface declared beside the use cases; the composition root supplies the PostgreSQL implementation.

## Local macOS build and run

Build and run a native macOS binary from this directory. It connects to PostgreSQL at the `DATABASE_URL` you provide:

```sh
mkdir -p ../../dist/local/go
CGO_ENABLED=0 go build -pgo=auto -trimpath -ldflags="-s -w" -o ../../dist/local/go/todo-api ./cmd/todo-api

export PORT=8080
export DATABASE_URL='postgres://<user>:<password>@127.0.0.1:5432/todo_benchmark?sslmode=disable'
export JWT_SECRET='<at-least-32-random-bytes>'
../../dist/local/go/todo-api
```

Replace the placeholders with your local PostgreSQL credentials and a local JWT secret; the application does not load `.env` files automatically. Verify liveness with `curl http://127.0.0.1:8080/livez`. The native macOS executable is for local development and is not the Linux runtime-image input.

Go uses `default.pgo` from this module when present and builds without a profile when it is absent. Keep a profile trained on the representative login and CRUD workload that k6 will exercise; do not substitute a tiny microbenchmark profile. The profile is a local build artifact and should not be committed. See the [Go PGO guide](https://go.dev/doc/pgo).

To train a profile, make a separate development build, enable the optional pprof listener with `PPROF_ADDR`, and capture CPU samples while the representative workload runs. For a local process listening on `127.0.0.1:6060`:

```sh
curl -o default.pgo 'http://127.0.0.1:6060/debug/pprof/profile?seconds=180'
```

Keep the profiling run separate from final measurements. Rebuild with `-pgo=auto` after collecting the profile. The normal API listener does not expose pprof unless `PPROF_ADDR` is configured.

For an unprofiled baseline, use `-pgo=off` in the local build command. The optimized local build uses `-pgo=auto` as shown above.

## Linux runtime image and CI packaging

[`Dockerfile`](Dockerfile) is runtime-only: it has no builder stage or Go toolchain and copies a prebuilt executable from `dist/linux/go/todo-api` into a `scratch` image. CI builds and publishes multi-architecture images. It builds `dist/linux/go/todo-api` with `GOOS=linux`, `CGO_ENABLED=0`, and a `GOARCH` matching the target Docker platform, then build with the project root as context and `apps/go/Dockerfile` as the Dockerfile. Do not use the macOS executable as the Linux image input.

## Configuration and service behavior

- `PORT`: HTTP listen port; defaults to 8080.
- `DATABASE_URL`: PostgreSQL connection URL.
- `DB_POOL_MIN_CONNS`: connections to prewarm before readiness; defaults to 4. Go's `database/sql` has no persistent minimum-idle setting.
- `DB_POOL_MAX_CONNS`: maximum open and idle PostgreSQL connections; defaults to 32.
- `JWT_SECRET`: shared local HS256 signing secret; must contain at least 32 bytes.
- `JWT_TTL_SECONDS`: token lifetime in seconds; defaults to 1800.
- `PPROF_ADDR`: optional profiling listener for a separate PGO training run; leave unset during benchmark measurements.

The local seed account password is `benchmark123`. Its cost-10 bcrypt hash is stored in PostgreSQL, never as plaintext. Login verifies the stored hash and issues the token used by protected CRUD routes. For an unknown user, it performs a bcrypt comparison against a fixed cost-10 dummy hash before returning the same authentication error; this reduces the timing difference between unknown users and wrong passwords. JWT validation pins HS256 and checks the issuer, expiration, and not-before time when present; request handling converts `sub` to a UUID.

The service implements login and todo list/create/get/replace/patch/delete against the shared PostgreSQL schema. Todo listing uses `page` and `size` query parameters and returns Spring Data's `content` plus `page` metadata shape. GORM owns the database access path. Huma documents the business API from Go operation and type definitions; Fiber health and metrics endpoints are outside the generated API docs. Huma's typed inputs preserve the shared unknown-field and null rules; the service enforces Unicode title length and the password byte limit. Todo titles are stored as supplied, including surrounding whitespace.

Fiber healthcheck provides JSON liveness at `/livez` and readiness at `/readyz`; readiness pings PostgreSQL with a one-second timeout. Fiber's OpenTelemetry middleware exports HTTP telemetry through the OTLP/HTTP SDK; the runtime instrumentation exports Go runtime metrics. Application logs use the OpenTelemetry Go slog bridge and remain on stderr.

## Shared local PostgreSQL

Use the project's single local PostgreSQL 19 instance for all three candidates. Start it once, reuse the same database sequentially, and reset/reseed its data before each candidate run so each service sees the same schema and initial rows. `DATABASE_URL` for a Go process running on macOS should point to the host-mapped PostgreSQL port, normally `127.0.0.1:5432`.

## PostgreSQL sequence allocation

User IDs are generated by the application as UUIDs. Todo IDs use the shared `todo_id_seq` default (`INCREMENT BY 50`, `CACHE 50`, `NO CYCLE`); the PostgreSQL GORM dialector adds `RETURNING "id"` so `Create` receives the generated key. Go does not reserve sequence blocks, so it can share the sequence with Hibernate's allocation size 50 without ID collisions. The SQL seed resets the todo sequence; the app does not auto-migrate.

## Toolchain and library sources

Versions were checked on 2026-12-30. The module requires Go 1.27.5, listed in the [official Go release history](https://go.dev/doc/devel/release). Direct versions are pinned in `go.mod`: Fiber v3.8.0 (including its healthcheck middleware), Fiber contrib Prometheus v0.1.7, Huma v2.41.0, Fiber JWT middleware v1.2.13, `golang-jwt/jwt/v5` v5.4.0, GORM v1.31.2, `gorm.io/driver/postgres` v1.6.3, and `golang.org/x/crypto` v0.61.0. Fiber v3.8.0 also updates its FastHTTP dependency to v1.83.0.

Context7 docs and the upstream sources were checked for the Fiber v3 handler adapter, Huma OpenAPI generation and error customization, and JWT middleware configuration. Links: [Fiber releases](https://github.com/gofiber/fiber/releases), [Huma](https://github.com/danielgtaylor/huma), [Huma Fiber adapter](https://pkg.go.dev/github.com/danielgtaylor/huma/v2/adapters/humafiber), [Fiber JWT middleware](https://github.com/gofiber/contrib/blob/main/v3/jwt/README.md), [golang-jwt](https://github.com/golang-jwt/jwt), [GORM prepared statements](https://gorm.io/docs/session.html), [GORM transactions](https://gorm.io/docs/transactions.html), [GORM create/default values](https://gorm.io/docs/create.html), [GORM updates](https://gorm.io/docs/update.html), [GORM database/sql pool access](https://gorm.io/docs/generic_interface.html), [GORM PostgreSQL setup](https://gorm.io/docs/connecting_to_the_database.html), and [bcrypt package docs](https://pkg.go.dev/golang.org/x/crypto/bcrypt).

GORM uses its default statement and write-transaction settings and uses `db.DB()` for pool settings. The PostgreSQL driver uses its default pgx prepared-statement cache. Startup disables GORM's automatic ping so that the application can check and prewarm connections with its startup context.

The bcrypt package accepts the shared PostgreSQL `$2a$10$` seed hash. The Go auth test verifies that `benchmark123` matches the shared seed hash and that its cost is 10.

Fiber uses the official [healthcheck middleware](https://docs.gofiber.io/middleware/healthcheck/) and [OpenTelemetry middleware](https://github.com/gofiber/contrib/tree/main/v3/otel).

`JWT_ISSUER` configures the token issuer and must match between services; it defaults to `todo-runtime-benchmark`.

### Code quality

Install the pinned lint tool with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` using the project's Go toolchain. Run `golangci-lint run ./...` and `go test ./...` from this directory. The lint configuration includes standard checks, `modernize`, `bodyclose`, `errorlint`, `gosec`, `nolintlint`, `rowserrcheck`, `sqlclosecheck`, and `gofmt`; run `golangci-lint fmt` to format code.

Login returns an access token and an opaque `refreshToken`. `POST /api/auth/refresh` accepts `{ "refreshToken": "..." }`, issues a new access token and replaces the refresh token. The previous refresh token can no longer be used. Each new refresh token expires after `REFRESH_TOKEN_TTL_SECONDS` (default 604800 seconds). PostgreSQL stores only its SHA-256 hash. Old tokens are not retained, so replaying one cannot automatically revoke its replacement; full replay detection requires additional token history or sender-constrained tokens.

Refresh-token cleanup runs at `REFRESH_TOKEN_CLEANUP_INTERVAL_SECONDS` (default 3600 seconds) and removes expired tokens.

`POST /api/auth/logout` accepts `{ "refreshToken": "..." }` and returns 204 for a well-formed token, including one already revoked or unknown. It removes the refresh token. Previously issued access tokens remain valid until expiry, with up to 60 seconds of clock skew tolerance; clients must discard both tokens on logout. A refresh request already in progress can complete concurrently with logout. Use TLS outside local development.

The initial PostgreSQL schema defines the current refresh-token table. Databases initialized with the previous token-family schema must be migrated or recreated before running this version.
