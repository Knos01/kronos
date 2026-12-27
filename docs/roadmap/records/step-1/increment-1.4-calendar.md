# Increment 1.4: collection calendar verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.4 (collection calendar)
- Decisions: OD-005 and OD-006 in the [OD register](../../../open-decisions.md), [AD-009](../../../arc42/decisions/AD-009-derived-state-and-time.md), [AD-017](../../../arc42/decisions/AD-017-go-backend.md); FR-008–FR-010 and FR-060 in the [product specification](../../../product/project-specification.md)

## 2026-12-20: collection rules in the domain, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/domain/calendar.go` (`Date`,
`CollectionRules`, `CollectionSchedule`) on branch
`feat/step-1-collection-rules`, and a shutdown-order fix in `cmd/kronos`.

**Environment:** Windows 11, Go 1.27.5 (windows/amd64); the Europe/Rome
rules come from the Go installation's time zone data. The full suite also
used Docker Desktop with `postgres:17.12` and `eclipse-mosquitto:2.0.22`.

**Boundary:** pure unit tests with fixed instants and fictional dates. No
clock, no I/O, no fakes. The calendar file and the wiring come in the next
pull request.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain/` with stub functions (commit `b1bb7a9`) | `FAIL`: 5 of the 6 new tests (`TestParseDate`, `TestCollectionRulesDays` 3 cases, `TestCollectionRulesRejectsInconsistentRules` 6 cases, `TestCollectionScheduleState` 9 cases, `TestCollectionDueTimeKeepsWallClockAcrossTheClockChange`). `TestCollectionScheduleHasNoDueTimeAfterItsLastDay` passes against the stub, whose answer is already "no collection" |
| GREEN | `go test -count=1 ./...` | `ok` for all six packages; 55 top-level tests, 15 of them in `internal/domain` |
| Repeat | `go test -count=1 ./cmd/kronos/`, five times after the shutdown fix | `ok` each time |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: dates parsed as `YYYY-MM-DD`, impossible days rejected; collection
days from weekdays inside the validity period, both ends inclusive; explicit
dates added once and in order; a holiday move replacing the regular day
(FR-010); rejected rules (validity reversed, no day, a date outside the
validity period, a move from a day without collection, to a day outside the
validity period or onto an existing collection, onto a day another move
vacates, a chain of moves, a day moved twice, two moves to one day: so the
order of the moves never changes the result); yellow at 12:00 and red at
19:00 on the evening before, also for a moved collection (FR-009); still red
on the collection day; the roll to the next collection when a missed day
ends; a completion counting for the first collection whose day has not ended;
wall-clock due time across the 2027 spring clock change; no due time after
the last collection (FR-060), and none when the last collection is done.

Ticked in the README: "trash due-time rules" (FR-009's acceptance is the
fixed-clock tests above). "Holiday overrides" waits for the calendar file,
because FR-010 asks for a configured move.

**Shutdown fix:** a full run once failed in `cmd/kronos`. Repeating it with
`-count=8` showed an event logged after `backend_stopped`: `run` logged it
before the deferred `subscriber.Close`, so an event could be handled in
between. `run` now closes the subscriber first. `-count` above 1 still fails
for `cmd/kronos`, because the iterations share the containers and the
backend's persistent session; use `-count=1` there.

**Not verified:** the Mac; the real municipal calendar (private
configuration); the calendar renewal warning (1.5).

## 2026-12-20: calendar file and calendar task states, Windows PC (owner's machine), run by the agent

**Change verified:** `config.LoadCalendar`, `config/calendar.example.yaml`,
`domain.Calendar`, `CollectionSchedule.ValidUntil` and `ValidAt`,
`CurrentState` for calendar tasks, the calendar in `state.Refresher`, and
`KRONOS_CALENDAR_FILE` with the time zone rules built in (`time/tzdata`) in
`cmd/kronos`, on branch `feat/step-1-calendar-file`.

**Environment:** as the run above.

**Boundary:** the loader reads real files from a temporary folder; the
domain and refresher tests use fixed instants and fakes; `cmd/kronos` runs
the whole backend against real PostgreSQL and Mosquitto with a calendar
whose only collection is 10 days ahead.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./...` with stub functions (commit `e71d3c1` after the rebase) | `FAIL`: `cmd/kronos` (`timed out waiting for the retained state of collect-paper`); `TestLoadCalendarReadsTheRulesOfEachCollectionTask`, `TestLoadCalendarIsRequiredForCalendarTasks`, all 13 cases of `TestLoadCalendarRejectsInvalidFiles`, `TestFromEnvReadsEverySetting`; `TestCurrentStateOfACalendarTask`; `TestRefreshAllPublishesACalendarTask`. `TestLoadCalendarWithoutCalendarTasksNeedsNoFile`, `TestTheExampleCalendarFileLoads`, `TestFromEnvTreatsTheCalendarFileAsOptional` and `TestCurrentStateOfACalendarTaskWithoutACollectionIsUnknown` pass against the stubs, whose answers (no error, no calendar, no state) are already right for them |
| RED | `go test -count=1 ./internal/domain/` (commit `eec2883`) | `FAIL`: `CurrentState on the last valid day = ("", false), want (up_to_date, true)` |
| GREEN | `go test -count=1 -p 1 ./...` | `ok` for all six packages; 64 top-level tests: 2 `cmd/kronos`, 14 config, 17 domain, 14 MQTT, 8 state, 9 store |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the example calendar loads with the example tasks; a calendar file
read into the collection days, due time, time zone and validity end; no file
needed without calendar tasks, and one required, by name, with them; 13 kinds
of invalid file rejected (empty, unknown field, second document, unknown time
zone, a due time that is not HH:MM or past midnight, a missing or impossible
date, an unknown weekday, a collection for an unknown or interval task, a
calendar task without a collection, contradicting rules named by task); the
state of a calendar task before and after a completion; up to date after the
last collection while the calendar is valid, and no state after it ends; a
calendar task published by the refresher, and turning yellow at its time;
end to end, the retained `up_to_date` of a calendar task at start-up.

