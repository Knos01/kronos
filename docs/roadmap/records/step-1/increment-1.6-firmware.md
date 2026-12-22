# Increment 1.6: firmware, and its backend part

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.6; FR-015 to FR-018, FR-021 and FR-022 in the [product specification](../../../product/project-specification.md)
- Decisions: OD-010, OD-019 and OD-029 in the [OD register](../../../open-decisions.md); [task state and MQTT contract](../../../workflows/task-state-and-mqtt.md)
- Newest runs at the end.

## 2026-12-22: undo in the backend, Windows PC (owner's machine), run by the agent

**Change verified:** `home/task/{id}/undo` cancels the latest completion if it
is less than 10 minutes old (FR-021), on branch `feat/step-1-undo`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** the store and the subscriber
against the real services; the handler with a fake store; the whole backend
against both, with an injected clock and a test client as the panel.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -p 2 ./internal/domain ./internal/store ./internal/mqtt ./internal/notify ./cmd/kronos` with stubs (commit "test: expect an undo to cancel…") | `FAIL`: 10 of the 11 new tests; the one about notifications passes, because the notification log already remembers the red period. The test of a retained `undo` came with the implementation |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 157 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the 10-minute limit at its boundary; the earlier completion counts
again and the undone one stays in the table; nothing to undo; a new press right
after an undo; retained and malformed events refused; a failed read or write
logged; no second first message for the restored red period. End to end: a
press turns an overdue task green, and the undo turns it red at once.

**Not verified:** a long press on the real panel.

After the agent review: tests for an `undo` queued while the backend is
offline, for the log line of a retained one, and for two tasks done at the same
instant; they passed at once, because the behaviour existed, and each kills a
mutant that survived before. `ok`, 159 top-level tests. The reviewer also ran
the migration up, down and up again on PostgreSQL 17.12 with existing rows, and
tried `infra/mosquitto/config/acl` on a throwaway Mosquitto 2.0.22 with made-up
logins: the panel could publish `undo` and the backend received it.
