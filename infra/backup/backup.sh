#!/usr/bin/env bash
# Backs up the Kronos database once a day and restores it (OD-012). It runs in
# the postgres image, as the "backup" service of ../compose.yaml; the usual PG*
# variables say how to reach the database. Usage and restore steps:
# docs/operations/local-stack.md, section "Backups". Tests: test.sh.
set -euo pipefail

readonly folder=/backups
readonly keep=14                 # daily copies, so about two weeks
readonly due_after_minutes=1440  # one day
readonly late_after_minutes=2880 # two days: something is wrong
readonly look_every_seconds=600
# Only names that this script gives, so a copy named by hand is never deleted.
readonly names='kronos-[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9][0-9][0-9][0-9][0-9]Z.dump'

log() { printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*"; }

# backups lists the finished backups, oldest first: the names sort by time.
backups() { find "$folder" -maxdepth 1 -name "$names" -printf '%f\n' | sort; }

# list shows the size too: a copy of an empty database is under 2 kB.
list() { backups | while read -r name; do echo "$name $(stat -c %s "$folder/$name") bytes"; done; }

# has_backup_newer_than says whether a backup was made in the last minutes.
has_backup_newer_than() {
  [ -n "$(find "$folder" -maxdepth 1 -name "$names" -mmin "-$1" -print -quit)" ]
}

# back_up writes under another name first, so a backup that stops halfway is
# never taken for a good one, and older backups are deleted only after success.
back_up() {
  local name partial
  name="kronos-$(date -u +%Y-%m-%dT%H%M%SZ).dump"
  partial="$folder/.$name.partial"
  find "$folder" -maxdepth 1 -name '.kronos-*.partial' -mmin +60 -delete
  # Reading the whole file back finds a damaged one now, not on the bad day.
  if pg_dump --format=custom --file="$partial" && pg_restore --file=/dev/null "$partial" &&
    mv "$partial" "$folder/$name"; then
    log "backup_done $name"
  else
    rm -f "$partial"
    log "backup_failed"
    return 1
  fi
  backups | head -n "-$keep" | while read -r old; do rm -f "$folder/$old"; done
}

# restore replaces everything in the database with one backup, or, if anything
# goes wrong, changes nothing.
restore() {
  local file="$folder/$1" script=/tmp/restore.sql users
  if [ ! -f "$file" ]; then
    log "restore_failed no such file: $1"
    return 1
  fi
  # A running backend would write in between.
  if ! users="$(psql -Atqc "SELECT count(*) FROM pg_stat_activity
    WHERE datname = current_database() AND backend_type = 'client backend' AND pid <> pg_backend_pid()")"; then
    log "restore_failed the database does not answer"
    return 1
  fi
  if [ "$users" != 0 ]; then
    log "restore_failed the database is in use: stop the backend first"
    return 1
  fi
  trap 'rm -f /tmp/restore.sql' EXIT # plain household data
  # The schema is emptied first: tables of a newer version would otherwise stay
  # and stop its migrations later.
  if pg_restore --no-owner --file="$script" "$file" &&
    psql --quiet --single-transaction --set=ON_ERROR_STOP=1 --output=/dev/null \
      --command='SET client_min_messages = warning; DROP SCHEMA public CASCADE; CREATE SCHEMA public' \
      --file="$script"; then
    log "restore_done $1"
  else
    log "restore_failed nothing was changed"
    return 1
  fi
}

# loop makes a backup whenever the newest one is a day old. It looks often
# instead of sleeping a day, because the computer may be off or asleep, and so
# that a failed backup is tried again soon.
loop() {
  trap 'exit 0' TERM INT
  while true; do
    has_backup_newer_than "$due_after_minutes" || back_up || true
    # In the background, so a stop does not wait for the end of the sleep.
    sleep "$look_every_seconds" &
    wait $!
  done
}

case "${1:-} $#" in
"loop 1") loop ;;
"now 1") back_up ;;
"list 1") list ;;
"health 1") has_backup_newer_than "$late_after_minutes" ;;
"restore 2") restore "$2" ;;
*)
  echo "usage: backup.sh loop | now | list | health | restore FILE" >&2
  exit 2
  ;;
esac
