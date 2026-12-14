# Spring vs Go Benchmark Helm chart

Deploy one candidate per release: `spring-jvm`, `spring-native`, or `go`. The chart uses the published multi-architecture images. PostgreSQL and an OTLP/HTTP collector must already be reachable from the cluster.

## Prerequisites

- Kubernetes 1.24+ and Helm 3
- A PostgreSQL database initialized with the project's schema in `infra/postgres/init/001_schema.sql`. For the optional k6 workload, also load the benchmark fixtures in `002_seed.sql` into a **disposable benchmark database**. The seed script truncates existing application tables. These scripts are not run by the chart.
- A Kubernetes Secret with the following keys (the default Secret name is `todo-benchmark-secrets`):
  - `spring-database-url`: JDBC URL, for example `jdbc:postgresql://postgresql:5432/todo_benchmark`.
  - `database-user` and `database-password`: PostgreSQL credentials used by Spring.
  - `go-database-url`: PostgreSQL connection URL including credentials for Go. Percent-encode special characters in URL credentials.
  - `jwt-secret`: the shared signing secret, at least 32 UTF-8 bytes.

Only the keys used by the selected candidate are required. Create the Secret using your preferred secret manager; do not commit credentials. Set `existingSecret` to use a different name. The default OTLP endpoint is `http://otel-lgtm:4318`; set `otlp.endpoint` to your collector's HTTP endpoint.

## Install

```sh
helm upgrade --install benchmark ./helm/spring-vs-go-benchmark \
  --set candidate=spring-jvm \
  --set existingSecret=todo-benchmark-secrets \
  --set otlp.endpoint=http://otel-lgtm:4318
kubectl port-forward svc/benchmark-spring-vs-go-benchmark 8080:8080
```

Select `spring-native` or `go` with `--set candidate=...`. Each release deploys only one candidate. Run candidates separately for comparable measurements; isolate load generation and record cluster resources and conditions. In-memory caches are local to each replica. By default the chart uses one replica and does not set CPU or memory limits. Configure `resources`, `ingress`, and `autoscaling` in a values file as needed. CPU autoscaling requires CPU requests and a metrics server.

Health paths default to the selected framework's endpoints. Override `probes.livenessPath` or `probes.readinessPath` when needed; the k6 readiness check uses the same readiness path.

## Optional k6 job

Set `k6.enabled=true` on an existing, fully rolled-out release to create a one-shot Job that waits for readiness and runs the bundled k6 scenario. Set `k6.journeysPerSecond` and `k6.holdSeconds` to control its load. A new Helm revision creates a new Job; enabling it runs a real load test that modifies Todo data. It uses the fixture accounts and must target a disposable benchmark database. The chart does not reset the database or orchestrate multiple benchmark rounds. Wait for a candidate change to finish rolling out before enabling the Job; otherwise requests can reach the previous candidate.

```sh
helm upgrade --install benchmark ./helm/spring-vs-go-benchmark --set candidate=go --wait
helm upgrade benchmark ./helm/spring-vs-go-benchmark --reuse-values --set k6.enabled=true
kubectl get jobs -l app.kubernetes.io/instance=benchmark
kubectl logs job/<job-name> -c k6
```

The k6 summary files are in `/results` inside the job pod and use an ephemeral volume; copy them before the pod is deleted if needed. This job does not configure k6 metrics export to LGTM. Application OTLP telemetry uses the configured collector.

Remove the release with `helm uninstall benchmark`. External PostgreSQL, its data, the Secret, and the collector are not managed by this chart.
