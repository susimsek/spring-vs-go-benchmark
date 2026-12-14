# Helm charts

Two charts deploy three independent benchmark services using published multi-architecture images:

| Chart | Image tag | Readiness endpoint |
|---|---|---|
| `spring-boot` with `values-jvm.yaml` | `spring-jvm` | `/actuator/health/readiness` |
| `spring-boot` with `values-native.yaml` | `spring-native` | `/actuator/health/readiness` |
| `go-fiber` | `go` | `/readyz` |

Each release has its own Deployment, Service, and optional k6 Job. PostgreSQL and an OTLP/HTTP collector must already be reachable from the cluster. The charts do not create a database or change its data.

## Prerequisites

- Kubernetes 1.24+ and Helm 3.
- PostgreSQL initialized with `infra/postgres/init/001_schema.sql`. For k6, load `002_seed.sql` into a **disposable benchmark database**. The seed script truncates application tables.
- A Kubernetes Secret, by default named `todo-benchmark-secrets`, containing:
  - `spring-database-url`, `database-user`, and `database-password` for Spring.
  - `go-database-url` for Go, including URL-encoded credentials.
  - `jwt-secret` for all services, at least 32 UTF-8 bytes.

Create the Secret using your preferred secret manager and set `existingSecret` if its name differs. Set `otlp.endpoint` to the collector's HTTP endpoint; the default is `http://otel-lgtm:4318`.

## Install

```sh
helm upgrade --install spring-jvm ./helm/spring-boot -f ./helm/spring-boot/values-jvm.yaml --wait
helm upgrade --install spring-native ./helm/spring-boot -f ./helm/spring-boot/values-native.yaml --wait
helm upgrade --install go-fiber ./helm/go-fiber --wait
```

Each release is managed independently. For benchmarking, run candidates sequentially under comparable conditions and record shared resource usage. Configure `resources`, `ingress`, `autoscaling`, and `probes` in each chart's values. CPU autoscaling requires CPU requests and a metrics server. Caches are process-local.

## Optional k6 Job

Enable `k6.enabled` on an existing, fully rolled-out release to run the bundled workload. Set `k6.journeysPerSecond` and `k6.holdSeconds` as needed. A new Helm revision creates a Job. The Job runs a real load test that modifies Todo data; use a disposable database with the benchmark fixtures. It does not reset the database or orchestrate repeated rounds.

```sh
helm upgrade go-fiber ./helm/go-fiber --reuse-values --set k6.enabled=true
kubectl get jobs -l app.kubernetes.io/instance=go-fiber
kubectl logs job/<job-name> -c k6
```

The job waits for the chart's `probes.readinessPath`; its result files in `/results` are ephemeral. Copy them before the pod is deleted. The Job does not configure k6 metrics export to LGTM.

Use `helm uninstall <release>` to remove a release. External PostgreSQL, its data, the Secret, and the collector are not managed by these charts. Deployments created by the former `spring-vs-go-benchmark` chart remain separate releases and are not automatically removed or migrated.
