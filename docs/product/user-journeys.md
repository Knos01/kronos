# User journeys

Journeys use stable `J-NNN` IDs and link to requirements in
[the baseline](project-specification.md). Times are Europe/Rome. Example values
(intervals, thresholds, times of day) are **illustrative** unless the
specification confirms them. Behavior that depends on an open decision says so.
The state and message rules are in the
[task state and MQTT contract](../workflows/task-state-and-mqtt.md).

## J-001: Fountain refilled on time (normal, Step 1)

- **Actor and goal:** a household member refills the cats' fountain. Requirements: FR-005, FR-007, FR-015, FR-016.
- **Preconditions:** the `fountain` task exists (interval 3 days, yellow threshold
  12 hours, illustrative). The panel and backend are connected.
1. Monday 09:00: the fountain is refilled and the button is pressed. The panel
   publishes `home/task/fountain/done`.
2. The backend records a completion (who: [OD-009](../open-decisions.md), when:
   receive time) and computes the due time as Thursday 09:00. It publishes the
   retained state "up to date", and the LED is green.
3. Wednesday 21:00 (12 hours before due): the scheduler publishes "due soon",
   and the LED turns yellow. No notification is sent (FR-011).
4. Before Thursday 09:00 the fountain is refilled and the button is pressed:
   back to step 2.
- **Outcome:** one completion is stored and the LED is green. No Telegram message.

## J-002: Trash goes out for a collection (normal, Step 1)

- **Actor and goal:** a household member puts the bins out for the next
  collection. Requirements: FR-008, FR-009, FR-005.
- **Decided in:** [OD-005](../open-decisions.md) and [OD-006](../open-decisions.md)
  (2026-11-15): one collection task per waste type, yellow at 12:00 and red at
  19:00 the evening before.
1. The calendar lists an umido collection on a Monday (illustrative weekday).
2. Sunday from 08:00, as soon as the backend runs, Telegram says once what to
   bring out tonight (FR-066). At 12:00 the `collect-umido` LED turns yellow.
3. A household member puts the umido bin out and presses its button. The
   completion counts for Monday's collection, and the LED is green until
   12:00 the day before the next umido collection.
- **Outcome:** no message at 19:00, because the task never turned red.
- **Exception:** the backend is off on Sunday at 19:00 and the task is not done.
  The first message goes out at the next start on Monday, outside the quiet
  hours, and says that it is late ([OD-037](../open-decisions.md)).

## J-003: A task turns red and the household is notified (Step 1)

- Requirements: FR-004, FR-011.
1. Nobody completes the fountain before its due time. At the due time the
   backend publishes "overdue", and the LED turns red.
2. On this transition the backend sends one Telegram notification to the
   household's group (recipients and chat setup: [OD-008](../open-decisions.md)).
3. Someone refills the fountain and presses the button. The state returns to up
   to date and the LED turns green. Whether a "resolved" message is sent is
   [OD-008](../open-decisions.md) (proposal: no).
- **Exception:** Telegram is unreachable. The state is still published, and the
  notification is retried with backoff and logged. It is not sent twice once it
  succeeds.

## J-004: A task is ignored for several cycles (exception, Step 1)

- Requirements: FR-012.
1. The fountain stays overdue for days.
2. The LED stays red. The backend escalates by the accepted policy
   ([OD-008](../open-decisions.md); proposal: one reminder per day while still
   red, and no reminders between 22:00 and 08:00), starting the day after the
   first message ([OD-034](../open-decisions.md)). It never sends more than the
   bound.
3. For trash, a missed collection is not "made up". The proposal: after the
   collection day passes, the task moves on to the next collection
   ([OD-005](../open-decisions.md)). It records the miss in the logs but does
   not keep the LED red for a collection that is already gone. A collection
   task gets its first message only, no daily reminders (OD-034).
- **Outcome:** the LED stays red until the task is completed or rolls over, and
  there is no notification flood.

## J-005: Double press or duplicate MQTT message (exception, Step 1)

