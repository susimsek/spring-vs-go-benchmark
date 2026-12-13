#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
target_arch="${TARGETARCH:-$(go env GOARCH)}"

command -v go >/dev/null 2>&1 || {
	printf 'Go is required to build the container healthcheck probe.\n' >&2
	exit 127
}

mkdir -p "$ROOT_DIR/dist/linux"
(
	cd "$ROOT_DIR/tools/healthcheck"
	GO111MODULE=off GOOS=linux GOARCH="$target_arch" CGO_ENABLED=0 \
		go build -trimpath -ldflags='-s -w' -o "$ROOT_DIR/dist/linux/healthcheck" .
)
chmod 0555 "$ROOT_DIR/dist/linux/healthcheck"
printf 'Built static healthcheck probe for linux/%s at dist/linux/healthcheck.\n' "$target_arch"
