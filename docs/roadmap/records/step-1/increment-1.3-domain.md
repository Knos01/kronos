# Increment 1.3: domain rules and store verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.3, parts 1.3a (pure domain), 1.3b (idempotent completion, also over MQTT) and 1.3c (persistence)
- Decisions: [AD-009](../../../arc42/decisions/AD-009-derived-state-and-time.md), [AD-017](../../../arc42/decisions/AD-017-go-backend.md); [task state and MQTT contract](../../../workflows/task-state-and-mqtt.md)

## 2026-12-19: Go domain package, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/domain` on branch `feat/step-1-domain`.
The rules and test cases are ported from the earlier Kotlin prototype, which
is not in this repository.

**Environment:** Windows 11, Go 1.27.5 (windows/amd64), standard library
only; the Europe/Rome rules come from the Go installation's time zone data.

**Boundary:** pure unit tests with fixed instants. No clock, no I/O, no fakes.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain/` with stub functions and wrong state values (commit `da27630`) | `FAIL`: 12 of 16 cases fail on their assertion; the 4 whose expected answer is the stub's zero value (`false`, not a duplicate) pass. Examples: `StateAt(2026-11-20T12:00:00Z) = "", want "red"` and `state value = "green", want "up_to_date"` |
| GREEN | `go test -count=1 -v ./...` | `ok` for `cmd/kronos` and `internal/domain`: 6 tests, 20 PASS lines with subtests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the three states and both inclusive boundaries (FR-004); the MQTT
state values; the interval due time after a completion and after creation;
72 elapsed hours across the spring and autumn clock changes in Europe/Rome
(AD-009); duplicate `done` events inside the 60-second window, the exact
window end, and a configured window, both inside and outside it (FR-014). After the
agent review a duplicate case was added to the configured-window test, so a
stub returning `false` no longer passes it.

**Not verified:** the Mac; persistence (1.3c) and the MQTT path, which come
with the store and subscriber pull requests.

## 2026-12-19: Go store with migrations, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/store` on branch `feat/step-1-store`
(increment 1.3c, persistence). The schema is the earlier prototype's, re-created
as goose migration `00001` (AD-017).

**Environment:** Windows 11, Go 1.27.5, Docker Desktop (engine 29.9.3),
`postgres:17.12` started by testcontainers-go 0.45.0, pgx 5.13.0, goose 3.30.2.

**Boundary:** real PostgreSQL in a throwaway container with a test-only
password; the migrations embedded in the package; no fakes. No MQTT.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/store/` with stub functions and no migration (commit `912fc28`) | `FAIL`: 4 of 5 tests fail, each with `seed tasks: ERROR: relation "completion" does not exist (SQLSTATE 42P01)`; `TestMigrateTwiceIsHarmless` passes because the stub `Migrate` returns nil |
| GREEN | `go test -count=1 -v ./...` | `ok` for `cmd/kronos`, `internal/domain` and `internal/store`; the 5 store tests pass in about 7 s including the container start |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: migrations applied twice without error; no completion for a task
never done; the latest completion regardless of insertion order; other
tasks' completions ignored; a completion for an unknown task rejected by the
foreign key.

**Not verified:** the Mac; migrations at backend start-up (wired with the
configuration in a later pull request).

### Follow-up after the agent review (same day)

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -run TestCompletionTimeRoundTrips ./internal/store/` (commit `55836cf`) | `FAIL`: `CompletedAt = 2026-10-25 02:30:00.123456 +0100 CET (Local), want 2026-10-25 01:30:00.123456 +0000 UTC (UTC)` |
| GREEN | `go test -count=1 -v ./internal/store/` | 6 of 6 store tests pass |

The store now saves completion times in UTC truncated to microseconds, the
precision PostgreSQL keeps, and returns them in UTC.

## 2026-12-20: MQTT done subscriber, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/mqtt`, and the store's unknown-task
error, on branch `feat/step-1-mqtt-subscriber` (increment 1.3b, idempotent
completion over MQTT). The package is not wired into `cmd/kronos` yet; that
comes with the configuration pull request.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop (engine 29.9.3),
`eclipse-mosquitto:2.0.22` and `postgres:17.12` started by testcontainers-go
0.45.0, `paho.mqtt.golang` 1.5.2.