- Requirements: FR-014.
1. A button is pressed twice within a second, or the broker redelivers a QoS 1 message.
2. The backend treats the second `done` event within the deduplication window
   (proposal: 60 seconds) as a duplicate. It does not create a new effective
   completion, does not send a new notification, and publishes no extra state change.
- **Outcome:** exactly one completion.

## J-006: Panel reboots or loses Wi-Fi (recovery, Step 1)

- Requirements: FR-016, QA-002.
1. The panel loses power or network. The LEDs are off, or they show the
   disconnected indication ([OD-010](../open-decisions.md)).
2. While it is offline, states may change on the backend. The broker keeps the
   latest retained `state` message per task.
3. On reconnect the panel subscribes to `home/task/+/state` and receives the
   retained messages. The LEDs show the current state before any new change.
4. A button pressed while offline is not recorded (proposal; no offline queue).
  The person sees that the LED did not turn green and presses again after reconnect.

## J-007: Backend restart or outage (recovery, Step 1)

- Requirements: FR-016, FR-017, QA-006.
1. The backend stops, for example during a deploy. The broker still serves the
   last retained states, so LEDs may become stale (for example, a task that
   should have turned yellow). The panel lights one dim white LED, so the
   household knows ([OD-029](../open-decisions.md)).
2. On start, the backend recomputes every state from persisted data and the
   current time (AD-009). It republishes retained states and sends any
   notification owed for a transition to red that it has not yet sent. It never
   sends a duplicate of one already sent.
3. `done` events published during the outage are delivered when the backend's
   persistent session resumes (proposal: QoS 1 and a persistent session), and
   are recorded with their receive time. Their order and timestamps are
   described in the [workflow contract](../workflows/task-state-and-mqtt.md#failure-and-concurrency-semantics).

## J-008: Collection moved because of a public holiday (exception, Step 1)

- Requirements: FR-010.
1. The owner adds the moved date to the calendar configuration ahead of time
   (format: [OD-006](../open-decisions.md)).
2. The trash due time and reminder follow the moved date instead of the regular one.
- **Failure:** if the owner did not enter the move, the system follows the
  regular date. It has no external source of truth (confirmed: manual entry).

## J-009: Daylight saving change (exception, Step 1)

- Requirements: FR-013.
1. A 3-day fountain interval spans the last Sunday of October (or March).
2. **Proposal ([AD-009](../arc42/decisions/AD-009-derived-state-and-time.md)):**
   intervals are elapsed durations, so 72 hours means the due wall-clock time
   shifts by one hour. Calendar times such as "20:00 the evening before" stay
   20:00 local time on both sides of the change.
- **Outcome:** no missing or double reminder at the change. Tests cover both transitions.

## J-010: Mistaken press (correction, Step 1)

- Decided in [OD-019](../open-decisions.md) on 2026-11-15; FR-021.
1. A household member presses the wrong button; the task turns green.
2. Within 10 minutes they hold the same button for at least 2 seconds.
3. The panel publishes `home/task/{id}/undo`. The backend marks the latest
   completion as cancelled, recomputes, and publishes the previous state.
4. After 10 minutes the long press does nothing (logged). The owner can still
   cancel the completion in the database.

## J-011: Adding a new task (Step 2)

- Requirements: FR-002, FR-018, FR-030. Procedure: [OD-014](../open-decisions.md).
1. The owner inserts a task record (for example `litter`).
2. The owner adds one firmware mapping line (button pin → `litter` → LED index)
   and re-flashes or updates the panel.
3. The backend publishes `home/task/litter/state`, and the new LED shows its
   state. No backend code change is needed.

## J-012: A sensor completes a task (Step 4)

- Requirements: FR-019, FR-032.
1. The owner sets the fountain task's `source` to sensor.
2. The VL53L0X node detects a refill and publishes `home/task/fountain/done`.
3. The backend handles the event exactly like a button press (idempotent, FR-014).
