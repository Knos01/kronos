# Increment 1.5: scheduler and notifications verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.5 (scheduler and notifications)
- Decisions: OD-008, OD-031, OD-032 and OD-034 in the [OD register](../../../open-decisions.md), [AD-009](../../../arc42/decisions/AD-009-derived-state-and-time.md), [AD-017](../../../arc42/decisions/AD-017-go-backend.md); FR-011 and FR-012 in the [product specification](../../../product/project-specification.md)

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

**After the agent review:** each notification now carries the due time of
its red period, and `Owed` counts only the messages of the same task and red
period, so an earlier period or another task can never hide a message owed
now. New tests: those two cases, the start of the quiet hours at 22:00, and
FR-012's own check (QA-005): over 5 days, minute by minute, for due times
before both 2027 clock changes and at 19:00, 21:59, 23:00 and 07:59, there is
one first message, at most one message a day, none in the quiet hours, and
reminders at 19:00 local time. RED at `91541b4`: 6 of the 7 notification
tests fail (the due time missing from the owed messages, and the earlier
period hiding the first message); the bound test passes, because the
existing behavior already met the bound. GREEN: `ok`, 24 top-level
tests in `internal/domain`.

"No reminder on the day of the first message" is a product choice, not what
the "1 + 1 per day" bound requires; it is in OD-034 for the owner, together
with reminders for collection tasks.

The first RED commit, `d109447`, was rebased as `1f2a98b` with the same
content when the branch moved onto `main` after #16. The bound test now also
counts exactly one first message.

## 2026-12-20: notification log in PostgreSQL, Windows PC (owner's machine), run by the agent

**Change verified:** migration `00002_create_notification.sql` and
`Store.RecordNotification`, `Notifications`, `MarkDelivered` and
`Undelivered`, on branch `feat/step-1-notification-log`. Nothing writes to
the log yet; the Telegram port and the wiring come next.

**Environment:** as above, plus Docker Desktop with `postgres:17.12`.

**Boundary:** integration tests against real PostgreSQL (testcontainers-go).

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/store/` with stubs and a placeholder table (commit `28d951e`) | `FAIL`: all 4 new tests, for example `first RecordNotification = false, <nil>; want true` and `RecordNotification of an unknown task = <nil>, want ErrUnknownTask` |
| GREEN | `go test -count=1 -p 1 ./...` | `ok` for all six packages; 78 top-level tests, 13 of them in `internal/store` |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Commit `ab5300f` then made the store take the red period from
`Notification.Due`; the tests were adapted to the new signatures, with the
same assertions, and pass.

Covered: a message recorded once, a second record refused; the messages of
one red period kept apart from the next; an undelivered message found until
it is marked delivered; an unknown task rejected.

**Not verified:** the resend after a real crash (needs the wiring); the
`-race` run (CI only).

**After the agent review of PR #18:** RED at `9245ae8`: 3 of 5 new tests
fail. A due time finer than microseconds came back cut, so the policy owed a
second first message instead of the reminder. A second first message on
another day was accepted. Marking a message that is not in the log returned
nil. The two other new tests (the key across days, tasks and time zones;
`Undelivered` across tasks) passed, because the schema already met them.
GREEN: `ok` for all six packages, 83 top-level tests, 18 in `internal/store`.
The fixes: `Notifications` returns the caller's due time; a partial unique
index allows one first message per red period; `MarkDelivered` fails with
`ErrNotInLog` and keeps the first delivery time; dates are read with
`to_char`, whatever the server's `DateStyle`. The log no longer promises "at
most one resend": which undelivered rows to send again (for example only
today's, for tasks still red, outside the quiet hours) is decided in the
wiring.

## 2026-12-21: calendar renewal warnings, Windows PC (owner's machine), run by the agent

**Change verified:** `domain.RenewalNotice` and
`NotificationPolicy.RenewalOwed` (FR-060), on branch
`feat/step-1-calendar-renewal`. Nothing sends them yet.

**Environment:** Windows 11, Go 1.27.5. **Boundary:** unit tests with an
injected clock.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain/` with a stub that owes nothing (commit `cd07ab7`) | `FAIL`: `TestRenewalOwed`, 4 of its 10 cases (the warnings at 30 and 7 days, the late starts); the cases that expect nothing pass, as does the new-calendar test |
| GREEN | same | `ok`, 26 top-level tests in `internal/domain` |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered, against FR-060's acceptance check: nothing before 30 days; the first
warning on the 30th day before at 08:00, not in the quiet hours; once; the
second on the 7th day before; nothing after the last valid day; a warning for
the old calendar does not count for a new one, which warns only when its own
end comes near. A backend that was down on the day sends the latest stage it
has reached, once.

**Not verified:** delivery and the record of sent warnings. The notification
log's rows belong to a task (`task_id` is required), so renewal warnings need
their own small table or a change to the log: a schema change, left for the
wiring PR and the owner.

After the agent review: the "nothing before" case now runs at 21:59 the day
before, outside the quiet hours, so it checks the 30-day boundary itself. Two
cases were added: a start on the last valid day, and a warning on the autumn
clock change. `ok`, 27 top-level tests in `internal/domain`.