**Boundary:** the subscriber tests use real Mosquitto with anonymous access
(the users and ACLs of `infra/mosquitto` are not under test) and a recording
handler. The done-handler tests use a fake store at the `Completions`
interface; the store's side of that interface, including the unknown-task
error, is tested against real PostgreSQL.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./...` with stub functions (commit `ac21e4d`) | `FAIL`: all 11 `internal/mqtt` tests fail on their assertions (for example `no done event within 5 s, want "home/task/fountain/done"` and `saved = [], want [{TaskID:fountain ...}]`); in `internal/store` only `TestSaveCompletionRejectsAnUnknownTask` fails, with the raw `SQLSTATE 23503` error instead of `domain.ErrUnknownTask` |
| GREEN | `go test -count=1 -v ./...` | `ok` for all four packages: 11 `internal/mqtt` tests and 6 `internal/store` tests pass |
| Repeat | `go test -count=5 ./internal/mqtt/` | `ok` |
| Mutation | `SetCleanSession(true)`; then the retained filter disabled | each fails exactly one test: `TestSubscriberGetsDoneEventsQueuedWhileItWasOffline` (timeout), then `TestSubscriberIgnoresARetainedDone` (`handled topic "home/task/retained-by-mistake/done"`) |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

The first `-count=5` run failed: tests that reused a client ID received
messages queued in an earlier run's persistent session. The tests now use a
new client ID per run; the subscriber code did not change.

Covered: the done topic format and task ID pattern; one completion stamped
with the receive time; a double press within the 60-second window logged as
a duplicate and not stored; a press at the window end stored; tasks kept
apart; an unknown task and a malformed topic rejected with nothing stored; a
store failure logged; a done delivered from the broker to the handler; done
events queued by the broker while the backend was offline and delivered after
its restart (persistent session, QoS 1); a retained done ignored.

**Not verified:** the Mac; broker logins and ACLs; publishing the retained
`state` after a completion (needs the task configuration); the backend
process connecting at start-up; broker, handler and real store together in
one test; a QoS 1 redelivery over the broker; the default publish handler for
queued events that arrive before the subscription is renewed (the agent
review removed it and the offline test still passed 10 of 10 runs, so no test
forces that race).

## 2026-12-20: configuration and wiring, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/config`, `domain.Task`,
`Store.SyncTasks` and `cmd/kronos` on branch `feat/step-1-config-wiring`.
The backend now reads its settings and task file, migrates, syncs the tasks
and stores `done` events from the broker.

**Environment:** as the subscriber run above, plus `go.yaml.in/yaml/v3`
3.0.6 (now a direct dependency).

**Boundary:** `cmd/kronos` runs the real `run` function against real
PostgreSQL and real Mosquitto (anonymous access) with a panel client
publishing `done`; no fakes. Configuration tests use temporary files and a
fixed environment map. Store tests use real PostgreSQL.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./...` with stub functions (commit `79c3790`) | `FAIL`: `cmd/kronos` 2 of 2 (`timed out waiting for backend_ready`; `run = <nil>, want an error about the task file`); `internal/config` 6 of 8 (`TestFromEnvAllowsABrokerWithoutLogin` and `TestTheExampleTasksFileLoads` expect no error and pass against the stubs); `TestValidTaskID`; both `SyncTasks` store tests (`kibble ... (found false)`) |
| GREEN | `go test -count=1 -v ./...` | `ok` for all five packages: 2 `cmd/kronos`, 8 `internal/config`, 6 `internal/domain`, 11 `internal/mqtt` and 8 `internal/store` tests |
| Smoke | the built binary with the three required variables, against throwaway `postgres:17.12` and `eclipse-mosquitto:2.0.22` containers | `backend_started`, `mqtt_connected`, `backend_ready` with `"tasks":3` from the example file; without variables: `backend_failed` naming `KRONOS_DATABASE_URL` and `KRONOS_TASKS_FILE`, exit code 1 |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

The first RED run hung: the "invalid task file" test passed a context
without a deadline to a stub that waits for it. The test now bounds the run
with a 10-second timeout.

Covered: every setting read, optional broker login, all missing variables
named, no secret in the error; interval and calendar tasks loaded; an empty
list, an invalid or duplicate ID, a missing name, an unknown schedule, a
missing or extra interval, a missing threshold, a bad duration and an unknown
field rejected; the committed example file valid; tasks added, updated with
their creation time and completions kept, and tasks left out of the file
kept; a panel press stored once end to end, an immediate second press logged
as a duplicate, and a clean stop.

**Not verified:** the Mac; the backend against the `infra/compose.yaml`
services with broker logins and ACLs (needs the owner's `infra/.env` and
broker passwords); the stop on Ctrl+C or SIGTERM in a real process (the
tests cancel the context instead; Git Bash cannot send Ctrl+C to the
Windows binary).

### Follow-up after the agent review (same day)

The agent review found that a shutdown cancelled event handling before the
subscriber closed, so a press handled in that gap would be acknowledged and
lost. The backend now gives the subscriber `context.WithoutCancel` of its
context. No test forces that gap; the reasoning is in `cmd/kronos/main.go`.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -run TestLoadTasks ./internal/config/` with four new cases (empty file, blank name, a second YAML document, a yellow threshold as long as the interval) | `FAIL`: 3 cases `LoadTasks succeeded`, and the empty file gave `...: EOF`, want "is empty" |
| GREEN | `go test -count=1 ./...` | `ok` for all five packages |

