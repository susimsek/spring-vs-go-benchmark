# Spring Boot ToDo service

The JVM and GraalVM Native Image variants use the same Spring source and the same PostgreSQL schema from `infra/postgres/init/`. The measured login and todo paths use Spring Data JPA with Hibernate; the database remains PostgreSQL.

Spring uses `new BCryptPasswordEncoder()`, Spring Security strength 10, with the shared cost-10 PostgreSQL fixture. Health/readiness comes from Actuator, and Micrometer exports metrics over OTLP; the former custom operational controller and request/database metric classes are removed.

Both Spring variants enable Spring Boot virtual threads on Java 25, including Tomcat's request executor; `spring.main.keep-alive` follows Boot's guidance for applications with virtual-thread scheduling. Go uses goroutines and its own runtime scheduler, not Java virtual threads. These concurrency models are not interchangeable, and enabling virtual threads alone does not establish a performance improvement. Spring's Tomcat thread-pool sizing properties do not apply to virtual-thread request execution. GraalVM supports Java virtual threads in Native Image; the application must be rebuilt with its virtual-thread configuration for the native variant. See [Spring Boot virtual threads](https://docs.spring.io/spring-boot/reference/features/spring-application.html#features.spring-application.virtual-threads) and [GraalVM for JDK 21](https://blogs.oracle.com/graal/oracle-graalvm-for-jdk-21).

## Package structure

The application keeps singular, layer-oriented packages under `io.github.susimsek.todo`: `config`, `controller`, `dto`, `entity`, `exception`, `mapper`, `repository`, `security`, and `service`. `TodoApplication` stays in the root package so Spring's default component and entity scans cover the layers. Spring Boot does not mandate a package layout; this small layer-first layout is the shared comparison structure. The list endpoint uses Spring Data's `Page`/`Pageable`, a typed DTO projection, and the stable Spring Data `PagedModel` representation.


## Versions and sources

