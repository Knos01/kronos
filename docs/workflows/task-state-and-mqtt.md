# Task state and MQTT contract

- Name / version: task-state-and-mqtt v1
- Status: accepted on 2026-11-15 at Step 1 start
  ([AD-003](../arc42/decisions/AD-003-generic-mqtt-topics.md), OD-005, OD-008,
  OD-010, OD-019). Items still marked **proposal** below are implementation
  details the owner may settle while coding.
- Authority: project owner
- Related requirements / journeys / ADRs: FR-003–FR-016, FR-021; J-001–J-010; AD-001, AD-003, AD-009, AD-011
- Implementation / conformance evidence: partial, in the [increment 1.3 record](../roadmap/records/step-1/increment-1.3-domain.md). The `done` topic format, the persistent QoS 1 session and the retained-message filter are tested against real Mosquitto; the duplicate window and the unknown task in handler tests with a fake store and in store tests against real PostgreSQL. One end-to-end test runs the whole backend against both: a panel press becomes one stored completion and an immediate second press is a duplicate. No QoS 1 redelivery over the broker is exercised. The retained `state` of every task is published at start-up, after each stored completion, on a one-minute tick and in full after each MQTT reconnect (2026-12-20): the refresher is tested with a fake store, publisher and clock, and `PublishState`, the start-up publish and the reconnect report against real Mosquitto; calendar tasks follow the collection calendar ([increment 1.4 record](../roadmap/records/step-1/increment-1.4-calendar.md)); the `state` of a collection task whose calendar has ended is cleared (2026-12-22, same record), against real Mosquitto; `undo` is applied by the backend (2026-12-22, [increment 1.6 record](../roadmap/records/step-1/increment-1.6-firmware.md)), tested against real PostgreSQL and Mosquitto with a test client as the panel; the backend's `status` is published on connect, on a clean stop and by the broker when the connection breaks (2026-12-22, same record), against real Mosquitto; clearing a deleted interval task's `state` is not implemented yet. The panel's firmware is written and its logic tested on the computer (2026-12-23, same record), but it has not run on a board; it does not publish the device status proposed below.

## Purpose and boundary

This contract defines the shared semantics between devices, the broker, and the
backend. It covers the task state lifecycle, done events, and retained state
messages. It is a design contract, not runtime configuration. Collection-task
due-time rules follow [OD-005](../open-decisions.md) (resolved).

## Vocabulary and data

**States** (stable IDs and payload values; accepted):

| State ID | Meaning | LED |
| --- | --- | --- |
| `up_to_date` | now < due time − yellow threshold | green |
| `due_soon` | due time − yellow threshold ≤ now < due time | yellow |
| `overdue` | now ≥ due time | red |

**Topics** (accepted):

| Topic | Publisher | Subscriber | Retained | QoS |
| --- | --- | --- | --- | --- |
| `home/task/{id}/done` | Panel, sensor nodes | Backend | no | 1 |
| `home/task/{id}/undo` | Panel | Backend | no | 1 |
| `home/task/{id}/state` | Backend only | Panel, display, others | **yes** | 1 |
| `home/device/backend/status` | Backend; the broker, as its last will | Panel | **yes** | 1 |

**Payloads** (accepted 2026-11-15): `state` carries the bare state ID
(`up_to_date`), so firmware parsing stays trivial. `done` and `undo` carry an
empty payload. `status` carries `online` or `offline`. The backend timestamps on receipt. Devices
send no clocks, which avoids depending on time sync. A JSON payload with
`nextDue` and `lastDone` can be added later for the display (Step 6) in a new
version of this contract.

`{id}` must match an existing task ID (`[a-z0-9-]+`, proposal).

## Transitions and effects

| From | Trigger | Guard | To | Effects (in order) |
| --- | --- | --- | --- | --- |
| any | effective completion | valid task, not a duplicate | `up_to_date` | 1) insert completion (transaction) 2) recompute 3) publish retained `state` 4) log `done_event_received` |
| `up_to_date` | clock reaches due time − yellow threshold | — | `due_soon` | publish retained `state`; no notification |
| `up_to_date` or `due_soon` (calendar task) | the day of the due time, from 08:00, as soon as the backend runs (OD-037) | not yet due; at most one per collection | unchanged | early notice (logged like the first message); no `state` published |
| `due_soon` or `up_to_date` | clock reaches due time | — | `overdue` | publish retained `state`; insert a notification-log row; send Telegram; mark it sent |
| `overdue` (interval task) | 19:00 daily reminder (OD-008, OD-034) | still overdue; not in quiet hours 22:00–08:00; at most one per task per day, none on the day the first message was delivered | `overdue` | reminder notification (logged as above) |
| `overdue` (calendar task) | collection day ended | OD-005 rule | next cycle's state | publish retained `state`; log the missed collection |
| any | effective `undo` | latest effective completion is less than 10 minutes old | recomputed state | 1) mark that completion cancelled (transaction) 2) recompute 3) publish retained `state` if changed 4) log `undo_event_applied`. A notification already sent is not withdrawn. |
| any | `undo` without an eligible completion | none less than 10 minutes old | unchanged | log `undo_event_ignored`; nothing persisted |

For calendar (collection) tasks, the due time is 19:00 local time the evening
before the next collection day, and the yellow threshold starts at 12:00 that
day (OD-005). The
time rules are in [AD-009](../arc42/decisions/AD-009-derived-state-and-time.md).

## Failure and concurrency semantics