## 2026-12-22: `kronos check`, Windows PC (owner's machine), run by the agent

**Change verified:** the `kronos check` command (OD-031) in
`internal/check`, and loaders that report every mistake at once, on branch
`feat/step-1-check-command`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** the command and loader tests
read real files from a temporary folder, with an injected clock.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain ./internal/config ./internal/check` with stubs (commit `88c021a`) | `FAIL`: all 9 new tests; `TestCollectionScheduleUpcoming` in 2 of its 3 cases, because the stub's empty answer is right for the third |
| GREEN | `go test -count=1 ./...` | `ok` for all seven packages; 95 top-level tests |
| Real command | `go build`, then `kronos check` with the example files | prints 5 collections, the moved one on Thursday 2027-01-07; exit 0 |
| Real command | the same with a wrong `due_time` and weekday | both mistakes listed; exit 1 |
| Real command | `kronos chek` | `usage: kronos [check]`; exit 2 |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

**Not verified:** the owner's real calendar against the municipal table
(FR-008), an owner action with this command.

After the agent review of `kronos check`: a weekday, a date and a move
mistake in one collection needed three runs to show. Weekday and date
mistakes are now listed together, and a line says when the moves were not
checked. A reversed validity period is listed once, and a task without an ID
is named `(no id)`. Against the reviewed code, 2 of the 3 new loader and
domain tests fail; the third pins the existing order of dates and moves. The
usage message has a test too. `go test -count=1 -p 2 ./...`: `ok` for all
seven packages, 99 top-level tests.

## 2026-12-22: the notifier, Windows PC (owner's machine), run by the agent

**Change verified:** `internal/notify` (one grouped message, OD-032; retry
with backoff, J-003), no reminders for collection tasks (OD-034),
`domain.DueTime` and `HouseholdPolicy`, on branch `feat/step-1-notifier`.
Nothing starts the notifier yet.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop. **Boundary:** the
notifier with an in-memory log, a fake sender and an injected clock; the log
itself has its own tests against real PostgreSQL.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/domain ./internal/notify` with stubs (commit "test: expect grouped, logged and retried notifications…") | `FAIL`: all 12 new tests. The case "the task was done" passes, because the stub sends nothing |
| GREEN | `go test -count=1 ./...` | `ok` for all seven packages; 98 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: one message on red, in the log before the send; collections, newly
red and still red tasks in one message; a collection announced as today or
tomorrow; 7 attempts in one hour of failures; an undelivered first message
sent after a restart and after the quiet hours; nothing for a task done in
the meantime or a reminder of an earlier day; no repeat when only the
delivery mark fails; the mark written during a shutdown; one unreadable task
does not stop the others.

**Not verified:** a real Telegram message; the running backend (next pull
request).

