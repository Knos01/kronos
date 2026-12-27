# Increment 1.5: tasks in a shared phone calendar

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5; FR-065 in the [product specification](../../../product/project-specification.md); [AD-020](../../../arc42/decisions/AD-020-shared-phone-calendar.md)

## 2026-12-27: Windows PC (owner's machine), run by the agent

**Change verified:** the backend writes the tasks in one shared Google calendar,
on branch `feat/step-1-shared-calendar`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12` and
`eclipse-mosquitto:2.0.22`. **Boundary:** the events with a fake store and
calendar; the client against a local HTTP server that checks the signed login
and answers as Google's reference describes; the whole backend with a fake
calendar.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED, events | `go test -count=1` with stubs (commit "test: expect the tasks in a shared iCloud calendar") | `FAIL`: 10 tests in `agenda`, 1 in `config`, 2 in `cmd/kronos` |
| RED, after the first review | the same with new tests | `FAIL`: 4 tests in `agenda`, 1 in `domain` |
| RED, Google | the same with a stub (commit "test: expect the tasks in a shared Google calendar instead of iCloud") | `FAIL`: 2 in `config`, 1 in `cmd/kronos`; `googlecalendar` fails 2 tests and then stops in a panic |
| GREEN | `go test -count=1` on all twelve packages | `ok` for all twelve; `store` only when run again alone, after an error before its first test |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

The first version wrote to iCloud. The agent review found that a strange event
name could have deleted the whole calendar there; then the owner chose Google
Calendar. That client was replaced and never ran.

Covered: collections and completions; quiet hours, daily reminders and a clock
change; nothing written again without a change, also after a restart; nothing
moved at night without a completion; appointments of the household never listed
or deleted; refused events, lost answers, an expired login; no private data in
the errors. Five faults put in on purpose were found by the tests.
After the second review: a copy that a person made of an event is left alone
(RED: 1 test in `googlecalendar`).

**Owner check before the work, 2026-12-27:** the alert of an event made by hand
in a shared calendar also sounds on another phone that shares it.

**Not verified:** everything against the real Google (owner check,
[setup](../../../setup/shared-calendar.md)): the login, the events, their alerts
and the widget.
