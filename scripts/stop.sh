#!/bin/bash
# Stops the app. Your books are kept.
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose down