`pom.xml` pins Spring Boot 4.2.0 and Java 25. Local builds use SDKMAN GraalVM Community 25.6.5.1 (Java 25.0.5.1) from `.sdkmanrc` and Maven 3.9.12. The deferred JVM container runtime uses Eclipse Temurin 25 JRE. Spring announced Boot 4.2.0 GA on November 19, 2026: [Spring Boot 4.2.0 available now](https://spring.io/blog/2026/11/19/spring-boot-4-2-0-available-now/).

Maven resolves these application dependencies from the Spring Boot 4.2.0 dependency management unless stated otherwise:

| Component | Resolved version |
| --- | ---: |
| Spring Data JPA | 4.2.0 |
| Spring Security | 7.2.0 |
| Hibernate ORM | 7.4.15.Final (Spring Boot managed) |
| HikariCP | 7.1.0 |
| Spring Boot OpenTelemetry starter | 4.2.0 |
| PostgreSQL JDBC | 42.7.14 |
| Springdoc OpenAPI WebMVC UI | 3.2.1 |
| GraalVM Native Build Tools Maven plugin | 1.1.18 |
| Project Lombok | 1.18.48 (provided; annotation processor) |
| MapStruct | 1.6.3 (compile-time mapper generator) |

The Boot BOM manages Hibernate 7.4.15.Final, including the version used by the enhancement plugin. The JVM jar and macOS/arm64 Native Image were previously built with Hibernate 7.4.18.Final; the Native Image has not been rebuilt or verified since switching to the Boot-managed version. A separate Linux/Podman container build previously exceeded the VM's 3.08 GiB memory limit and has not been retried; Linux image startup remains unverified.

Context7 lookups:

- `/hibernate/hibernate-orm`, requested 7.4.18.Final; Context7 served the closest indexed 7.4.13 docs. The [Hibernate persistence documentation](https://github.com/hibernate/hibernate-orm/blob/7.4.13/documentation/src/main/asciidoc/introduction/Entities.adoc) and [generated attributes guide](https://github.com/hibernate/hibernate-orm/blob/7.4.13/documentation/src/main/asciidoc/introduction/Advanced.adoc) informed entity mappings, transactions, and generated-column behavior.
- The same Hibernate lookup verified `pooled-lo` sequence semantics: with `allocationSize=50`, each sequence block starts at its database value and the DDL increment must also be 50. See the [Hibernate identifier optimizer guide](https://github.com/hibernate/hibernate-orm/blob/7.4.13/documentation/src/main/asciidoc/userguide/chapters/domain/identifiers.adoc).
- The optimizer is explicitly selected with `hibernate.id.optimizer.pooled.preferred=pooled-lo`; Hibernate lists this configuration key as `PREFERRED_POOLED_OPTIMIZER` in its [7.4 MappingSettings API](https://docs.hibernate.org/orm/7.4/javadocs/org/hibernate/cfg/MappingSettings.html).
- `/spring-projects/spring-data-jpa`; Context7 served the current indexed documentation. The [transactionality guide](https://github.com/spring-projects/spring-data-jpa/blob/main/src/main/antora/modules/ROOT/pages/jpa/transactions.adoc) and [entity persistence guide](https://github.com/spring-projects/spring-data-jpa/blob/main/src/main/antora/modules/ROOT/pages/jpa/entity-persistence.adoc) informed repository and transaction use.
- The official [Spring Data JPA Specifications guide](https://github.com/spring-projects/spring-data-jpa/blob/main/src/main/antora/modules/ROOT/pages/jpa/specifications.adoc) demonstrates fluent query projections with `.as(ResponseType.class).page(pageable)`, which this list query uses.
- `/micrometer-metrics/micrometer`; requested 1.16.0 and served the closest indexed 1.17.2 docs. Its [histogram guide](https://github.com/micrometer-metrics/micrometer/blob/v1.17.2/docs/modules/ROOT/pages/concepts/histogram-quantiles.adoc) explains histogram bucket configuration. Spring and Fiber expose their own built-in request metric names/labels; k6 provides the primary cross-candidate latency comparison.
- `/projectlombok/lombok`; Context7 confirmed Lombok must be explicitly added to `maven-compiler-plugin`'s annotation processor paths on JDK 23 and later. Its [constructor guide](https://projectlombok.org/features/constructor) documents `@RequiredArgsConstructor` for final dependency fields; the official [Maven setup guide](https://projectlombok.org/setup/maven) documents the `provided` scope and processor configuration; the [changelog](https://projectlombok.org/changelog) records JDK 25 support and version 1.18.48.
- `/mapstruct/mapstruct`; Context7 checked the official [MapStruct repository and reference material](https://github.com/mapstruct/mapstruct). MapStruct generates the entity-to-response and PATCH update mapper at compile time; `NullValuePropertyMappingStrategy.IGNORE` preserves the API rule that omitted or null PATCH values are ignored. Target response fields are checked at compile time so adding a field cannot silently leave it unmapped.
- `/spring-projects/spring-framework`; Context7 checked the official [MVC validation documentation](https://github.com/spring-projects/spring-framework/blob/main/framework-docs/modules/ROOT/pages/web/webmvc/mvc-controller/ann-validation.adoc), which covers both request DTO and method-parameter validation exceptions handled by Spring MVC.
- `/spring-projects/spring-boot`; Context7 checked Boot's official [MVC validation auto-configuration](https://github.com/spring-projects/spring-boot/blob/main/module/spring-boot-webmvc/src/main/java/org/springframework/boot/webmvc/autoconfigure/WebMvcAutoConfiguration.java) and [ProblemDetail Jackson integration](https://github.com/spring-projects/spring-boot/blob/main/module/spring-boot-jackson/src/main/java/org/springframework/boot/jackson/autoconfigure/JacksonAutoConfiguration.java).
- Spring's [Native Image Maven guide](https://docs.spring.io/spring-boot/how-to/native-image/developing-your-first-application.html) documents the parent-provided `native` profile and AOT setup.
- `/springdoc/springdoc-openapi`, requested 3.2.0; Context7 served the closest indexed 3.2.1 docs, which document the Boot 4 WebMVC UI starter and `/v3/api-docs.yaml`. The official [3.2.1 release](https://github.com/springdoc/springdoc-openapi/releases/tag/v3.2.1) targets Spring Boot 4.2.x, while 3.2.0 targets Boot 4.1.x, so the POM pins 3.2.1 for Boot 4.2.0.

## Query shape

Login uses Spring Security's `DaoAuthenticationProvider` with a database-backed `UserDetailsService`, making one username lookup. The provider also performs a dummy BCrypt check when the user does not exist. Todo listing composes an owner predicate with an optional completion filter using Spring Data JPA `Specification`, then uses its fluent query API to project directly to `Page<TodoResponse>`. `PageRequest` supplies a stable `createdAt DESC, id DESC` order; the controller wraps the page in Spring Data's `PagedModel`, which emits the shared `{content, page}` JSON shape. This avoids loading todo entities for list results and avoids a stream-based response conversion. Successful endpoints return DTOs directly; `@ResponseStatus` supplies the create and delete status codes without building a response wrapper. Login response fields use camelCase, including `tokenType`, `accessToken`, and `expiresIn` JSON fields.

Creation persists one entity using the shared PostgreSQL sequence with pooled allocation size 50. Reads require both todo ID and owner ID. `TodoMapper` is a MapStruct-generated compile-time mapper used for create/get/PATCH responses and partial updates; PATCH mapping ignores null properties to preserve omitted or null fields. The mapper's response mapping fails compilation if a response field is left unmapped. PATCH loads the owned entity, applies only supplied values, then flushes the managed update. Spring Data JPA auditing supplies the response timestamp without a third refresh query. Delete uses one owner-scoped JPQL delete and returns 404 when no row was affected.

User IDs are application-generated UUIDs. Hibernate's explicit `pooled-lo` optimizer uses `todo_id_seq` for todo IDs; the shared DDL declares its `INCREMENT BY 50`, and the seed reset resets it before reseeding. `open-in-view` is disabled; the API maps entities to response records inside its service methods.

Lombok 1.18.48 is a `provided` dependency and a dedicated Maven annotation processor. The Maven compiler uses it only at compile time; Spring Boot repackaging excludes it from the application archive. Class-level `@Getter` and `@Setter` remove entity boilerplate.

## Build and run locally on macOS

Use JDK 25 and Maven 3.9.12. Start PostgreSQL separately and initialize it with `infra/postgres/init/001_schema.sql` and `infra/postgres/init/002_seed.sql`. Spring defaults to `jdbc:postgresql://localhost:5432/todo_benchmark`, database user `benchmark`, and password `benchmark-only`; set `DATABASE_URL`, `DATABASE_USER`, and `DATABASE_PASSWORD` if your local database differs.

Run these commands from the project root:

```sh
mvn -B -ntp -DskipTests -f apps/spring/pom.xml clean package
java -jar apps/spring/target/todo-api.jar
```

The service listens on port 8080 by default. Set `PORT` before the Java command to use another port.

## Docker image (deferred)

Container and CI packaging is deferred while the application is run directly on macOS. The local Mac runner stages its artifact at `dist/local/spring-jvm/app.jar`. `apps/spring/Dockerfile.jvm` remains runtime-only and expects the Linux jar at `dist/linux/spring-jvm/app.jar` in the project-root build context; later Linux packaging must stage the artifact there before building the image.

For the GraalVM Native Image path, use `mvn -Pnative native:compile`. GraalVM Community uses Serial GC by default.

Springdoc generates JSON at `/v3/api-docs`, YAML at `/v3/api-docs.yaml`, and Swagger UI at `/swagger-ui.html`. These routes are public in Spring Security; the ToDo operations use the `bearerAuth` JWT scheme. The generated document describes the business API only; Actuator operations are kept outside OpenAPI. Error responses follow RFC 9457 with `type: about:blank` and an HTTP status phrase in `title`. Catalog-backed application errors include an English UPPER_SNAKE_CASE `code`; framework-native MVC errors may omit it. Well-formed requests with invalid fields return 422 (`Unprocessable Content`); malformed JSON returns 400. The required UTC `timestamp` and optional `violations` array (`field` and English `message`) are API extensions; `instance` is omitted until the API has a unique occurrence identifier. Actuator exposes `/actuator/health`, `/actuator/health/liveness`, `/actuator/health/readiness` on the main server port; metrics are exported to the Collector using OTLP. The readiness probe includes the built-in `readinessState` and `db` contributors, while liveness does not check PostgreSQL. See the official [Spring Boot health and probe documentation](https://docs.spring.io/spring-boot/4.2/reference/actuator/endpoints.html) and [metrics documentation](https://docs.spring.io/spring-boot/4.2/reference/actuator/metrics.html). These code declarations are this implementation's OpenAPI source; there is no checked-in contract YAML.

JWT lifetime is configured with `JWT_TTL_SECONDS` (default: 1800 seconds). Set `JWT_SECRET` to a shared signing secret of at least 32 UTF-8 bytes. The explicit `local` Spring profile supplies a development-only fallback; the default configuration requires a secret.

`JWT_ISSUER` configures the token issuer and must match between services; it defaults to `todo-runtime-benchmark`.

### Code quality

`mvn verify` runs the Kitezh Checkstyle rules during validation, Spotless during compilation, and the test suite. Format Java sources with `mvn spotless:apply`. The Checkstyle configuration and suppressions are based on the Kitezh repository.

Login returns an access token and an opaque `refreshToken`. `POST /api/auth/refresh` accepts `{ "refreshToken": "..." }`, issues a new access token and replaces the refresh token. The previous refresh token can no longer be used. Each new refresh token expires after `REFRESH_TOKEN_TTL_SECONDS` (default 604800 seconds). PostgreSQL stores only its SHA-256 hash. Old tokens are not retained, so replaying one cannot automatically revoke its replacement; full replay detection requires additional token history or sender-constrained tokens.

Refresh-token cleanup runs at `REFRESH_TOKEN_CLEANUP_INTERVAL_SECONDS` (default 3600 seconds) and removes expired tokens.

`POST /api/auth/logout` accepts `{ "refreshToken": "..." }` and returns 204 for a well-formed token, including one already revoked or unknown. It removes the refresh token. Previously issued access tokens remain valid until expiry, with up to 60 seconds of clock skew tolerance; clients must discard both tokens on logout. A refresh request already in progress can complete concurrently with logout. Use TLS outside local development.

The initial PostgreSQL schema defines the current refresh-token table. Databases initialized with the previous token-family schema must be migrated or recreated before running this version.
