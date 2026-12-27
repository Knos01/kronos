# Increment 1.5: done buttons under the Telegram messages

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5; FR-061 in the [product specification](../../../product/project-specification.md)
- Decision: OD-036 in the [OD register](../../../open-decisions.md)

## 2026-12-25: Windows PC (owner's machine), run by the agent

**Change verified:** each task in a message has a button that marks it done,
on branch `feat/step-1-telegram-done-buttons`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop 29.9.3 with
`postgres:17.12` and `eclipse-mosquitto:2.0.22`. **Boundary:** the button
handler with a fake store; the bot against a local HTTP server that stands in
for Telegram; the whole backend against the real database and broker, with a
fake chat.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1` on `./internal/notify`, `./internal/telegram` and `./cmd/kronos` with stubs (commit "test: expect done buttons…") | `FAIL`: 14 of the 15 new tests; the one about a task with a very long ID passes, because there were no buttons at all |
| GREEN | `go test -count=1` on all packages, in four groups at the same time | `ok` for all nine packages |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: one button per task, in the order of the text; a second press, an old
message and a collection whose day has ended change nothing; malformed data and
other chats are refused; a failed read or write asks to try again; polling goes
on after failures and refused answers; a press in progress at shutdown is
finished; no token or chat ID in the log. End to end: a press stores one
completion with `source = telegram`, and the retained state turns green.

After the agent review: tests for the exact 64-byte limit, the growing wait
after failed polls, and a second press left for the next start at shutdown.
They passed at once, because the behaviour existed. CI runs all tests with the
race detector.

**Not covered by a test:** the lock that handles panel and chat events one at a
time (removing it fails no test), and the reset of the wait after a successful
poll.

**Not verified:** the buttons with the real bot (owner check,
[Telegram setup](../../../setup/telegram.md), step 9).

## 2026-12-26: the local stack with the real settings

**Checked:** the [first start](../../../operations/local-stack.md#first-start)
on `main` at `32efb64`, on the owner's Windows PC with Docker Desktop 29.9.3.
**Boundary:** everything real: tasks, calendar, database, broker, bot and group.
On the owner's request the agent created the settings with random passwords and
started the stack; the owner entered the bot token, which the agent did not see.

| Check | Result |
| --- | --- |
| `check` on the real tasks and calendar | `OK: 9 tasks` |
| Start | backend, database and backup `healthy`; `backend_ready` with 9 tasks |
| An anonymous client on the broker | refused |
| A backup asked by hand | `backup_done`, in a folder on another disk |
| A message for a red task | `notification_sent` |
| A press on "Fatto" in the group, not by the agent; the log does not say by whom | `done_button_applied`, one completion stored, state `up_to_date` |
| A second press | `done_button_ignored`, reason `outdated`; still one completion |

**Not verified:** that the message reached both phones; that "Segnato come
fatto" appeared after the press; a daily reminder; a
restart of the computer; a restore of real data; the printed collection days
against the municipal calendar (owner). This is not the 1.7 deploy, and
the two weeks of 1.8 do not start with it.

Later the same day the agent compared the printed collection days with the
calendar that the owner had supplied: they agree.

## 2026-12-26: the answer to a second press

The owner reported that after a press the phone said the message was old: the
answer to the second press hid that the first one had worked. Now a second
press says "Già segnato come fatto il {day} alle {time}". "Non è più attuale"
stays for a collection whose day ended, until a later one is done; then the
answer shows the day of that later completion.

**Change verified:** `backend/internal/notify`, on branch
`fix/step-1-already-done-answer`, on Windows with Docker Desktop. **Boundary:**
the button handler with a fake store.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/notify` (commit "test: expect a second press to say when the task was done") | 3 tests fail: 2 for the missing answer, 1 for a mistake in the test itself, corrected |
| GREEN | `go test -count=1` on all ten packages, in parallel groups | `ok` for all ten |

A mutant that calls every earlier completion "already done" fails the test of
the missed collection. After the agent review: tests for the log reason and for
a completion exactly at the due time. **Not verified:** the new answer on a phone.

## 2026-12-27: the local stack after the computer was switched off

**Checked:** the running stack on the owner's Windows PC, after a normal
shutdown and a new start of the computer. **Boundary:** everything real; the
agent only opened Docker Desktop and read logs and row counts.

| Check | Result |
| --- | --- |
| After the start of the computer | Docker Desktop did not start: its sign-in setting was off, so Kronos was off too |
| After opening Docker Desktop | all four containers started without a command; backend, database and backup `healthy` within about a minute |
| Backend log | 7 `backend_failed` while the database was starting, then `backend_ready` with 9 tasks |
| Stored data | the completion and the notification stored before the shutdown are still there |
| Database | Windows was shut down normally, but the containers were cut off: PostgreSQL logged `database system was not properly shut down` and recovered by itself |
| Messages | none was due after the restart, so none was tried |

**Not verified:** a start without anyone opening Docker Desktop (owner: step 5
of the [first start](../../../operations/local-stack.md#first-start)); a
message sent after the restart; a message that became due while the computer was off; the first daily backup made
by the schedule, not yet due at the time of the check.

The running image was built before #42, so the new answer to a second press is
not active there until the owner runs the update command of the runbook.

Later the same day the agent ran it on the owner's request, after a backup: the
backend is `healthy` with the same history. The owner pressed a button again and
read "Già segnato come fatto" on the phone; the log says `already_done`, and no
second completion was stored.
