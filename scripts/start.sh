#!/bin/bash
# Builds and starts the app, and waits until it is ready.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  cp .env.example .env
  echo "Created .env with the standard settings."
fi
if ! docker info >/dev/null 2>&1; then
  echo "Docker isn't running. Run ./scripts/check-setup.sh to see what to do." >&2
  exit 1
fi
docker compose up --detach --build --wait
port="$(docker compose port web 8080 | sed 's/.*://')"
echo
echo "The reading list is ready: http://localhost:$port"
echo "To stop it: ./scripts/stop.sh"
