---
name: code-quality
description: Review and refactor this Spring Boot JVM/Native and Go Todo API for maintainability, idiomatic framework use, redundant work, and equivalent behavior. Use for code-quality reviews and refactors; do not expand a narrow fix into an unrelated cleanup.
---

# Code Quality

## Scope and purpose

Improve the existing application with the smallest changes that make its behavior, maintenance, or safety demonstrably better. Preserve the shared API and database contract unless the user asks to change it.

## Workflow

1. Inspect the relevant source, current tests, and project instructions. Identify concrete duplication, unnecessary branches, stale compatibility paths, oversized responsibilities, unsafe assumptions, and avoidable work.
2. Prioritize correctness, security, and behavior regressions, then maintainability and measurable performance concerns. Trace each questionable branch to its callers before removing it.
3. Prefer existing Spring Boot/Security/Data/Jakarta Validation, Fiber/Huma, GORM, and Go standard-library capabilities. Check Context7 or official documentation for unsettled behavior; a framework default is not automatically equivalent to the project's contract.
4. Apply DRY, KISS, YAGNI, and SOLID pragmatically. Separate responsibilities when it reduces navigation and coupling; avoid speculative interfaces, wrappers, fallback behavior, constants for unrelated values, and one-off configuration knobs.
5. Keep Java and Go idiomatic, with clear names and equivalent user-visible behavior where required. Preserve JWT verification, password input limits, role checks, per-user ownership, the documented PATCH semantics, auditing, and RFC 9457 extension fields.
6. Test affected behavior and report actual changes, results, and meaningful differences. Use disposable data for write tests. Do not run benchmarks without an explicit request and do not infer throughput gains from source code alone.

Make small reviewable changes. When current behavior is not covered and a refactor could alter it, add a focused characterization test first. Separate a confirmed bug fix from a behavior-preserving refactor in the explanation. Identify duplicated knowledge rather than merging coincidentally similar syntax. Use guard clauses where they clarify flow; a necessary condition is not a smell merely because it is an `if`.

## Engineering principles

### Language versions and tooling

- Read the configured Java release and Go module version before suggesting a feature; prefer stable, supported features when they make the code clearer. Do not enable preview APIs, add dependencies, or change versions merely to modernize syntax. Java 25 offers final features alongside preview features; check their status and framework/native-image compatibility.
- In Go, use `for range count` for a simple invariant count when the index and final loop variable are not needed, and `for i := range count` when the index is needed. Check bounds, evaluation frequency, integer types, scope, control flow, and mutation before replacing a three-clause loop; `range` evaluates its bound once. For Go 1.22+ modules, loop variables declared by the loop are per iteration, but assignments to existing variables are different. Never change escaping or closure semantics by assumption.
- Prefer modern standard-library helpers, typed errors, and Java records or pattern matching where they clarify intent and preserve error, null, serialization, mutability, ordering, and collection behavior. Do not replace JPA entities with records or automatically convert loops to streams; use the form that best expresses the operation and is compatible with the frameworks.
- Use configured formatters and static analysis as review aids. `go fix -diff ./...` previews Go modernization suggestions without modifying files; inspect each change, including comments and side effects, and do not run bulk fixes blindly. After justified changes, run focused checks and the project's relevant test suites. Do not run benchmarks without explicit authorization.
- Judge performance using resource and algorithmic effects such as database round trips, allocation, contention, and bounded work. Do not claim speedups from new syntax or branch count; preserve security, error handling, and observable behavior even when a shorter form exists.

### Naming and source files

- Name Go packages with short, descriptive lowercase names matching their directories. Keep the existing singular layer packages. Avoid repeating the package name in exported identifiers: prefer `service.Application` and `service.New` over `service.Service` and `service.NewService` when the meaning stays clear.
- In Go layer packages, name domain-specific files after their subject: `service/todo.go`, `service/authentication.go`, `repository/todo.go`, and `entity/user.go`. The directory already conveys the layer; add a role or implementation suffix only when needed to distinguish files, such as `todo_postgres.go` and `todo_memory.go`. Shared wiring or a multi-domain implementation may use `service.go`, `server.go`, or `postgres.go` when the name describes its contents. Use lowercase and underscores between words when helpful. Split or rename files when that improves navigation, not solely for symmetry or one-type-per-file. Name test files with `_test.go`; reserve platform suffixes such as `_linux.go` for Go build selection.
- Use Go MixedCaps for identifiers, preserving common initialisms such as `ID`, `URL`, `HTTP`, and `API`; use descriptive names in proportion to scope. Keep request and response type names aligned with their API roles, such as `CreateTodoRequest` and `TodoResponse`.
- In Java, use lowercase package names and UpperCamelCase types with matching source filenames. Name Spring types for their responsibility and layer (`TodoController`, `TodoService`, `TodoRepository`, `SecurityConfig`); use lowerCamelCase for methods and fields, and UPPER_SNAKE_CASE for constants. Prefer meaningful names over unnecessary suffixes or abbreviations. Test class names end in `Test`.
- Treat these as project conventions informed by the language guides, not as a claim that the ecosystem mandates a single filename or layered architecture. Rename only when it improves navigation or corrects a misleading name, and update references together.

