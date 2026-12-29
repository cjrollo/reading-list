#!/bin/sh
# Backs up the lists once a day, and keeps the newest backups. Runs in the
# "backup" container for as long as the app does, so don't start it yourself.
set -u
folder="${BACKUP_TO:-/backups}"
keep="${BACKUP_KEEP:-30}"
case "$keep" in ''|*[!0-9]*|0) echo "BACKUP_KEEP must be a number from 1. Using 30."; keep=30 ;; esac

back_up() {
  file="$folder/automatic-$(date +%Y-%m-%d-%H%M%S).dump"
  # Write under another name first, so a failed backup is never mistaken for a good one.
  if pg_dump -Fc --exclude-table-data=lookup_cache > "$folder/.automatic.partial" &&
    pg_restore --list "$folder/.automatic.partial" > /dev/null &&
    mv "$folder/.automatic.partial" "$file"; then
    echo "Saved $(basename "$file")"
  else
    echo "The automatic backup failed. Trying again in 10 minutes." >&2
    return 1
  fi
  # Only this script's own files are ever deleted, oldest first.
  find "$folder" -maxdepth 1 -name 'automatic-*.dump' | sort -r | tail -n "+$((keep + 1))" |
    while IFS= read -r old; do rm -f "$old"; done
}

while true; do
  wait_for=3600
  # The computer may be off or asleep, so look every hour whether one is due.
  if [ -z "$(find "$folder" -maxdepth 1 -name 'automatic-*.dump' -mmin -1380)" ]; then
    back_up || wait_for=600
  fi
  sleep "${BACKUP_CHECK_SECONDS:-$wait_for}"
done