After the agent review of the notifier: a first message recorded in the
evening but delivered the next morning got a reminder that same evening,
against OD-034. Reminder days now count from the delivery, which the log
already stored. RED (commit "test: expect reminder days to count from the
delivery…"): 5 tests fail, in `domain`, `notify` and `store`. Also new: a time
limit on the database reads, the real send time in the log, and tests for
`Run`, the retry wait after a success, and messages sent while earlier ones
are unmarked. GREEN: `go test -count=1 -p 2 ./...`, `ok` for all seven
packages, 102 top-level tests.
Round 2 of the review found that a database read that ran out of time left no
log line. It is now logged as `notification_check_failed`; the new test
failed first with an empty log.

## 2026-12-22: Telegram bot and wiring, Windows PC (owner's machine), run by the agent

**Change verified:** `internal/telegram`, `KRONOS_TELEGRAM_TOKEN` and
`KRONOS_TELEGRAM_CHAT_ID`, and the notifier running in `cmd/kronos`, on
branch `feat/step-1-telegram`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** the bot against a local HTTP
server; the whole backend against real PostgreSQL and Mosquitto, with a fake
sender and an injected clock.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/telegram ./internal/config ./cmd/kronos` with stubs (commit "test: expect Telegram messages…") | `FAIL`: all 6 new tests |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all eight packages; 104 top-level tests. An earlier run without `-p` failed in `internal/mqtt` within 0.2 s, before any test ran; that package then passed alone. After the rebase onto #22 and the reviewed #24: 123 |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the request the Bot API expects; its refusals reported with their
reason; the token and chat ID kept out of every error, including Go's network
errors, which quote the URL; half a Telegram configuration refused; end to
end, one message for a red task and, after a restart the next evening, only
the reminder.

**Not verified:** the real bot and chat (an owner action,
[Telegram bot setup](../../../setup/telegram.md)).

After the agent review of the Telegram bot: `Send` followed redirects, which
could pass the token to another server, put it in a logged error, or count a
redirect as a delivery. It now never follows one. RED (commit "test: expect
Telegram redirects to be refused…"): the 3 redirect cases fail. New tests for
the wiring (the settings reach the bot, the log says when notifications are
off, the shutdown waits for a message being sent) passed at once, because the
behaviour existed; the last one fails without the wait. GREEN: `go test
-count=1 -p 2 ./...`, `ok` for all nine packages, 125 top-level tests.

## 2026-12-22: the real Telegram bot, Windows PC (owner's machine), run by the owner

**Change verified:** `main` after #25 (`1591abd`), built by the agent; the
manual check that OD-013 asks for.

**Environment:** Windows 11, PowerShell, throwaway `postgres:17.12` and
`eclipse-mosquitto:2.0.22` containers, the owner's real bot and group, and a
made-up task with an interval of 20 seconds, already red. **Boundary:** the
whole backend and the real Telegram service; the result is as the owner
reported it.

| Check | Result |
| --- | --- |
| Setup guide, steps 1 to 7 | The test message arrived. Step 5 first printed nothing, because Telegram had no event for the bot. After the advice to remove the bot from the group, add it again and repeat the command, the group was listed. The guide now covers this |
| The backend starts with the red task | One message arrived in the group |
| The backend stops and starts again | No second message |

**Not verified:** that both household members received it (needed for the Step
1 acceptance); a reminder at 19:00 through the real bot; the owner's own
tasks, database and broker.

## 2026-12-22: calendar renewal warnings sent, Windows PC (owner's machine), run by the agent

**Change verified:** `notify.Notifier` sends the warnings of FR-060 and
`store` remembers them (migration `00003`), on branch
`feat/step-1-send-renewal`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** the store against real
PostgreSQL; the notifier with an injected clock, a fake log and a fake sender.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -p 2 ./internal/domain ./internal/store ./internal/notify` with stubs (commit "test: expect the calendar renewal warnings…") | `FAIL`: 12 of the 13 new tests; the one that expects nothing without a calendar passes |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 141 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: one warning at each stage, also across restarts; none in the quiet
hours, after the last valid day, for a newly loaded calendar or without one;
the days really left; one message together with red tasks; the retry; no repeat
when only the record fails; the record during a shutdown; red tasks announced
although the sent warnings cannot be read.

**Not verified:** a renewal warning through the real bot.

After the agent review of the renewal warnings: tests for a read of the sent
warnings that hangs, and for the real send time in the record; both kill a
mutant that survived before. `ok`, 142 top-level tests.

## 2026-12-22: time limit on the state reads, Windows PC (owner's machine), run by the agent

**Change verified:** each database read of `state.Refresher` ends after 10
seconds, on branch `fix/step-1-refresher-time-limit`. Before, a read that hung
stopped the state loop without a log line.

**Environment:** Windows 11, Go 1.27.5. **Boundary:** the refresher with a
fake store and publisher, on the simulated clock of `testing/synctest`.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/state` (commit "test: expect a refresh to give up…") | `FAIL`: `TestRefreshAllGivesUpOnAReadThatHangs`, both cases (`RefreshAll took 1h0m0s`, empty log); `TestSlowPublishesDoNotShortenTheReads` passes, because there was no limit to shorten |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 144 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

After the agent review: a test that a shutdown ends a hung read at once and
logs nothing; it passed at once, because the behaviour existed. `ok`, 145
top-level tests. The reviewer also paused a real PostgreSQL 17.12 container:
the read of the task list ended after 10.0 seconds with
`state_refresh_failed`, and the refresh after it worked.

## 2026-12-22: messages in Italian, Windows PC (owner's machine), run by the agent

**Change verified:** the headings and the renewal warnings are in Italian
(OD-035), on branch `feat/step-1-italian-messages`. When a message is sent and
what it lists did not change.

**Environment:** Windows 11, Go 1.27.5. **Boundary:** as in the runs above,
with a fake chat.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 ./internal/notify` (commit "test: expect the Telegram messages in Italian") | `FAIL`: 18 tests that compare the text |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 145 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

**Not verified:** an Italian message through the real bot.

After the agent review: a test for a last valid day with one digit in the day
and the month; it passed at once, and kills a mutant that survived before.
`ok`, 146 top-level tests.

## 2026-12-25: the whole stack in containers, Windows PC (owner's machine), run by the agent

**Change verified:** the backend's container image and its Compose service, on
branch `feat/step-1-backend-container`.

**Environment:** Windows 11, Docker Desktop 29.9.3 with Compose 5.7.0.
**Boundary:** a throwaway Compose project with real Mosquitto 2.0.22 (logins
and access list on) and PostgreSQL 17.12, made-up passwords and tasks, and a
made-up token sent to the real Telegram API.

| Check | Result |
| --- | --- |
| `up -d` on empty volumes | `backend_ready`, one `state_published` per task, no `backend_failed` |
| `run --rm --no-deps backend check` | the next collections, `OK: 2 tasks` |
| A `done` published as `panel` | `done_event_received`; the panel user reads the states and `online` |
| `restart` of all three containers | one `backend_failed` while the database started, then `backend_ready` |
| An overdue task with the made-up token | `notification_send_failed` with Telegram's `401: Unauthorized`, so TLS works in the image |

There is no failing test first: the change is configuration. CI builds the
image and runs `check` in it.

**Not verified:** the real settings, a restart of the computer, and macOS.
