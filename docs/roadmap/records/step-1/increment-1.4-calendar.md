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
