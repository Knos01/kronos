# Increment 1.5: early and late collection notices

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5; FR-066 in the [product specification](../../../product/project-specification.md)
- Decision: OD-037 in the [OD register](../../../open-decisions.md)

## 2026-12-30, Windows PC (owner's machine), run by the agent

**What was seen:** the backend was off at 19:00, so the first message of a
collection went out at the next start, on the collection day. This is the
designed behavior, but "Raccolta di oggi" was read as a mistake.

**Change verified:** a late message says so; one early notice on the day a
collection is due, kept in the notification log (migration 5), on branch
`feat/step-1-late-and-early-notices`.

**Environment:** Windows 11, Go 1.27.5, Docker 29.9.3. **Boundary:** real
PostgreSQL and Mosquitto in throwaway containers, a fake chat and a fixed
clock.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain ./internal/notify ./internal/store` (commit "test: expect an early and a clearer late collection notice") | `FAIL`: 1 test in `domain`, 4 in `notify`, 1 in `store` (refused by `notification_kind_check`) |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all ten packages; 219 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |
| Migration 5 up, down and up again, with SQL on PostgreSQL 17.12 | `psql -v ON_ERROR_STOP=1` | no error; the earlier row stays, the early notice is deleted by the way down |

One existing test, about the message after the quiet hours, now holds only the
fountain from its start: its collections would get an early notice that
morning.

After the agent review: two more tests, for the place of the early notice in
the message and for an early notice dropped at the due time; both passed at
once and close gaps that the reviewer found with faults put in on purpose.
220 top-level tests.

**Not verified:** the messages in the real group, and the migration on the
household's database; both come with the next update of the stack.
