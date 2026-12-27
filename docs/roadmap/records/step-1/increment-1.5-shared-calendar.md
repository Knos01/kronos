# Increment 1.5: tasks in a shared phone calendar

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5; FR-065 in the [product specification](../../../product/project-specification.md); [AD-020](../../../arc42/decisions/AD-020-shared-phone-calendar.md)

## 2026-12-27: Windows PC (owner's machine), run by the agent

**Change verified:** the backend writes the tasks in one iCloud calendar, on
branch `feat/step-1-shared-calendar`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12` and
`eclipse-mosquitto:2.0.22`. **Boundary:** the events with a fake store and
calendar; the client against a local HTTP server that answers as CalDAV
describes; the whole backend with a fake calendar.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1` on `./internal/agenda`, `./internal/icloud`, `./internal/config` and `./cmd/kronos` with stubs (commit "test: expect the tasks in a shared iCloud calendar") | `FAIL`: 10, 7, 1 and 2 tests |
| GREEN | `go test -count=1` on all twelve packages, in three groups at the same time | `ok` for all twelve |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: collections and completions; quiet hours, daily reminders and a clock
change; nothing written again without a change, also after a restart; events of
the household untouched; a failed read, a failed write, a refused login; long
titles and special characters; the password never goes to another server and no
private data goes to the log.

**Owner check before the work, 2026-12-27:** the alert of an event made by hand
in a shared calendar also sounds on another phone that shares it.

**Not verified:** everything against the real iCloud (owner check,
[setup](../../../setup/shared-calendar.md)): the login, the lookup of the
calendar, the events, their alerts and the widget.