### Design principles

- **Single responsibility:** Keep HTTP routing and error translation, use-case orchestration, and persistence in their respective layers; split a large file when the boundaries become clearer.
- **Open/closed:** Extend the existing error catalog, validation rules, or configuration at their owning location. Do not add plugin systems for hypothetical requirements.
- **Liskov substitution:** Implementations and test doubles must honor their interface contracts, including errors, cancellation, nullability, ownership, and transaction behavior.
- **Interface segregation:** Keep Go interfaces focused on what their consumer actually needs. Introduce or split an interface when that makes a real dependency clearer, not merely to increase interface count.
- **Dependency inversion:** Services depend on focused abstractions when multiple implementations or test isolation warrant them; wire concrete adapters at application boundaries. Avoid extra layers that merely forward calls.

### Review checklist

- **Correctness:** Trace ordinary, empty, invalid, and failure paths; verify transaction boundaries and error propagation. Check zero values, pointer/null distinctions, input normalization, pagination counts, and ordering rather than assuming two frameworks behave identically.
- **Security:** Check every persistence operation for explicit owner scoping, including zero-valued identifiers. GORM struct conditions omit zero values unless fields are explicitly selected; do not remove tenant predicates or parameterization. Preserve role enforcement, token verification, secret handling, and safe failure messages.
- **Performance and resources:** Look for N+1 queries, redundant database round trips, unbounded reads, unnecessary serialization, repeated transformations, missing cancellation, and unclosed resources. Identify the hot path; verify performance claims with a user-authorized measurement rather than counting `if` statements.
- **Concurrency and data:** Review connection pool use, transaction isolation, sequence allocation, audit hooks, shared mutable state, and cancellation. Do not change a stateful operation merely because a shorter version compiles.
- **Errors and observability:** Preserve causes and actionable server logs without exposing secrets. Keep client error codes, statuses, timestamps, validation messages, bearer challenges, and metrics stable. Distinguish necessary boundary checks from stale fallback logic.
- **Tests and docs:** Favor tests of observable behavior and edge cases over tests that duplicate implementation. Check Spring and Go separately, then compare affected HTTP or database behavior when cross-runtime parity matters. Document real tradeoffs, not speculative guarantees.
- **Dependencies and configuration:** Use existing supported libraries and typed configuration before adding packages or custom infrastructure. Expose an operational setting when it has a real use; do not make every literal configurable. Keep framework/runtime defaults explicit only when the project relies on them.

## Project standards

These are conventions for this project's existing services and shared contract. Apply them to new and changed code; update both implementations and their documentation when an authorized contract change requires it. Framework internals and undocumented edge cases need not be identical. The runtime code and generated OpenAPI remain the evidence for actual behavior.

### Cross-cutting checks

- Spring JVM and Native use the same sources. Keep `@ConfigurationProperties`, validation, JPA auditing, Specifications, MapStruct, Lombok, security handlers, and generated Springdoc only where they serve the current behavior. Changes involving AOT, reflection, serialization, resource inclusion, or runtime configuration binding need a Native build or smoke check; JVM success alone does not establish Native behavior.
- Jackson's scalar-coercion flag does not cover conversion *to* `String`; retain or replace textual coercion configuration only after checking actual JSON type handling in both applications.
- Go uses Fiber, Huma, and GORM. Preserve request context for audit and cancellation; use standard errors and wrap causes. Keep Huma/Fiber error adaptation only where the documented `code`, `timestamp`, `violations`, media type, or security response requires it.
- The PostgreSQL schema, indexes, BCrypt cost, JWT settings, and k6 workload are shared. Preserve the UUID user ID, sequence-backed todo ID, and ownership constraints.
- Do not refactor generated output, `.env`, retained results, LGTM state, or unrelated files. Do not leave temporary integration-test harnesses or artifacts in the repository; keep focused integration tests when they provide durable coverage and fit the project test setup.
- Review OpenAPI and docs when contract-facing behavior changes. Avoid repeated API-description metadata when the framework can generate the same useful result.