While adding the empty-file case, the agent found that the invalid-file test
compared against the whole error, which holds the temporary path, and that
path holds the subtest name: `duplicate`, `schedule`, `interval`,
`yellow_threshold` and `name` matched the path, not the message. The test now
removes the path first; all earlier cases still pass on the message alone.

On Windows, a full `go test ./...` sometimes fails in a package's `TestMain`
with `rootless Docker is not supported on Windows` while three packages start
containers at once (2 of 5 runs in the review). The development guide now
gives `go test -p 1 ./...` for that case.

## 2026-12-20: retained state publishing, Windows PC (owner's machine), run by the agent

**Change verified:** `domain.CurrentState`, `Store.Tasks`,
`Subscriber.PublishState`, the `onStored` hook of `DoneHandler`, the new
`internal/state` package (`Refresher`) and its wiring in `cmd/kronos`, on
branch `feat/step-1-state-publish`. This starts increment 1.5's "scheduler
publishing retained state" for interval tasks; calendar tasks follow 1.4.

**Environment:** as the runs above.

**Boundary:** `Refresher` tests use a fake store, a fake publisher and a
fake clock; `PublishState` is tested against real Mosquitto with a separate
subscriber; `Store.Tasks` against real PostgreSQL; `cmd/kronos` runs the
whole backend against both and reads the retained state as a panel would.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./...` with stub functions (commit `82e2200`) | `FAIL`: `cmd/kronos` (`timed out waiting for the retained state of fountain`); `TestCurrentState` (6 cases); `TestDoneHandlerReportsOnlyStoredCompletions`; `TestPublishStateIsRetainedForLaterSubscribers` (`no retained state within 5 s`); 6 of 7 `internal/state` tests; `TestTasksReadsEveryTaskInIDOrder`. Three tests pass against the stubs because the stubs already do what they check: a calendar task has no state, `TaskChanged` does not block, and a handler without a hook stores the completion |
| GREEN | `go test -count=1 ./...` after the rebase on `main` (`01bf59e`) | `ok` for all six packages: 2 `cmd/kronos`, 8 config, 8 domain, 14 MQTT, 7 state and 9 store tests |
| Repeat | `go test -count=5 ./internal/state/` | `ok` |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the derived state of an interval task before and after its first
completion, at both thresholds; no state for a calendar task; tasks read in
ID order with their schedule type; a retained QoS 1 state received by a
subscriber that connects afterwards; the hook called only for a stored
completion; every interval task published once, then only on change;
due soon and overdue as the clock moves, and up to date after a completion;
a failed publish retried on the next refresh; a store failure logged; the
loop publishing at start, after `TaskChanged` and on its tick, and stopping
on cancel; `TaskChanged` never blocking; end to end, the retained
`up_to_date` of a new task at start-up.

**Not verified:** the Mac; a real clock transition in the running backend
(the loop ticks every minute; the transition itself is tested with a fake
clock); republishing after the broker lost its retained messages (the
in-memory cache assumes the broker keeps them, which `persistence true` in
`infra/mosquitto` does).

## 2026-12-20: states republished after a reconnect, Windows PC (owner's machine), run by the agent

**Change verified:** `mqtt.Config.OnReconnect`, `Refresher.Reconnected` and
their wiring in `cmd/kronos`, on branch `feat/step-1-republish-on-reconnect`;
also a clearer error for a chain of holiday moves in `domain`. This closes
the follow-up of the state publishing run: the in-memory cache assumed the
broker keeps its retained states, which a broker restart without
persistence breaks.

**Environment:** as the runs above.

**Boundary:** the reconnect is real: a second client takes over the
subscriber's client ID on real Mosquitto, the broker drops the subscriber,
and Paho reconnects it. The refresher test uses its fakes.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -p 1 ./internal/mqtt/ ./internal/state/` with stubs (commit `e5ee669`) | `FAIL`: `no reconnect reported within 15 s`; `TestRunRepublishesEveryStateAfterAReconnect`: `no publish within 5 s` |
| RED | `go test -count=1 ./internal/domain/` (commit `77971a6`) | `FAIL`: the chain case got `not a collection day`, want `moves cannot be chained` |
| GREEN | `go test -count=1 -p 1 ./...` | `ok` for all six packages; 67 top-level tests |
| Repeat | `go test -count=3 -run Reconnect ./internal/mqtt/` | `ok` |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: a reconnect reported to `OnReconnect`, the first connect not; after
`Reconnected`, an unchanged state published again; a chain of moves named in
its error, while a move onto a vacated day keeps its own error.

**Not verified:** a real broker restart; `-race` runs in CI only.
