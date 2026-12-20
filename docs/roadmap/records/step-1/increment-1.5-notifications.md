# Increment 1.5: scheduler and notifications verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5 (scheduler and notifications)
- Decisions: OD-008 and OD-032 in the [OD register](../../../open-decisions.md), [AD-009](../../../arc42/decisions/AD-009-derived-state-and-time.md), [AD-017](../../../arc42/decisions/AD-017-go-backend.md); FR-011 and FR-012 in the [product specification](../../../product/project-specification.md)

## 2026-12-20: notification policy in the domain, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/internal/domain/notification.go`
(`NotificationPolicy`, `Notification`) on branch
`feat/step-1-notification-policy`. Nothing calls it yet: the notification log,
the Telegram port and their wiring come in later pull requests.

**Environment:** Windows 11, Go 1.27.5 (windows/amd64); the Europe/Rome
rules come from the Go installation's time zone data.

**Boundary:** pure unit tests with fixed instants. No clock, no I/O, no fakes.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain/` with a stub that owes nothing (commit `d109447`) | `FAIL`: all 4 new tests; in `TestNotificationPolicyOwed` the 3 cases that owe a message fail, the 6 that owe nothing pass against the stub |
| GREEN | `go test -count=1 ./internal/domain/` | `ok`; 21 top-level tests in `internal/domain` |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered (OD-008): nothing before the due time; one message when the task
turns red, never twice; no reminder on the day of the first message, also
for a collection task that turns red at 19:00; one reminder a day from 19:00
while red, and again the next day; a reminder missed on its day is not sent
later; a task that turns red in the quiet hours (22:00–08:00) is announced
at 08:00; the reminder follows the wall clock across the 2027 spring clock
change.

**Not verified:** grouping several messages into one (OD-032, open);
delivery and the notification log.