### Architecture and naming

- Keep Spring JVM and Native on the same source tree. Use the existing singular layer packages: controllers handle HTTP, services implement use cases, repositories own persistence, and DTOs describe typed API input and output.
- Use `AuthenticationController` and `AuthenticationService` for Spring authentication; use descriptive subject-based filenames such as `authentication.go` and `todo.go` within Go's layer packages. Do not add an interface solely to relocate documentation.
- Prefer the framework's typed validation, data access, security and telemetry facilities. Introduce custom logic only for a concrete contract need; preserve ownership, authentication and data checks when removing duplication.

### HTTP and JSON

- Use camelCase for application JSON properties; retain protocol-defined names where required. Do not expose absent optional null values; retain meaningful values such as `false` and `0`.
- Ignore unrecognized JSON request properties in both applications; continue validating known properties and required fields.
- Return `201 Created` with a `Location` header for a new todo and `204 No Content` for a successful delete.
- PUT replaces the editable todo fields and requires both `title` and `completed`. PATCH accepts `application/json`; omitted or null fields stay unchanged, explicit `false` is applied, and an empty update is invalid. Do not describe this behavior as JSON Merge Patch.
- Do not add a custom general request-size limit solely to make the runtimes match. Fiber and Huma use their respective defaults; Spring has no project-defined general JSON body limit. If file upload is introduced, define and test the file and multipart request limits as part of that feature; the current API has no upload endpoint.

### OpenAPI

- Generate the contract from the application using Springdoc and Huma. Treat the generated document as the published API contract; compare it and the HTTP behavior when contract-facing code changes. The Alfresco API Explorer is a useful presentation reference for operation summaries, descriptions, schemas and status-specific responses, but its checked-in definitions use Swagger 2.0; keep this project on the OpenAPI version generated by its frameworks.
- Group related operations with clear tags. Give every operation a stable, unique, descriptive `operationId`. Use a short action-oriented summary such as “List todos” or “Create a todo”; use the description to explain client-visible behavior without repeating the summary, including ownership, ordering, defaults, role requirements, token rotation and partial-update semantics.
- Name request and response schemas for their role, such as `CreateTodoRequest` and `TodoResponse`. Describe fields with accurate JSON names, types and formats, requiredness, nullability, defaults, constraints and representative examples. Keep the schema consistent with actual validation and serialization; distinguish omitted, null, `false` and zero where they behave differently.
- Document successful responses and relevant operation-specific errors with accurate status codes, media types, schemas and headers. Explain error conditions in terms useful to clients. Reuse shared Problem Details schemas, examples and `components/responses` where useful. Add the shared `default` Problem response centrally to operations, preserve explicit defaults, and present `default` last. A `default` response covers undocumented status codes; it is not a guarantee that intermediaries return Problem Details.
- Keep operation IDs, tags, constraints, response codes, examples and authentication requirements aligned across services. Do not require byte-identical generated documents or identical schema names when framework-native representations differ.

### Pagination and ordering

- Todo and admin user lists accept zero-based `page` 0–999 and `size` 1–100; defaults are 0 and 20. Return the `content` and `page` envelope with size, number, total elements and total pages.
- Keep todo results scoped to the authenticated owner and ordered by `createdAt` descending, then `id` descending. Admin users are ordered by ID. Document `completed` using `true` or `false`; omitting it or leaving it empty includes both states. Keep framework-native parsing behavior without extra validation solely to restrict alternate spellings.

### Timestamps and auditing

- Represent API timestamps in UTC using RFC 3339 `date-time` strings; use Java `Instant`, Go `time.Time` in UTC and PostgreSQL `TIMESTAMPTZ`. Do not truncate timestamp precision merely for cosmetic consistency.
- User and todo audit fields include creation and update times and actors. Spring uses JPA auditing and Go uses its GORM audit hooks with request context; non-request work uses the configured system actor. Initial DDL describes the final schema and does not manage application audit timestamps.

### Validation and errors

- Use typed request models and framework validation. Preserve current field rules, including todo titles up to 200 Unicode code points without trimming, usernames up to 64 code points, and the login password's 64 UTF-16 code-unit and 72 UTF-8 byte limits. Preserve the BCrypt byte guard; do not impose a password-creation policy on login.
- Use RFC 9457 `application/problem+json`: `type` is `about:blank` for current HTTP-status problems; include `title`, `status`, `detail`, UPPER_SNAKE_CASE `code` and a UTC `timestamp` extension. Do not invent undocumented problem-type URLs. Malformed or missing JSON is 400; well-formed invalid input is 422 with field `violations` when available.
- Field violations contain `field`, `code` and `message`; stable field codes are `REQUIRED`, `EMPTY` and `INVALID_VALUE`. Do not expose rejected secrets, stack traces or internal message keys. Preserve framework-specific error handling only where needed for this contract, and keep bearer challenge headers.

