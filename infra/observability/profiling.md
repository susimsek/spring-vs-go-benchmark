# Diagnostic profiling

Grafana's Pyroscope data source points to the local Pyroscope service at `http://127.0.0.1:4040`. Metrics, logs and traces do not automatically provide profiles. Profiling is opt-in and intended for a separate diagnostic run: sampling has runtime cost, and different profilers and runtimes do not incur identical overhead. Keep it disabled when collecting the baseline benchmark results.

## Spring Boot on the JVM

Grafana's Java agent runs on macOS, including ARM64. Fetch the pinned agent once using Maven:

```sh
mvn dependency:get -Dartifact=io.pyroscope:agent:2.9.2
```

With the application environment configured as described in the [Spring README](../../apps/spring/README.md), start the JVM application with the agent:

```sh
PYROSCOPE_SERVER_ADDRESS=http://127.0.0.1:4040 \
PYROSCOPE_APPLICATION_NAME=todo-api-spring-jvm \
java -javaagent:"$HOME/.m2/repository/io/pyroscope/agent/2.9.2/agent-2.9.2.jar" \
  -jar apps/spring/target/todo-api.jar
```

## Go

With the application environment configured as described in the [Go README](../../apps/go/README.md), set `PYROSCOPE_SERVER_ADDRESS` to enable the official Go profiler. It collects CPU profiles only and uploads them to Pyroscope. The name is configurable using `PYROSCOPE_APPLICATION_NAME` and defaults to `todo-api-go`.

```sh
PYROSCOPE_SERVER_ADDRESS=http://127.0.0.1:4040 \
PYROSCOPE_APPLICATION_NAME=todo-api-go \
  dist/local/go/todo-api
```

Leave `PYROSCOPE_SERVER_ADDRESS` unset to disable it. `PPROF_ADDR` remains an independent, optional Go pprof listener; do not start a competing CPU profile via pprof while Pyroscope is recording.

In Grafana, open **Explore**, select the **Pyroscope** data source and choose the matching service and CPU profile type. Samples are uploaded periodically, so a newly started process may take time to appear. Profiles may expose implementation details; keep the services bound locally and handle profiles as diagnostic data.

## Spring Boot Native Image on macOS

The Java `-javaagent` option does not instrument the standalone Native Image executable. The native build enables JFR; start the executable through the profiling wrapper to upload a recording to Pyroscope when the process stops:

```sh
PYROSCOPE_SERVER_ADDRESS=http://127.0.0.1:4040 \
PYROSCOPE_APPLICATION_NAME=todo-api-spring-native-profile \
  scripts/profile-native.sh dist/local/spring-native/todo-api
```

Configure the normal application environment before starting it. The wrapper forwards termination signals, waits for the recording to close, and uploads it with Pyroscope's JFR ingest API. The upload happens on process exit, not continuously. It retains the restricted temporary JFR file if upload fails. JFR recordings may include environment variables and other sensitive runtime information; do not publish them. Profiling changes runtime cost, so keep it off for benchmark measurements.

Native JFR execution samples have been queried in Pyroscope, but event types and overhead are not equivalent to JVM or Go profiles. Grafana tracks a limitation for Native Image `jdk.OldObjectSample` events. Grafana Alloy's eBPF profiler requires Linux, so it is not a macOS substitute.

References: [Pyroscope supported platforms](https://grafana.com/docs/pyroscope/latest/configure-client/supported-platforms/), [Java agent](https://grafana.com/docs/pyroscope/latest/configure-client/language-sdks/java/), [Go SDK](https://github.com/grafana/pyroscope-go), [Native Image JFR](https://www.graalvm.org/jdk25.5/reference-manual/native-image/debugging-and-diagnostics/JFR/), and [Native Image JFR ingestion limitation](https://github.com/grafana/pyroscope/issues/4752).