- **Duplicate `done`** (double press, QoS 1 redelivery): a second `done` for the
  same task within **60 seconds** (accepted; a configurable window) of the
  latest effective completion is recorded as a duplicate or only logged. It has
  no state or notification effect.
- **Done from the chat (FR-061):** a press of a "Fatto" button, under a notification or
  the answer to `/stato` (FR-062), is an effective completion with `source = telegram`, with the effects of the first row above
  except the log event, `done_button_applied`. It does not pass through the
  broker. The button carries the due time of its period and counts only
  while that is still the task's due time; so a second press, or one on an old
  message, changes nothing, also outside the 60-second window. Within that
  window after any completion of the task, a press is a duplicate too. A press made
  while the backend is down waits at Telegram for up to a day and gets its
  receive time. Panel and chat events are handled one at a time.
- **Unknown task ID or malformed topic:** rejected and logged as `done_event_rejected`. Nothing is persisted.
- **Undo:** a retained or malformed `undo` is rejected and logged as
  `undo_event_rejected`; an unknown task has nothing to undo, so its `undo` is
  ignored. The cancelled completion no longer counts for the duplicate window,
  so a press right after an undo is a new completion. An undo brings back the
  earlier red period: its first message is not sent again. A repeated `undo`
  cancels the completion before, if that one is also less than 10 minutes old.
- **Backend offline:** the backend uses a persistent session with QoS 1
  subscriptions, so the broker queues `done` and `undo` events. On reconnect they are
  processed in arrival order with their **receive** time. Their real press time
  is earlier, which is an accepted limitation, since devices send no timestamps.
  Events queued together therefore look simultaneous. A real press, a later
  press by mistake and its `undo` in the same outage leave no completion: the
  second press counts as a duplicate, and the `undo` cancels the first. The
  task shows its earlier colour, and one more press corrects it. For the same
  reason the 10-minute limit of a queued `undo` counts from the receive times.
- **Backend status ([OD-029](../open-decisions.md)):** the backend publishes
  `online` after each connect, once it is subscribed to the events, and
  `offline` before a clean stop. If it crashes or loses the network, the broker
  publishes `offline` as its last will: at once when the connection closes,
  within about 45 seconds when it only goes silent (1.5 times the 30-second
  keep-alive). While the status is anything but `online`, also when there is
  none, the panel keeps the colours and lights one dim white LED, which belongs
  to no task. Presses still count: the broker queues them. Without a broker
  connection the panel shows only the disconnected pattern of OD-010.
  `online` says that the backend runs and has subscribed, not that its
  database answers (the health check of OD-030 does) or that the access list lets the events through:
  Mosquitto accepts a forbidden subscription without an error.
  Known limit: Mosquitto saves retained messages to disk, but not last wills.
  If the broker and the backend lose power together, the broker comes back with
  the old `online`, and it stays until the backend starts again.
- **Device offline ([OD-010](../open-decisions.md), resolved):** no offline
  queue; presses are ignored and the LEDs show a distinct disconnected pattern.
  On reconnect the device subscribes to `home/task/+/state`, and the panel also
  to `home/device/backend/status`, and gets the retained values.
- **Short and long press (proposal):** the panel publishes `done` on release of
  a press shorter than 2 seconds, and `undo` once a press reaches 2 seconds, so
  a long press never also counts as a completion (FR-021).
- **Task deleted:** the backend publishes an empty retained payload to clear `state`.
- **Calendar ended ([OD-033](../open-decisions.md)):** after the calendar's
  last valid day a collection task has no state. The backend clears its `state`
  in the same way. A device that receives an empty `state`, or none after it
  subscribes, shows the task as unknown, never as the last colour.
- **Notification delivery:** at-least-once. A log row is written before the
  send. A crash before it is marked sent means one resend on restart. A failed
  send is retried after 1 minute, then after twice as long each time, up to 15
  minutes, while the task is still red (an early notice: until the due time)
  and outside the quiet hours. A send that
  timed out or was cut off by a shutdown may have arrived, so it can come twice.
- **Calendar renewal warning (FR-060):** sent 30 and 7 days before the
  calendar's last valid day, from 08:00, in the same message as anything else
  owed then. It is recorded only after the send, and is owed until then, so a
  crash in between, or a restart while the record keeps failing, means a resend. A backend that was down on the day sends
  only the latest warning reached, with the days really left.
- **Concurrency:** a single backend instance. Completion handling and the
  scheduler serialize per task (for example a per-task mutex or a single
  coroutine actor, proposal).
- **Device availability** (proposal): devices set a last-will message on
  `home/device/{deviceId}/status` = `offline` and publish `online` on connect.
  This is used for logs only in Step 1.

## Examples and conformance

- Double press: `done`@09:00:00.2 and `done`@09:00:00.9 give one completion and one `state` publish.
- Restart: the backend stops at 08:55 and the due time is 09:00. On a 09:10
  start it publishes `overdue` and sends one notification.
- Reconnect: the panel reboots, and the retained `due_soon` arrives, turning the LED yellow.
- Crash: the backend stops unexpectedly; the broker publishes `offline`, and the panel
  adds the white LED to the colours. After the restart `online` turns it off.
- Undo: `done`@10:00, `undo`@10:04 cancels it and republishes the earlier
  state; `undo`@10:15 for a 10:00 completion is ignored.
- Collection (illustrative weekday): plastica on Monday; at 12:00 Sunday
  `collect-plastica` turns yellow, at 19:00 red with one Telegram message.

Conformance (planned): domain unit tests for every row above, an integration
test with real Mosquitto for retained delivery and QoS 1 duplicates, and a bench
check for the LEDs. None exists yet.
