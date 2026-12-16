#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

candidate="${1:-}"
if [[ -z "$candidate" ]]; then
  printf 'Usage: %s spring-jvm|spring-native|go\n' "$0" >&2
  exit 2
fi

mkdir -p dist

case "$candidate" in
  spring-jvm)
    command -v mvn >/dev/null 2>&1 || { printf 'Maven is required to build spring-jvm.\n' >&2; exit 127; }
    rm -f dist/local/spring-jvm/app.jar
    mvn -B -ntp -DskipTests -f apps/spring/pom.xml clean package
    mkdir -p dist/local/spring-jvm
    install -m 0644 apps/spring/target/todo-api.jar dist/local/spring-jvm/app.jar
    {
      printf 'candidate=spring-jvm\nplatform=%s/%s\n' "$(uname -s | tr '[:upper:]' '[:lower:]')" "$(uname -m)"
      mvn -version | sed -n '1,2p'
      java -version 2>&1 | sed -n '1,2p'
    } > dist/local/spring-jvm/build-metadata.txt
    ;;
  spring-native)
    command -v mvn >/dev/null 2>&1 || { printf 'Maven is required to build spring-native.\n' >&2; exit 127; }
    command -v native-image >/dev/null 2>&1 || { printf 'GraalVM Native Image is required on this host to build spring-native.\n' >&2; exit 127; }
    rm -f dist/local/spring-native/todo-api
    mvn -B -ntp -Pnative -DskipTests -f apps/spring/pom.xml clean native:compile
    mkdir -p dist/local/spring-native
    install -m 0755 "apps/spring/target/native-executable" dist/local/spring-native/todo-api
    {
      printf 'candidate=spring-native\nplatform=%s/%s\nprofile=%s\n' "$(uname -s | tr '[:upper:]' '[:lower:]')" "$(uname -m)" "native"
      native-image --version | head -n 2
    } > dist/local/spring-native/build-metadata.txt
    ;;
  go)
    command -v go >/dev/null 2>&1 || { printf 'Go is required to build go.\n' >&2; exit 127; }
    target_os="${TARGETOS:-$(go env GOOS)}"
    target_arch="${TARGETARCH:-$(go env GOARCH)}"
    rm -f dist/local/go/todo-api
    mkdir -p dist/local/go
    (
      cd apps/go
      GOOS="$target_os" GOARCH="$target_arch" CGO_ENABLED=0 \
        go build -pgo=auto -trimpath -ldflags='-s -w' -o "$ROOT_DIR/dist/local/go/todo-api" ./cmd/todo-api
    )
    chmod 0755 dist/local/go/todo-api
    {
      printf 'candidate=go\nplatform=%s/%s\n' "$target_os" "$target_arch"
      (cd apps/go && go version)
    } > dist/local/go/build-metadata.txt
    ;;
  *)
    printf 'Unknown candidate: %s (use spring-jvm, spring-native, or go).\n' "$candidate" >&2
    exit 2
    ;;
esac

printf 'Built %s artifact for %s.\n' "$candidate" "$(uname -s | tr '[:upper:]' '[:lower:]')/$(uname -m)"
