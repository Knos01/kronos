# AD-009: Derived task state and time handling

- Decision status: accepted
- Implementation status: partial (UTC storage, the injected clock, the derived states and elapsed-time intervals across Europe/Rome clock changes are tested in Go; the last published state is kept in memory only, in `state.Refresher`; collection due times keep local wall-clock time and are tested across the 2027 spring change; the calendar file sets the time zone, and the time zone rules are built into the binary)
- Date: 2026-11-15
- Owner / decision authority: project owner
- Decide by: not applicable (accepted 2026-11-15)
- Related requirements / quality scenarios: FR-003, FR-004, FR-007, FR-013, FR-014; QA-004, QA-006
- Related ODs / experiments / step: OD-005; Step 1
- Supersedes / superseded by: none

## Context and forces

States must be correct after restarts and across DST changes. Duplicate events
must be harmless. The owner models the state as a `sealed class` (up to date,
due soon, overdue).

## Options

1. **Derived state.** Persist only facts: tasks, completions, the calendar, and
   the notification log. Compute the state with a pure function of those facts
   and an injected `Clock`. The scheduler publishes changes.
2. **Stored state machine.** Persist the current state and update it with timers.
3. Hybrid: derived state with a cached last-published state, used only to
   detect changes.

## Proposed decision and rationale

Option 1, with option 3's cache kept only in memory, to publish changes.
Recomputing is idempotent, a restart recovers by construction, and pure
functions with a fixed clock make the DST and holiday tests simple.

Time rules (proposal):

- Persist instants in UTC (`timestamptz`).
- Compute in `Europe/Rome`.
- **Intervals are elapsed durations.** A 3-day interval is 72 hours, so the due
  wall-clock time moves by an hour across a DST change.
- **Calendar times are local wall-clock times.** "20:00 the evening before"
  stays 20:00 local time.
- Nonexistent or ambiguous local times resolve with `ZonedDateTime.of`
  defaults. Tests document this.

The owner can choose instead that intervals keep the local wall-clock time,
which means calendar-day arithmetic.

## Consequences

- The scheduler must detect transitions (compare against the last published
  state) instead of storing them.
- The notification log is the only stored record of "already notified".

## Acceptance or resolution

Accepted on 2026-11-15 by the project owner at Step 1 start (owner answers in
the agent conversation): derived state as proposed, UTC storage, Europe/Rome
computation, **intervals as elapsed durations**, and calendar times as local
wall-clock times.

## Implementation and evidence

None.
