# Increment 1.3: domain rules verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.3, parts 1.3a (pure domain) and 1.3b (idempotent completion)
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
