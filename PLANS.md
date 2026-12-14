# Benchmark Project Plan

## Current status

The historical comparison is documented in [benchmark results](docs/benchmark-results.md). The repository contains the Spring and Go services, k6 workloads, observability configuration, Compose, and a Helm chart.

## Next steps

- Maintain the shared API contract and project standards in the [code-quality skill](.agents/skills/code-quality/SKILL.md).
- Verify affected behavior and deployment configuration when changing code or infrastructure.
- Run a new benchmark only on request; use the [runner guide](scripts/README.md) and record the workload and environment.

## Constraints

- Preserve `.env`, local results, and observability data. Reset only the designated benchmark database when explicitly running the benchmark.
- Run candidates separately under comparable conditions and report only observed results.
