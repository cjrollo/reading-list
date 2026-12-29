#!/bin/bash
# Saves all your lists to one file. The app must be running.
# Usage: ./scripts/backup.sh [file]
set -euo pipefail
start_folder="$PWD"
cd "$(dirname "$0")/.."

file="${1:-backups/reading-list-$(date +%Y-%m-%d-%H%M%S).dump}"
if [ $# -gt 0 ]; then case "$file" in /*) ;; *) file="$start_folder/$file" ;; esac; fi
if [ -e "$file" ]; then
  echo "$file already exists." >&2
  exit 1
fi
mkdir -p "$(dirname "$file")"
# Write under another name first, so a failed backup is never mistaken for a good one.
trap 'rm -f "$file.partial"' EXIT
docker compose exec -T db pg_dump -U reading_list -Fc --exclude-table-data=lookup_cache reading_list > "$file.partial"
mv "$file.partial" "$file"
echo "Saved $file"
