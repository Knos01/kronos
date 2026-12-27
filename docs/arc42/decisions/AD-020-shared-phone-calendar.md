# AD-020: Tasks in a shared iCloud calendar

- Decision status: proposed
- Implementation status: implemented, off without its settings; not yet run against iCloud
- Date: 2026-12-27
- Owner / decision authority: project owner
- Decide by: the merge of the pull request that adds it
- Related requirements / quality scenarios: FR-065; C-005, C-012
- Related ODs / experiments / step: OD-008; Step 1 increment 1.5
- Supersedes / superseded by: none

## Context and forces

A household member may not want Telegram, and the panel is not ready.
The owner asked for something evident on the phone, without another app: a
notification or a widget. The backend can be off for part of the day.

## Options

1. **A shared iCloud calendar**, written by the backend over CalDAV. The phone
   reminds and shows a widget by itself, free, also while the backend is off.
   A task cannot be marked done there.
2. **WhatsApp Business.** Very visible, but it needs a business account, a
   dedicated number and approved messages, costs a little for each message, and
   a "done" answer needs a backend reachable from the internet.
3. **A calendar file imported once.** No code, but it cannot follow interval
   tasks or completions.
4. **Another notification app**, such as ntfy. One more app to install.

## Proposed decision and rationale

Option 1. On 2026-12-27 the owner tried it by hand: the alert of an event in a
shared calendar also sounds on another phone that shares it.

- One calendar only for Kronos. The backend creates and deletes only events
  whose name starts with `kronos-`.
- An event never changes: its name follows from task, time and title. A moved
  task gets a new event. The names in the calendar are the only state, so no
  database table is needed.
- Standard library only, instead of a CalDAV library: five simple requests.

## Consequences

- Task names and times are stored at Apple, beyond the notification text that
  C-012 accepts for Telegram. Completions are not sent, but a moved event shows
  that a task was done.
- The app-specific password opens the mail, contacts and calendars of the
  account, not only this calendar. It stays in `infra/.env`. It can be revoked
  at any time, or belong to a second account that owns only this calendar.
- The backend stops writing after a refused login, until its next start,
  because repeated attempts can lock the account.
- iCloud's CalDAV service has no public contract for this use. If it changes,
  Telegram goes on; the log says `shared_calendar_failed`.

## Acceptance or resolution

Pending: the owner accepts it by merging the pull request.

## Implementation and evidence

`backend/internal/agenda` decides the events, `backend/internal/icloud` writes
them. Evidence: [record](../../roadmap/records/step-1/increment-1.5-shared-calendar.md).
