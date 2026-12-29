#!/bin/bash
# Rewrites the files that come from api/openapi.yaml: the web app's types and
# the API reference. Run it after changing openapi.yaml.
set -euo pipefail
cd "$(dirname "$0")/.."
docker run --rm -v "$PWD:/work" -w /work node:24-alpine \
  npx --yes openapi-typescript@7.13.0 api/openapi.yaml -o web/src/app/api/schema.ts
docker run --rm -v "$PWD/api:/work" -w /work golang:1.27-alpine \
  go run ./cmd/apidocs > docs/api-reference.md.new
mv docs/api-reference.md.new docs/api-reference.md
