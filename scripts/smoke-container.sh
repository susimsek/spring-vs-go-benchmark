#!/usr/bin/env bash
set -Eeuo pipefail

image="$1"
readiness="$2"
kind="$3"
network="todo-smoke-network"
database="todo-smoke-postgres"
application="todo-smoke-app"
cleanup() {
  docker rm -f "$application" "$database" >/dev/null 2>&1 || true
  docker network rm "$network" >/dev/null 2>&1 || true
}
trap cleanup EXIT
docker network create "$network" >/dev/null
docker run -d --name "$database" --network "$network" \
  -e POSTGRES_DB=todo -e POSTGRES_USER=todo -e POSTGRES_PASSWORD=smoke \
  postgres:19.0-bookworm >/dev/null
for attempt in {1..60}; do
  if docker exec "$database" pg_isready -h 127.0.0.1 -U todo -d todo >/dev/null 2>&1; then break; fi
  if [[ "$attempt" == 60 ]]; then docker logs "$database"; exit 1; fi
  sleep 1
done
if [[ "$kind" == "go" ]]; then
  db_url="postgres://todo:smoke@todo-smoke-postgres:5432/todo?sslmode=disable"
else
  db_url="jdbc:postgresql://todo-smoke-postgres:5432/todo"
fi
docker run -d --name "$application" --network "$network" \
  -e DATABASE_URL="$db_url" -e DATABASE_USER=todo -e DATABASE_PASSWORD=smoke \
  -e JWT_SECRET=smoke-test-secret-at-least-32-bytes-long \
  "$image" >/dev/null
for attempt in {1..120}; do
  if docker exec "$application" /healthcheck "http://127.0.0.1:8080${readiness}"; then
    docker image inspect "$image" --format 'Image size: {{.Size}} bytes'
    exit 0
  fi
  if [[ "$(docker inspect -f '{{.State.Running}}' "$application")" != true ]]; then break; fi
  sleep 1
done
docker logs "$application" || true
docker inspect "$database" --format 'PostgreSQL state: {{.State.Status}} exit={{.State.ExitCode}}' || true
docker logs "$database" || true
exit 1
