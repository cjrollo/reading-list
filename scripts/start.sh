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
mkdir -p backups
# Name automatic backups by this computer's time.
if [ -z "${TZ:-}" ] && [ -L /etc/localtime ]; then
  TZ="$(readlink /etc/localtime | sed 's|.*/zoneinfo/||')"
  export TZ
fi
docker compose up --detach --build --wait
port="$(docker compose port web 8080 | sed 's/.*://')"
echo
echo "The reading list is ready: http://localhost:$port"
echo "To stop it: ./scripts/stop.sh"

# The first backup can take a few seconds.
for _ in 1 2 3 4 5 6 7 8 9 10; do
  latest="$(docker compose exec -T backup find /backups -maxdepth 1 -name 'automatic-*.dump' -mmin -2880 2>/dev/null | sort | tail -n 1 || true)"
  [ -n "$latest" ] && break
  sleep 1
done
if [ -n "$latest" ]; then
  echo "Latest automatic backup: $(basename "$latest")"
else
  echo "Automatic backups aren't working. To see why: docker compose logs backup" >&2
fi