### Localization

- Resolve English and Turkish messages through the existing catalogs and `Accept-Language`; English is the fallback. Localized error responses vary on `Accept-Language`. Keep validation and error messages consistent across implementations without assuming their framework-native parsing is byte-identical. Update both catalogs and examples with new messages; verify missing, unsupported, regional and weighted language headers when changing locale handling.

### Authentication and authorization

- Use BCrypt cost 10 for passwords, JWT bearer authentication and the configured issuer, signing secret and lifetimes. Token responses use `Cache-Control: no-store`. The admin user endpoint requires `ROLE_ADMIN`; todo reads and writes must enforce ownership.
- Issued access tokens include `nbf` set to the same instant as `iat`. Validate `nbf` when present using the security framework; do not require it on previously issued tokens.
- Require a hyphenated UUID subject when authenticating bearer tokens, before authorization, in both implementations. UUID hex digits may use either case.
- Allow 60 seconds of clock skew when validating access-token `exp` and `nbf` in both services. This can extend acceptance beyond `exp`; refresh-token expiry is not affected.
- Refresh tokens are opaque random values; store only SHA-256 digests, enforce expiry, rotate on use and revoke on logout. Existing access tokens remain valid until expiry after logout. Never log credentials or bearer and refresh tokens; real environments must supply their own JWT secret.

### Persistence and data integrity

- Use the shared PostgreSQL schema and ORM-backed persistence. User IDs are UUIDs; todo IDs use the shared sequence with the configured allocation strategy. Keep owner predicates, indexes and schema changes consistent across both implementations; do not reset user data without authorization.

### Observability

- Send metrics, traces and logs over OTLP/HTTP to the configured Collector using the existing framework instrumentation; do not introduce a second application metrics export path without a concrete requirement. Preserve request context and exporter shutdown.

### Verification and testing

- Use framework defaults for Spring transaction and Go database operation timeouts; propagate the incoming Go context. Spring has a 10-second timeout per shutdown phase; Go gives HTTP graceful shutdown 10 seconds. Verify slow queries and in-flight requests when changing these settings.
- Verify affected Spring and Go behavior, generated OpenAPI, persistence and security edge cases as appropriate, using disposable data for write-path tests. Preserve `.env`, existing benchmark results and observability data. Run k6 or replace results only when the user requests a benchmark; do not claim performance gains from code shape alone. Keep health/readiness checks outside measured k6 journeys.

## Review output

- Put confirmed correctness, security, and behavior findings first. For each finding, include the file and line, the evidence, the impact, and the smallest useful action.
- Separate confirmed defects from optional maintainability suggestions; omit generic style nits that do not improve this project.
- State which checks actually ran and any important limits. If the review found no actionable issues, say so directly.

## References

- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and [Google's Go style guide](https://google.github.io/styleguide/go/guide.html) for idiomatic names, interfaces, errors, and simplicity.
- [Go package layout](https://go.dev/doc/modules/layout), [Google's Go file guidance](https://google.github.io/styleguide/go/best-practices#file-size), and [Google Java naming](https://google.github.io/styleguide/javaguide.html#s5-naming) for source organization and naming.
- [Go 1.22 loop changes](https://go.dev/doc/go1.22), [Go modernization analyzers](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/modernize), and [JDK 25 features](https://openjdk.org/projects/jdk/25/) for version-aware modernization and its limits.
- [Google's code-review standard](https://google.github.io/eng-practices/review/reviewer/standard.html) for improving code health without requiring perfection.
- [Spring Data JPA Specifications](https://docs.spring.io/spring-data/jpa/reference/jpa/specifications.html) and [GORM queries](https://gorm.io/docs/query.html) for persistence behavior; check version-specific details in Context7 when needed.
- [Fowler-style refactoring skill](https://github.com/dan-the-dev/xp-developer-skills/blob/main/skills/refactoring/SKILL.md) and [refactoring decision guidance](https://github.com/smallnest/goal-workflow/blob/main/skills/refactor/SKILL.md) for small behavior-preserving steps and evidence-based choices. Adapt their ideas to this project; do not inherit unrelated commit, tooling, or style mandates.
