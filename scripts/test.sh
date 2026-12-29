#!/bin/bash
# Runs the tests in Docker, so nothing but Docker is needed.
# Usage: ./scripts/test.sh [api|web|e2e]    With no name, it runs all three.
set -euo pipefail
cd "$(dirname "$0")/.."

unit()  { docker compose -f compose.test.yaml "$@"; }
whole() { docker compose --env-file /dev/null -f compose.yaml -f compose.e2e.yaml "$@"; }
cleanup() {
  unit down --volumes --remove-orphans >/dev/null 2>&1 || true
  whole down --volumes --remove-orphans >/dev/null 2>&1 || true
}
trap cleanup EXIT

run() {
  echo "== $1 tests"
  case "$1" in
    api) unit build api-tests && unit run --rm api-tests ;;
    web) unit build web-tests && unit run --rm web-tests ;;
    e2e)
      mkdir -p e2e/results
      whole build
      if ! whole run --rm e2e; then
        whole logs --tail 50 api
        return 1
      fi
      ;;
    *) echo "Unknown tests: $1. Choose api, web or e2e." >&2; return 1 ;;
  esac
}

if [ $# -eq 0 ]; then set -- api web e2e; fi
for name in "$@"; do run "$name"; done
echo "All passed."
