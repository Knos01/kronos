# Increment 1.5: commands in the Telegram group

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5; FR-062 to FR-064 in the [product specification](../../../product/project-specification.md)

## 2026-12-27: Windows PC (owner's machine), run by the agent

**Change verified:** the `/stato` command answers with every task and its
buttons, on branch `feat/step-1-status-command`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop 29.9.3 with
`postgres:17.12` and `eclipse-mosquitto:2.0.22`. **Boundary:** the report with a
fake store; the bot against a local HTTP server that stands in for Telegram; the
whole backend against the real database and broker, with a fake chat.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1` on `./internal/notify`, `./internal/telegram` and `./cmd/kronos` with a stub (commit "test: expect the state of the tasks on request in the chat") | `FAIL`: the 7 new tests and the 2 changed ones |
| GREEN | `go test -count=1` on all ten packages, in three groups at the same time | `ok` for all ten |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the order by state and due time; no button for a collection before
yellow; a calendar with no collection left, or ended; a failed read; a second
press on a button used before the due time; the command with the bot's name; no
answer to other chats and other messages, whose text is never logged; polling
goes on when the answer is not sent.

After the agent review: a press within 60 seconds of a completion from the panel
is a duplicate, and a task without a due time comes last; RED (commit "test:
expect chat duplicates refused…"): 3 tests fail. New tests for the time limits
of the command and for its buttons passed at once, because the behaviour
existed. GREEN: `ok` for all ten packages.

**Not verified:** the command with the real bot (owner check,
[Telegram setup](../../../setup/telegram.md), step 10).

## 2026-12-27: the next collections

**Change verified:** the `/raccolta` command lists the collections of the next 7
days, on branch `feat/step-1-collections-command`. **Environment and
boundary:** as above.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1` on `./internal/notify` and `./cmd/kronos` with a stub (commit "test: expect the collections of the next days…") | `FAIL`: the 5 new tests and the changed end-to-end test |
| GREEN | `go test -count=1` on all ten packages, in three groups at the same time | `ok` for all ten, after correcting one new test that expected the calendar warning one day too early |

Covered: the first and last minute of the 7 days; several days in order; a
calendar that ends within them, has ended, or is missing; a failed read. The bot
now answers a list of commands instead of one; its earlier tests still pass.

After the agent review: days before a new calendar starts and a missing calendar
are now named, instead of looking like days without a collection; RED (commit
"test: expect days without a calendar to be named…"): 2 tests in `notify` fail.
A new test of all seven weekday names passed at once. GREEN: `ok` for all ten
packages.

**Not verified:** the command with the real bot (owner check).

## 2026-12-27: both commands in the local stack

The agent updated the stack on the owner's PC to `282e118` with the
[runbook](../../../operations/local-stack.md#everyday-commands), after a backup:
`healthy`, `backend_ready` with 12 tasks, the same number of completions as
before. **Not verified:** the commands in the real group (owner check).

## 2026-12-27: the list of commands, and collections by evening

**Change verified:** `/aiuto` and Telegram's own menu list the commands, and
`/raccolta` lists the evenings on which to bring out instead of the collection
days, on branch `feat/step-1-help-and-evening`. Cause: the owner could not know
the commands, and "Martedì: Portare fuori il vetro" read as bringing it out on
Tuesday. **Environment and boundary:** as above.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1` on `./internal/notify`, `./internal/telegram` and `./cmd/kronos` with stubs (commit "test: expect a list of the commands and the collections by evening") | `FAIL`: 6 tests in `notify`, 2 in `telegram` and the end-to-end chat test |
| GREEN | `go test -count=1` on all ten packages, in three groups at the same time | `ok` for all ten |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: midnight on both sides of the evening; a collection of today, forgotten;
the menu only for the household's chat; polling and commands when Telegram
refuses the menu.

**Owner check, 2026-12-27:** the stack was updated to `c96da38` after a backup:
`healthy`, no `telegram_menu_failed`. The owner reports that the commands work in
the real group; the log shows `/aiuto` answered.