Ticked in the README: "holiday overrides" (a configured move, FR-010). "Calendar
for five waste types in YAML" waits for the owner: FR-008 asks that the next
day of each type matches the municipal table, which needs the owner's
private file.

**Not verified:** the owner's real calendar; the Mac; a calendar task turning
red in the running backend (tested with a fixed clock).

**After the agent review:** `time_zone: Local` is rejected (it would follow
the host), and the refresher logs `calendar_expired` once per task when the
calendar has ended. Known limit: the panel then keeps the last colour it got;
what it should show is OD-033. `go test -count=1 -p 1 ./...`: `ok` for all
six packages, 65 top-level tests.

## 2026-12-22: state cleared when the calendar ends, Windows PC (owner's machine), run by the agent

**Change verified:** `mqtt.Subscriber.ClearState` and its use in
`state.Refresher` (OD-033), on branch `feat/step-1-clear-expired-state`.
This removes the known limit of the previous run.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop. **Boundary:** the
refresher with a fake publisher and an injected clock; `ClearState` against
real Mosquitto 2.0.22.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/state ./internal/mqtt` with a stub (commit `35a6f34`) | `FAIL`: both new tests (`published [], want [collect-paper]`; no empty payload within 5 s) |
| GREEN | `go test -count=1 ./...` | `ok` for all six packages; 88 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the last colour until the last valid day ends; the clear at
midnight, tried again after a failed publish and then not repeated; a
connected panel gets the empty payload and a later one gets nothing.

**Not verified:** the panel's "unknown" display (firmware, increment 1.6).

After the agent review: a new test covers the clear after a restart past the
last valid day, after a reconnect, and the colour of a new calendar. It passed
at once, because the behaviour existed; without the restart and reconnect
handling it fails. 89 top-level tests.

## 2026-12-27: a new calendar starts clean, Windows PC (owner's machine), run by the agent

**Problem, found by an agent review:** after loading a new yearly calendar, the
latest completion of the old one counted for the new calendar's first
collection. That collection looked done, and its message was not sent.

**Change verified:** `domain.CollectionSchedule.DueTime` ignores a completion
from before the calendar, on branch `fix/step-1-new-calendar-first-collection`.
**Boundary:** pure domain rules and the calendar file, with fixed times.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain ./internal/config` (commit "test: expect a completion from before a new calendar…") | 2 of the 4 new cases and the changed file test fail |
| GREEN | `go test -count=1` on all ten packages, in three groups at the same time | `ok` for all ten |

**Not verified:** a real change of calendar.
