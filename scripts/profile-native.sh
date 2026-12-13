#!/usr/bin/env bash
set -Eeuo pipefail

if (( $# == 0 )); then
  printf 'Usage: %s <native-executable> [arguments...]\n' "$0" >&2
  exit 2
fi

server="${PYROSCOPE_SERVER_ADDRESS:-http://127.0.0.1:4040}"
application="${PYROSCOPE_APPLICATION_NAME:-todo-api-spring-native-profile}"
if [[ ! "$application" =~ ^[a-zA-Z0-9_.-]+$ ]]; then
  printf 'PYROSCOPE_APPLICATION_NAME contains unsupported characters.\n' >&2
  exit 2
fi

umask 077
recording="$(mktemp "${TMPDIR:-/tmp}/native-profile.XXXXXXXX")"
start_epoch="$(date +%s)"
executable="$1"
shift
"$executable" "-XX:StartFlightRecording=filename=$recording,settings=profile" "$@" &
child=$!
trap 'kill -TERM "$child" 2>/dev/null || true' INT TERM

status=0
while true; do
  status=0
  wait "$child" || status=$?
  kill -0 "$child" 2>/dev/null || break
done
trap - INT TERM
end_epoch="$(date +%s)"

if [[ ! -s "$recording" ]]; then
  printf 'Native process produced no JFR recording: %s\n' "$recording" >&2
  exit 1
fi
if (( end_epoch <= start_epoch )); then end_epoch=$((start_epoch + 1)); fi
if curl --fail --silent --show-error --request POST \
  -H 'Content-Type: application/octet-stream' --data-binary "@$recording" \
  "${server%/}/ingest?name=$application&from=$start_epoch&until=$end_epoch&format=jfr&spyName=javaspy"; then
  rm -f "$recording"
  printf 'Native JFR profile uploaded to Pyroscope as %s.\n' "$application"
else
  printf 'JFR upload failed; recording retained at %s.\n' "$recording" >&2
  exit 1
fi
exit "$status"
