#!/usr/bin/env bash
# Tests backup.sh against a real PostgreSQL in throwaway containers, with
# made-up data. Needs Docker. Run it from anywhere: bash infra/backup/test.sh
set -euo pipefail
export MSYS_NO_PATHCONV=1 # Git Bash on Windows must not rewrite the paths

here="$(cd "$(dirname "$0")" && { pwd -W 2>/dev/null || pwd; })"
image=postgres:17.12
name="kronos-backup-test-$$"
failures=0

cleanup() {
  docker rm -fv "$name-loop" "$name-db" >/dev/null 2>&1 || true
  docker volume rm "$name" >/dev/null 2>&1 || true
  docker network rm "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

expect() { # what, wanted, got
  if [ "$2" = "$3" ]; then echo "ok    $1"; else
    echo "FAIL  $1: want '$2', got '$3'"
    failures=$((failures + 1))
  fi
}

# in_backup runs one command in a container like the one of compose.yaml.
in_backup() {
  docker run --rm --network "$name" -v "$name:/backups" -v "$here/backup.sh:/backup.sh:ro" \
    -e PGHOST="${host:-$name-db}" -e PGDATABASE=kronos -e PGUSER=kronos -e PGPASSWORD=test-only \
    --entrypoint bash "$image" "$@"
}
status() { if "$@" >/dev/null 2>&1; then echo 0; else echo 1; fi; }
sql() { docker exec "$name-db" psql -U kronos -d kronos -Atqc "$1"; }
files() { in_backup -c 'cd /backups && ls -A | wc -l'; }
newest() { in_backup -c 'cd /backups && ls | grep ^kronos-[0-9] | sort | tail -n 1'; }

# The database and the backup service: a new version must be tested here too.
expect "compose.yaml uses the tested version for both services" 2 "$(grep -cE "image: ${image//./\\.}( |\$)" "$here/../compose.yaml")"

docker network create "$name" >/dev/null
docker volume create "$name" >/dev/null
docker run -d --name "$name-db" --network "$name" -e POSTGRES_DB=kronos -e POSTGRES_USER=kronos \
  -e POSTGRES_PASSWORD=test-only "$image" >/dev/null
for _ in $(seq 60); do
  docker exec "$name-db" pg_isready -q -h 127.0.0.1 -U kronos && break
  sleep 1
done
sql "CREATE TABLE completion (id int PRIMARY KEY, task text); INSERT INTO completion VALUES (1, 'fountain'), (2, 'paper')"

expect "health fails without any backup" 1 "$(status in_backup /backup.sh health)"

expect "a backup succeeds" 0 "$(status in_backup /backup.sh now)"
expect "a backup writes one file" 1 "$(files)"
expect "health passes after a backup" 0 "$(status in_backup /backup.sh health)"
good="$(newest)"

# Losing the data and getting it back.
sql "DELETE FROM completion WHERE id = 1; INSERT INTO completion VALUES (3, 'later'); CREATE TABLE later_version (id int)"
docker exec -d "$name-db" psql -h 127.0.0.1 "postgresql://kronos:test-only@127.0.0.1/kronos" -c 'SELECT pg_sleep(600)'
sleep 1
expect "restore refuses while something uses the database" 1 "$(status in_backup /backup.sh restore "$good")"
expect "a refused restore changes nothing" "2,3" "$(sql "SELECT string_agg(id::text, ',' ORDER BY id) FROM completion")"
sql "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE query LIKE '%pg_sleep%' AND pid <> pg_backend_pid()" >/dev/null
sleep 1
expect "restore succeeds" 0 "$(status in_backup /backup.sh restore "$good")"
expect "restore brings back the saved rows only" "1,2" "$(sql "SELECT string_agg(id::text, ',' ORDER BY id) FROM completion")"

expect "restore removes tables made after the backup" "" "$(sql "SELECT to_regclass('later_version')")"

in_backup -c 'head -c 200 "/backups/$1" > /backups/kronos-2000-01-01T000000Z.dump' _ "$good" || true
expect "restore refuses a damaged file" 1 "$(status in_backup /backup.sh restore kronos-2000-01-01T000000Z.dump)"
expect "a damaged file changes nothing" "1,2" "$(sql "SELECT string_agg(id::text, ',' ORDER BY id) FROM completion")"
# A sound file whose last statement fails: its GRANT names a role that is gone.
sql "CREATE ROLE reader; GRANT SELECT ON completion TO reader"
sleep 1 # backups are named by the second
in_backup /backup.sh now >/dev/null || true
sql "DROP OWNED BY reader; DROP ROLE reader; DELETE FROM completion WHERE id = 1"
expect "a restore that stops halfway fails" 1 "$(status in_backup /backup.sh restore "$(newest)")"
expect "a restore that stops halfway changes nothing" "2" "$(sql "SELECT string_agg(id::text, ',' ORDER BY id) FROM completion")"
expect "restore refuses a missing file" 1 "$(status in_backup /backup.sh restore no-such.dump)"

# Only the newest 14 stay, and foreign files are never touched.
in_backup -c 'cd /backups && for d in $(seq -w 1 20); do touch kronos-2001-01-${d}T000000Z.dump; done; touch notes.txt'
in_backup -c 'touch /backups/kronos-before-upgrade.dump /backups/.kronos-old.dump.partial && touch -d "2 hours ago" /backups/.kronos-old.dump.partial'
expect "a backup among many succeeds" 0 "$(status in_backup /backup.sh now)"
expect "14 backups and the two foreign files stay, the old partial file goes" 16 "$(files)"
expect "the first good backup is still there" 0 "$(status in_backup -c "test -s /backups/$good")"

# A failed dump leaves the earlier backups alone and no partial file.
expect "a backup without a database fails" 1 "$(host=no-such-host status in_backup /backup.sh now)"
expect "a failed backup changes no file" 16 "$(files)"

in_backup -c 'touch -d "3 days ago" /backups/*'
expect "health fails when the newest backup is old" 1 "$(status in_backup /backup.sh health)"

# The loop makes a backup at once when the newest one is over a day old.
before="$(newest)"
start_loop() { # database host
  docker run -d --name "$name-loop" --network "$name" -v "$name:/backups" -v "$here/backup.sh:/backup.sh:ro" \
    -e PGHOST="$1" -e PGDATABASE=kronos -e PGUSER=kronos -e PGPASSWORD=test-only \
    --entrypoint bash "$image" /backup.sh loop >/dev/null
  sleep 4
}
start_loop no-such-host
expect "the loop goes on after a failed backup" "true" "$(docker inspect -f '{{.State.Running}}' "$name-loop")"
docker rm -fv "$name-loop" >/dev/null
start_loop "$name-db"
after="$(newest)"
expect "the loop makes the backup that is due" "yes" "$([ "$before" != "$after" ] && echo yes || echo no)"
start=$SECONDS
docker stop -t 10 "$name-loop" >/dev/null
expect "the loop stops at once when asked" "yes" "$([ $((SECONDS - start)) -lt 5 ] && echo yes || echo no)"
docker rm -v "$name-loop" >/dev/null
start_loop "$name-db"
expect "the loop makes no second backup on the same day" "$after" "$(newest)"

if [ "$failures" -gt 0 ]; then echo "$failures failed"; exit 1; fi
echo "all passed"
