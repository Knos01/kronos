# AD-020: Tasks in a shared Google calendar

- Decision status: proposed
- Implementation status: implemented, off without its settings; not yet run against Google
- Date: 2026-12-27
- Owner / decision authority: project owner
- Decide by: the merge of the pull request that adds it
- Related requirements / quality scenarios: FR-065; C-005, C-012
- Related ODs / experiments / step: OD-008; Step 1 increment 1.5
- Supersedes / superseded by: none

## Context and forces

Telegram should not be the only way to be reminded, and the panel is not ready.
The owner asked for something evident on the phone, without another app: a
notification or a widget. The backend can be off for part of the day.

## Options

1. **A shared Google calendar**, written with a service account. The phone
   reminds and shows a widget by itself, also while the backend is off. A task
   cannot be marked done there.
2. **A shared iCloud calendar** over CalDAV. The same on the phone, but the
   app-specific password also opens the mail, contacts and other calendars of
   the account.
3. **WhatsApp Business.** Very visible, but it needs a business account, a
   dedicated number and approved messages, costs a little for each message, and
   a "done" answer needs a backend reachable from the internet.
4. **A calendar file imported once.** No code, but it cannot follow interval
   tasks or completions.
5. **Another notification app**, such as ntfy. One more app to install.

## Proposed decision and rationale

Option 1, chosen by the owner, who tried by hand that an event in a shared
calendar alerts another phone. A service account sees only
the calendars that are shared with it.

- It can be a calendar that is already in use. The backend lists only events
  with its own private property that its account created, and deletes only events
  from that list whose name has the exact form it writes.
- An event never changes: its name follows from task, time and title. A moved
  task gets a new event. The calendar itself is the only state, so no database
  table is needed.
- Standard library only, instead of Google's client library: a signed login
  and three simple requests.

## Consequences

- Task names and times are stored at Google, beyond the notification text that
  C-012 accepts for Telegram. Completions are not sent, but a moved event shows
  that a task was done.
- The key file gives access to every calendar shared with the service account.
  It stays in the private configuration folder and can be deleted at Google at
  any time.
- Google keeps reminders private to each person, so the backend cannot set
  them: everybody chooses the alert for this calendar once.
- At night the backend moves events only after a completion, because a phone
  can announce changes.

## Acceptance or resolution

Pending: the owner accepts it by merging the pull request.

## Implementation and evidence

`backend/internal/agenda` decides the events, `backend/internal/googlecalendar`
writes them. Evidence: [record](../../roadmap/records/step-1/increment-1.5-shared-calendar.md).
