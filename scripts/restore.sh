#!/bin/bash
# Replaces all your lists with those in a backup. The app must be running.
# It first backs up the current lists, so a restore can be undone.
# Usage: ./scripts/restore.sh <file>
set -euo pipefail
if [ $# -ne 1 ] || [ ! -f "$1" ]; then
  echo "Usage: ./scripts/restore.sh <file>" >&2
  exit 1
fi
file="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
cd "$(dirname "$0")/.."

if ! docker compose exec -T db pg_restore --list < "$file" >/dev/null; then
  echo "$1 isn't a backup of the reading list." >&2
  exit 1
fi
printf 'This replaces everything on your lists with %s.\nType yes to continue: ' "$(basename "$file")"
read -r answer
[ "$answer" = yes ] || { echo "Nothing was changed."; exit 1; }

echo "Backing up the current lists first."
./scripts/backup.sh
docker compose stop api
# If restoring fails, the transaction is undone and the current lists stay.
restored=yes
docker compose exec -T db pg_restore -U reading_list -d reading_list --clean --if-exists --single-transaction < "$file" || restored=no
docker compose up --detach --wait api
if [ "$restored" = no ]; then
  echo "The restore failed. Your lists are as they were." >&2
  exit 1
fi
echo "Restored $(basename "$file")."
