# Project specification

- Product: Kronos, a home chores dashboard (repository `kronos`)
- Updated: 2026-11-13
- Baseline status: accepted by the owner on 2026-11-11 (Step 0). Items marked
  **proposal** remain proposals.
- Implementation status: none. No application, firmware, or infrastructure code exists.
- Owner/decision authority: the project owner (repository owner). The owner decides
  requirements, purchases, accounts, deployments, and merges.
- Sources: owner brief, 2026-11-09 (cited as `OB-2026-11-09`);
  owner brief, 2026-11-13 (progress and future
  expansions, cited as `OB-2026-11-13`)

This is the consolidated product baseline. Every requirement in the owner brief
is restated here with a stable ID. Statements the agent added are labeled
**proposal** and stay proposed until the owner confirms them. Unresolved points
link to the [OD register](../open-decisions.md).

## Problem, users, and success

**Problem (confirmed).** Recurring household chores get forgotten. The first two
are taking out the trash on the correct collection days and refilling the cats'
water fountain.

**Users and authority (confirmed except where marked).**

| Actor | Role | Authority |
| --- | --- | --- |
| Project owner | Builds, operates, and develops the system. | Decides scope, purchases, accounts, deployments, one-way-door changes, and anything the agents are unsure about. Reads the agents' summaries and merges one-way-door pull requests (C-003, AD-018). |
| Household members | The people who do the chores and press panel buttons. Whoever is in the Telegram group also receives the notifications. The owner is one of them. | Mark tasks done. They have no configuration authority unless the owner grants it (**proposal**). |
| Cats | Beneficiaries only. | None. |
| AI agents | Write the application code, tests, configuration, and documentation in cohesive pull requests; a reviewer agent reviews each one; they merge two-way-door changes and ask the owner about one-way doors and doubts; explain every setup step (C-003, changed 2026-12-18). | Only the authority described in [AGENTS.md](../../AGENTS.md#kronos-project-constraints); see C-003 and [OD-004](../open-decisions.md). |

**Success (confirmed intent, observable form proposed).** Step 1 is successful
when, over two weeks of real use (C-002), the trash goes out for every scheduled
collection and the fountain is refilled within its interval. The panel and
Telegram must have shown the correct state throughout. What counts as "actually
used" is [OD-015](../open-decisions.md).

A secondary goal (confirmed) is practice: the owner learns by deciding and
reading the agents' summaries rather than typing the code (C-003).

## First-release scope

The first release is roadmap **Step 1: MVP, trash and fountain**:

- One ESP32-WROOM-32 DevKitC dev board (AYWHP, CP2102, received 2026-11-13) on a breadboard, with nine buttons, nine WS2812B task LEDs, one more for the backend status ([OD-029](../open-decisions.md)), and no enclosure.
  The owner chose this board on 2026-11-11 instead of the planned ESP32-C3 Super Mini, for faster delivery.
- Nine tasks (changed at Step 1 start, 2026-11-15, OD-006): five collection tasks
  that follow the municipal collection calendar (plastica, carta, secco, umido, vetro), three
  interval tasks for emptying the kitchen bins (umido, plastica, secco), and the
  `fountain` interval task.
- A Go backend that owns the task data, states, scheduler, collection calendar,
  and Telegram notifications. It persists to PostgreSQL and talks to devices
  only through a Mosquitto MQTT broker.
- It runs on the owner's Mac during development. Production runs on a home server
  (a donated old laptop), or on the Oracle Cloud free tier as a stopgap if the
  laptop is not available at deploy time ([AD-012](../arc42/decisions/AD-012-home-server-production.md)).
- Telegram notifications go to the household's group.

Not in the first release: the PWA and its REST API, more tasks, sensors, the
enclosure, and any display. See [non-goals](#non-goals-and-deferred-work).
Whether the collection calendar work block belongs in Step 1 is
[OD-007](../open-decisions.md). The owner confirmed on 2026-11-11 that it does.

## Requirements

Status vocabulary: **confirmed** means it is stated in `OB-2026-11-09`.
**Proposal** means the agent suggested it and it is not accepted. Step references
point to the [roadmap](../roadmap.md).

### Core behavior (Step 1)

| ID | Requirement | Source / confirmation status | Acceptance condition |
| --- | --- | --- | --- |
| FR-001 | Tasks are data. Each task is a database record with `id`, `name`, `schedule type` (interval or calendar), `interval` (interval type only), `yellow threshold`, and `source` (button or sensor). | Confirmed, OB "Tasks are data". | A task's behavior is fully determined by its record and the calendar configuration. No task-specific branches exist in backend code (review check). |
| FR-002 | Adding a task requires no backend code change and no backend redeploy. | Confirmed, OB principle "No rewrites". | Insert a new task record into a running system. Its state is published on `home/task/{id}/state` without rebuilding or redeploying the backend. Whether a restart is acceptable is in [OD-014](../open-decisions.md). |
| FR-003 | Each task has exactly one of three states: up to date (green), due soon (yellow), overdue (red). | Confirmed, OB step 1. | For every task and instant, the backend computes exactly one state. The LED shows the matching colour. Exception: a collection task has no state after its calendar's last valid day (FR-060), and the panel shows it as unknown ([OD-033](../open-decisions.md)). |
| FR-004 | A task becomes due soon when the current time is within its yellow threshold before its due time. It becomes overdue at its due time. | Confirmed meaning of yellow threshold ("when the LED turns yellow"). Boundary rule confirmed by the owner on 2026-11-25: inclusive, due soon from `due time − threshold` and overdue from the due time. | Unit tests at the threshold and due instants, including across DST changes (FR-013). |
| FR-005 | Pressing a task's button marks it done and resets its timer. | Confirmed, OB step 1. | After a press, the backend records one completion and the state becomes up to date. The LED turns green while the panel is connected ([QA-001](../arc42/README.md#10-quality-requirements)). |
| FR-006 | A completion records who and when. | Confirmed, OB work plan block 2. Step 1 records `source = panel` (or `telegram`, FR-061) and `who = null`; attribution is revisited at Step 6 ([OD-009](../open-decisions.md), resolved). | Each stored completion has a timestamp and a source; `who` may be empty in Step 1. |
| FR-007 | Interval schedule: the next due time is the latest completion time plus the interval. The fountain uses this schedule, for example every 3 days. | Confirmed: "fixed interval", "timer resets". The base value for a task with no completion is a **proposal**: its creation time. | Unit tests: completion at time T gives due time T + interval. A new task is due creation time + interval. |
| FR-008 | Calendar schedule: each collection task follows the municipal waste collection calendar for the household's collection zone, entered manually as a versioned YAML configuration file, one task per waste type. | Confirmed, OB step 1 and block 4; format and per-type tasks decided in [OD-006](../open-decisions.md) on 2026-11-15. Data: the owner's private configuration. | The calendar file loads without code changes. The next collection day computed for each type matches the reference table. |
| FR-009 | Each collection task's reminder arrives the evening before its collection day: due soon from 12:00 the day before, overdue (red, with the Telegram reminder) at 19:00 the day before. A completion counts for the next upcoming collection; after the collection day the task rolls to the next one. A completion from before the calendar's first valid day (FR-060) counts for none of its collections, except on the day before a collection on that first day. | Confirmed, OB step 1; times decided in [OD-005](../open-decisions.md) on 2026-11-15. | Fixed-clock tests: yellow at 12:00 and red at 19:00 on the evening before a configured date, the roll to the next collection, and a completion from before the calendar. |
| FR-010 | A collection moved because of a public holiday is honored. | Confirmed edge case, OB tests. Representation: [OD-006](../open-decisions.md). | A configured moved date replaces the regular date. The reminder follows the moved date (test). |
| FR-011 | Telegram notifications go to one group chat with the bot, for the household members who are in it, and only when a task turns red. The one exception is the early notice of a collection (FR-066). | Confirmed, OB step 1; chat setup decided in [OD-008](../open-decisions.md) on 2026-11-15; made independent of the number of members by the owner on 2026-12-27. | A transition to overdue produces a notification. Transitions to green or yellow produce none; the early notice of FR-066 follows the clock, not a transition (test with a fake Telegram port, then a real-bot check). |
| FR-012 | Notifications escalate when a task keeps being ignored, without a flood: one message on the transition to red, then one reminder per red task per day at 19:00, from the day after the first message, nothing between 22:00 and 08:00, no resolved message. Collection tasks get the first message only, no reminders, besides the early notice of FR-066. Bound: 1 + 1 per day per task. | Confirmed, OB block 3 and edge cases; policy decided in [OD-008](../open-decisions.md) on 2026-11-15, reminder details in [OD-034](../open-decisions.md) on 2026-12-22. | A test of a task left overdue for several cycles shows at most 1 + 1 per day notifications, none in quiet hours, no reminder on the day of the first message, and none for a collection task. |
| FR-013 | All calendar and interval calculations use the Europe/Rome time zone and stay correct across daylight saving changes. | Confirmed, OB edge cases. | Tests across the spring-forward and fall-back transitions with an injected clock (AD-009). |
| FR-014 | Completion is idempotent. A double button press or a duplicate MQTT message does not create a second effective completion. | Confirmed, OB edge cases. The deduplication rule is a **proposal**: [workflow contract](../workflows/task-state-and-mqtt.md#failure-and-concurrency-semantics). | Two `done` events for the same task within the deduplication window give one effective completion and at most one state change (test). |
| FR-015 | Devices publish `home/task/{id}/done` when a task is done. Buttons and sensors use the same topic. | Confirmed, OB "Generic MQTT topics". | The backend accepts `done` from any authorized publisher for an existing task ID. |
| FR-016 | The backend publishes `home/task/{id}/state` with the retained flag, so a freshly rebooted device receives the current state immediately. | Confirmed, OB "Generic MQTT topics". | After a device reboots or reconnects, its LEDs show the backend's current state before any new state change happens (bench test, [QA-002](../arc42/README.md#10-quality-requirements)). |
| FR-017 | Devices only publish events and display received state. Due dates, states, and notifications live in the backend. | Confirmed, OB architecture. | Firmware has no schedule or due-date logic (review). |
| FR-018 | The firmware reads its button → task → LED mapping from configuration. Adding a task adds a configuration line, not logic. | Confirmed, OB "Configurable firmware". | Adding a mapping entry and re-flashing or reconfiguring binds a new button and LED without changing firmware logic (Step 2 evidence). |
| FR-019 | A task's source can switch from button to sensor without changing the backend. | Confirmed, OB tasks table and architecture. | Changing the source in the task record, plus publishing from a sensor on the same topic, needs no backend code change (Step 4 evidence). |
| FR-020 | The Step 1 tasks are `collect-plastica`, `collect-carta`, `collect-secco`, `collect-umido`, `collect-vetro`, `kitchen-umido`, `kitchen-plastica`, `kitchen-secco`, and `fountain`. Initial values: kitchen umido every 2 days, kitchen plastica every 3 days, kitchen secco every 4 days, fountain every 3 days; collection tasks yellow from 12:00 the day before. All values stay owner-tunable data. | Changed by the owner at Step 1 start on 2026-11-15 (OD-006); previously `trash` and `fountain`. Task IDs and the kitchen and fountain yellow thresholds (12 hours) are **proposals**. | All nine records exist in the deployed database and are visible in state messages. |
| FR-021 | Holding a task button for at least 2 seconds undoes that task's latest completion, if it is less than 10 minutes old. The cancelled completion is kept, marked as cancelled, and the state is recomputed. | Confirmed, owner decision on 2026-11-15 ([OD-019](../open-decisions.md)). | Tests: an undo within 10 minutes restores the previous state; an undo after 10 minutes, or with nothing to undo, changes nothing and is logged. A bench check shows a long press does not also count as a completion. |
| FR-022 | The panel clearly separates "bring out for collection" tasks from "empty the kitchen bin" tasks. | Confirmed, owner direction on 2026-11-15. On the breadboard, two visibly separate groups (**proposal**); the enclosure in Step 3 makes it permanent. | A household member can tell from the panel alone which group an LED belongs to (owner check). |
| FR-060 | The collection calendar has a validity period. Outside it no collection date is computed, and the household is warned before it ends: a Telegram message 30 days and 7 days before its last valid day, asking to load the next calendar. | Confirmed, owner direction on 2026-11-26: the municipality publishes a new calendar every year; its last valid day is part of the configuration. The message text and its delivery are Step 1 increment 1.5; the validity period is increment 1.4. | With an injected clock, no date is returned after the last valid day, and the warning is sent once at 30 days and once at 7 days before it, and not after the new calendar is loaded. |
| FR-061 | Each task in a Telegram message has a "Fatto" button that marks it done, like the panel's button. It counts only for the due period of its message. A completion made there has `source = telegram` and no person. | Confirmed, owner decision on 2026-12-26 ([OD-036](../open-decisions.md)): without the panel nothing else marks a task done, so the messages would never stop. | A press stores one completion and the state turns green. A second press, a press on an old message, or one from another chat stores nothing (tests); a press in the real group works (owner check). |
| FR-062 | The `/stato` command in the Telegram group answers with every task: its state, due time and latest completion, and a "Fatto" button to mark it done, also before it is due. A collection has the button only from yellow on, because an early press would silence its reminder. | Confirmed, owner direction on 2026-12-27, ahead of the two weeks of C-002. | The answer lists every task; a press on its button follows FR-061 for the due period shown; other chats and other messages get no answer (tests); the command works in the real group (owner check). |
| FR-063 | The `/raccolta` command in the Telegram group answers with what to bring out on each of the next 7 evenings, today's included, and names the collection day next to each evening. What is collected today comes first, in case it was forgotten. It says so when the calendar does not cover all of them, or when there is none. | Confirmed, owner request on 2026-12-27; by evening instead of by collection day since the owner's feedback of the same day. The name and the 7 evenings from today, rather than Monday to Sunday, are **proposals**. | With a fixed clock, the answer lists the evenings before the configured days, with the holiday moves, and no other (tests); the command works in the real group (owner check). |
| FR-064 | The household can find the commands without knowing them: Telegram lists them with a description when somebody types `/` in the group, and `/aiuto` (or `/help`) answers with the same list. | Confirmed, owner request on 2026-12-27. The name is a **proposal**. | The menu is published at start-up for the household's chat only, and the commands work without it (tests); the list appears in the real group (owner check). |
| FR-066 | On the day a collection has to be brought out, one early notice names it from 08:00 on, as soon as the backend runs, and before its due time. The message at the due time still comes, unless the task is done. A first message sent on the collection day says that it is late. Known limit: with collections of the same task on two days in a row, a completion on the first day counts for that day (OD-005), so the notices of the second can be missing or come although it is done. | Confirmed, owner decision on 2026-12-30 ([OD-037](../open-decisions.md)): the backend runs on a computer that can be off at 19:00. | With a fixed clock: one early notice per collection, also across a restart; none in the quiet hours, after the due time, for a task already done or for an interval task; the late message has its own heading (tests). The messages in the real group (owner check). |

### Expansions (Steps 2–8)

Each expansion starts only after the previous step works and is actually used
(C-002). Costs are approximate Amazon prices from the brief.

| ID | Requirement | Source / confirmation status | Acceptance condition |
| --- | --- | --- | --- |
| FR-030 | Add litter box, kibble, and bowls as tasks, using kit buttons and strip LEDs. Purchase: €0. | Confirmed, Step 2. Intervals given by the owner on 2026-12-27: litter box every 3 days, bowls every 2 days, buying kibble every 15 days. Task IDs (`litter-box`, `bowls`, `kibble`) and yellow thresholds (12 hours; 48 hours for kibble) are **proposals**. In Telegram since that day, ahead of the panel part. | Three new tasks work end to end with data and firmware configuration only (FR-002, FR-018). |
| FR-031 | A real panel off the breadboard: arcade buttons (pack of 10) and an enclosure. Purchase: about €12. | Confirmed, Step 3. | Every mapped task works from the enclosed panel. The breadboard is retired. |
| FR-032 | The fountain is marked done automatically after a refill, using a VL53L0X distance sensor. Purchase: about €6. | Confirmed, Step 4. Refill detection rule is open at Step 4 start. | A refill produces exactly one completion through `home/task/fountain/done` (FR-015, FR-019). |
| FR-033 | Notification when the washer or dryer finishes, using an SW-420 vibration sensor on an ESP32 already bought. Purchase: about €5, plus a board if none is spare (only one ESP32 was bought for Step 1). | Confirmed, Step 5. Fit with the task model is [OD-017](../open-decisions.md). | A finished cycle produces one notification, and a running cycle produces none. |
| FR-034 | A display showing last done and next due: an old phone running the PWA, or a 1.3" SH1106 OLED. Purchase: €0–8. | Confirmed, Step 6. The choice is open: [OD-016](../open-decisions.md). | The display shows each task's last completion and next due time, consistent with the backend. |
| FR-035 | REST API for the PWA: current state, history, who did what. Phone PWA in Svelte. | Confirmed, OB architecture and block 5. "The Svelte PWA comes later and is not the focus." Step placement is a **proposal** (Step 6): [OD-016](../open-decisions.md). | API responses match persisted completions and computed states. |
| FR-036 | Office presence turns lights and monitors on and off automatically, using an LD2410C mmWave sensor on another ESP32. Purchase: about €8, plus a board. Mac monitors are handled by a small Mac agent that receives the MQTT message and runs `pmset displaysleepnow`, without a smart plug. | Confirmed, Step 7. Which lights, and how: [OD-018](../open-decisions.md). | Absence turns the monitors off through the Mac agent. Lights behave as decided in OD-018. |
| FR-037 | Kibble is tracked automatically, using a 5 kg load cell with an HX711. Purchase: about €8. | Confirmed, Step 8. Detection rule is open at Step 8 start. | A refill or low-kibble condition updates the kibble task through the generic topics. |

### Future expansions (OB-2026-11-13, Steps 9 to 14)

The owner's 2026-11-13 brief restates the chore goals and adds home control,
a voice assistant, more monitoring, and automations. These requirements are
**confirmed as owner needs**. Since 2026-11-25 they are placed in Steps 9 to 14
of the [roadmap](../roadmap.md) ([OD-024](../open-decisions.md)). Several conflict with accepted decisions
and are blocked on [OD-021](../open-decisions.md)–[OD-025](../open-decisions.md).

Already covered by existing IDs (the brief reconfirms them): at-a-glance
states (FR-003), one physical action (FR-005), collection calendar (FR-008),
notifications to the household (FR-011), who and when (FR-006, open in OD-009),
new chores without changes (FR-002), fountain level (FR-032), kibble (FR-037),
washer and dryer (FR-033), office lights and monitors (FR-036).

| ID | Requirement | Source / confirmation status | Acceptance condition |
| --- | --- | --- | --- |
| FR-040 | Blinds and lights are controllable from one place, replacing Alexa. | Confirmed, OB-2026-11-13 "Home control". Devices and platform: [OD-022](../open-decisions.md). | Every blind and light the owner lists can be operated from Kronos, and Alexa is no longer needed for them. |
| FR-041 | Dedicated panel buttons trigger whole-home actions, such as "all blinds down" or "all lights off". | Confirmed, OB-2026-11-13. | One press runs the named action on every included device. |
| FR-042 | Users talk to the home: push-to-talk first, a wake word later. | Confirmed, OB-2026-11-13 "Voice assistant". Stack: [OD-023](../open-decisions.md). | A push-to-talk request is understood and answered; the wake word is a later increment. |
| FR-043 | Voice answers questions such as "what do we have to do today?", reminders, and calendar events. | Confirmed, OB-2026-11-13. Calendar source: [OD-025](../open-decisions.md). | Answers match the backend's task states and the chosen calendar. |
| FR-044 | Simple voice commands respond as fast as Alexa does today and always target the right device. | Confirmed, OB-2026-11-13. A numeric latency target is not set ([OD-023](../open-decisions.md)). | Measured latency meets the agreed target; a fixed command set always maps to the same device (evaluation gate, C-011). |
| FR-045 | Music playback is reliable by voice. | Confirmed, OB-2026-11-13. Speaker and music service unknown ([OD-023](../open-decisions.md)). | Agreed playback commands succeed across an agreed test set. |
| FR-046 | Leaks under appliances and sinks trigger an immediate alert. | Confirmed, OB-2026-11-13 "Monitoring and alerts". | A wet sensor produces an alert within an agreed time. |
| FR-047 | Open windows and doors are detectable, with a warning when leaving home. | Confirmed, OB-2026-11-13. "Leaving home" detection is undefined ([OD-022](../open-decisions.md)). | Opening a monitored window changes its state; leaving with one open produces a warning. |
| FR-048 | Temperature and humidity are visible per room, with mould-risk warnings. | Confirmed, OB-2026-11-13. Mould-risk rule not defined. | Each monitored room shows current values; the agreed rule produces a warning. |
| FR-049 | Office air quality prompts when to ventilate. | Confirmed, OB-2026-11-13. Sensor and threshold not defined. | Crossing the agreed threshold produces one prompt. |
| FR-050 | Litter box usage is tracked, with alerts on sudden changes. | Confirmed, OB-2026-11-13. Extends the Step 2 litter box task (FR-030); detection method not defined. | Visits are counted; a change beyond the agreed rule produces an alert. |
| FR-051 | Terrace plant reminders reflect actual soil moisture. | Confirmed, OB-2026-11-13. Fits the task model with a sensor source (FR-019). | A dry reading makes the plant task due; watering resets it. |
| FR-052 | Heating pauses in a room when a window is open. | Confirmed, OB-2026-11-13 "Automations". Heating system unknown ([OD-022](../open-decisions.md)). | Opening a window pauses that room's heating within an agreed time; closing resumes it. |
| FR-053 | Blinds adjust automatically to sun and temperature. | Confirmed, OB-2026-11-13. Rule not defined. | Blinds follow the agreed rule and can be overridden manually. |
| FR-054 | A morning briefing summarises weather, calendar, and today's chores. | Confirmed, OB-2026-11-13. Channel, time, and sources: [OD-025](../open-decisions.md). | One briefing per day at the agreed time with the three parts. |
| FR-055 | Notifications are contextual, for example "plastic collection tomorrow". | Confirmed, OB-2026-11-13. For trash this refines FR-009 and supports the OD-005/OD-006 proposal that the reminder names the waste type. Messages due at the same time are grouped into one ([OD-032](../open-decisions.md), 2026-12-22) and written in Italian ([OD-035](../open-decisions.md), 2026-12-22). | The trash reminder names the waste types due. |
| FR-056 | A household member can ask Kronos in Telegram, in plain language, what is due and mark a task done; the assistant also writes the morning briefing (FR-054). It runs on an AWS Bedrock agent whose actions go through the backend, with a guardrail, and asks for confirmation before changing anything. | Confirmed, owner direction on 2026-11-18. Prototype first ([EXP-003](../experiments/EXP-003-bedrock-agent-prototype.md)); the step comes after Step 1 is in use (placement: [OD-024](../open-decisions.md)). Design: [AD-015](../arc42/decisions/AD-015-aws-with-terraform.md). | Agreed evaluation set passes (C-011); no action without confirmation; answers only from backend data. |
| FR-057 | When a task keeps being postponed, Kronos suggests a new interval or day in Telegram. The household decides; Kronos never changes a schedule by itself. | Confirmed, owner direction on 2026-11-25 (Step 9). The rule and the way a suggestion is accepted are open: [OD-026](../open-decisions.md). | With an injected clock and a stored history, a task that turned red in the agreed share of recent cycles produces one suggestion with its evidence, a task on time produces none, and no suggestion repeats inside the agreed period. |
| FR-058 | The owner's robot vacuum is part of Kronos: a finished cleaning run completes a task, its consumables (filter, brushes, dust bin) are interval tasks, and Kronos can start a cleaning. | Confirmed, owner direction on 2026-11-25 (Step 14, last in the order). The integration path is open: [OD-027](../open-decisions.md). | A finished run produces one completion through `home/task/{id}/done`, and a consumable task resets when the owner replaces the part. Starting a cleaning from Kronos is a later increment. |
| FR-059 | The panel enclosure and the sensor housings are 3D-printed. The agent produces the STL files for the owner's resin printer (opened in Chitubox) and plastic printer (PLA). The owner reviews the final model in the slicer. | Confirmed, owner direction on 2026-11-25. Applies to Step 3 and to the sensor steps (4, 5, 7, 8). | Each printed part has an STL in the repository and a recorded test fit. Adding a task adds or reuses a module and does not redesign the whole enclosure (C-008). |

## Domain rules and authority

Terms are defined in the [glossary](glossary.md). The state lifecycle and MQTT
contract are specified in the
[task state and MQTT contract](../workflows/task-state-and-mqtt.md) (proposed).

- **Single source of truth (confirmed, FR-017):** the backend owns tasks,
  completions, schedules, calendar, states, and notifications. Devices hold only
  their mapping configuration and the last retained state they received.
- **Derived state (proposal, [AD-009](../arc42/decisions/AD-009-derived-state-and-time.md)):**
  a task's state is computed from its record, its latest effective completion,
  the calendar, and the current time. It is not edited directly.
- **Exactly one state per task at any instant** (FR-003), except a collection
  task whose calendar has ended, which has none (OD-033). The order is up to
  date → due soon → overdue as time passes. Only a completion moves a task back
  to up to date.
- **Completion ownership:** a completion is a fact created only from a valid
  `done` event for an existing task. Events for unknown task IDs are rejected and
  logged (**proposal**).
- **Collection semantics (resolved, [OD-005](../open-decisions.md)):** each
  collection task is due at 19:00 the evening before its collection day, due
  soon from 12:00 that day, and overdue at 19:00, which triggers the Telegram
  reminder naming the waste type. A completion counts for the next upcoming
  collection of the same calendar (FR-009). Once the collection day ends, the task rolls to the next one.
- **Corrections ([OD-019](../open-decisions.md), resolved):** a long press of at
  least 2 seconds undoes the latest completion if it is less than 10 minutes
  old (FR-021). Older mistakes are fixed by the owner in the database.
- **Configuration authority:** only the owner changes tasks, calendar, firmware
  mappings, and credentials (**proposal**).

## Journeys and failure behavior

See [user journeys](user-journeys.md): normal fountain and trash cycles,
overdue notification, ignored tasks, duplicate presses, panel reboot or offline,
backend restart or outage, holiday moves, DST transitions, mistaken presses,
adding a task, and sensor completion.

Failure behavior is summarized below; the proposals are marked.

- **Unknown task ID or malformed payload:** ignored, no completion, warning logged (**proposal**).
- **Panel offline ([OD-010](../open-decisions.md), resolved):** no offline
  queue. Presses while disconnected are ignored, and the LEDs show a distinct
  "disconnected" pattern until reconnect. Retained state then restores colours (FR-016).
- **Backend down:** the broker keeps the last retained state, so LEDs may be
  stale. One dim white LED says so ([OD-029](../open-decisions.md), resolved). Presses during the outage are lost unless the broker queues them for
  the backend's persistent session (**proposal**: QoS 1 with a persistent
  backend session; see the [workflow contract](../workflows/task-state-and-mqtt.md#failure-and-concurrency-semantics)).
- **Telegram unavailable:** retry with backoff without blocking state publishing,
  and log the failure. A notification is not repeated once delivered (**proposal**).

## Data and integrations

| Data | Owner / location | Sensitivity | Notes |
| --- | --- | --- | --- |
| Task records, calendar configuration | Owner; PostgreSQL and configuration (format: [OD-006](../open-decisions.md)) | Low. The real calendar reveals the town, so it stays in private configuration and only a fictional example is committed (OD-020). | Changed by the owner only. |
| Completions (who, when) | Backend; PostgreSQL | Personal: household routine and presence patterns | Retention and backup: [OD-012](../open-decisions.md). |
| Telegram bot token, chat IDs | Owner; secret configuration, never committed | Secret | Created by the owner in Telegram, not by agents. |
| MQTT credentials, Wi-Fi credentials | Owner; device and broker secrets, never committed | Secret | See [AD-011](../arc42/decisions/AD-011-broker-exposure-and-security.md). |
| Presence (Step 7), appliance events (Step 5) | Backend | Personal: occupancy | Introduced only in those steps. |

Integrations (confirmed): MQTT through Mosquitto, Telegram Bot API, PostgreSQL,
and later a REST API for a Svelte PWA. A Mac agent is added for Step 7.
Hosting is the owner's Mac in development, then a home server, with the Oracle
Cloud free tier as a possible stopgap (AD-012). Accounts (Telegram bot, Oracle
Cloud if used) are created and owned by the owner.

## Quality requirements

Measurable scenarios `QA-001`–`QA-010` are in
[arc42 section 10](../arc42/README.md#10-quality-requirements). The owner-stated
qualities are fast physical completion ("a second"), correct state after a
reboot, idempotency, DST correctness, no notification floods, zero server cost,
and growth without rewrites.

## Constraints and confirmed decisions

| ID | Constraint | Source |
| --- | --- | --- |
| C-001 | Low budget. Buy only what the current step needs. Planned Step 1 cost was about €30 (ESP32-C3 Super Mini ×3 about €13, breadboard kit about €8, 1 m WS2812B strip about €9, reused USB charger and cable €0). **Actual Step 1 order (owner, 2026-11-11), chosen for faster delivery:** ESP32-WROOM-32 38-pin USB-C dev board ×1 €11.99, ZHITING electronics starter kit €17.99, BTF-LIGHTING WS2812B 1 m 60 LEDs/m IP30 €18.99; total €48.97, about €19 over plan. Only one ESP32 was bought, so sensor steps add a board each. Each expansion costs €0–8 (Step 3 is listed at about €12). The planned total was about €75 over time. Prices are checked at purchase. | Confirmed; actual order recorded 2026-11-11 |
| C-002 | Incremental. Add a piece only when the previous one works and is actually used. Two weeks of real use after Step 1 before expanding. | Confirmed. Exception by the owner on 2026-12-27, while the panel cannot be tested: `/stato` (FR-062), `/raccolta` (FR-063), `/aiuto` (FR-064) and the Telegram part of the three cat tasks (FR-030) come first. |
| C-003 | **Changed 2026-12-18 by owner direction:** agents develop the project; a reviewer agent reviews every pull request; agents merge reversible (two-way-door) changes and the owner decides and merges one-way doors, gets a summary of every choice, and is asked whenever the agents are unsure ([AD-018](../arc42/decisions/AD-018-agent-development-process.md)). From 2026-11-15 to 2026-12-18 the owner decided every choice and reviewed every short pull request. The code must be easily readable and maintainable by anyone. For tool setup, the agent explains every step the owner must take. Rules: [AGENTS.md](../../AGENTS.md#kronos-project-constraints). History: the 2026-11-09 brief asked for hand-written code with AI as an after-the-fact reviewer, clarified the same day to allow agent code on explicit request ([OD-004](../open-decisions.md)). | Confirmed; changed 2026-11-15 and 2026-12-18 |
| C-004 | **Changed 2026-12-18 by owner direction:** the backend uses the language that best balances low resources, readability, and mature libraries: **Go** ([AD-017](../arc42/decisions/AD-017-go-backend.md)). History: Kotlin with Ktor on 2026-11-15 ([AD-007](../arc42/decisions/AD-007-backend-framework.md)), then Spring Boot on 2026-11-18 ([AD-014](../arc42/decisions/AD-014-spring-boot-backend.md)). | Confirmed |
| C-005 | No hosting fees. Development runs on the owner's Mac or Windows PC (AD-013); production on a home server (donated old laptop), whose electricity is an accepted running cost, with the Oracle Cloud free tier at €0 as a stopgap. [AD-012](../arc42/decisions/AD-012-home-server-production.md), [AD-010](../arc42/decisions/AD-010-hosting-path.md). Since 2026-11-18: small AWS usage for backups and the Bedrock assistant is accepted, a few euros a month at most, guarded by a budget alarm ([AD-015](../arc42/decisions/AD-015-aws-with-terraform.md)). | Confirmed; amended 2026-11-14 (OD-021) |
| C-006 | Technology named by the owner: ESP32 microcontrollers (brief: ESP32-C3 Super Mini; Step 1 panel: ESP32-WROOM-32, owner choice 2026-11-11), WS2812B LEDs, MQTT with Mosquitto, PostgreSQL, Telegram bot, Docker Compose for the local setup, Svelte PWA later. Backend libraries follow AD-017 since 2026-12-18 (earlier: JUnit, MockK, Exposed or JPA). Firmware is ESPHome or Arduino C++ to start; Rust with esp-rs possibly later. Step 1 uses Arduino C++ with PlatformIO (AD-006, 2026-11-15). Added 2026-11-18: AWS (Bedrock, S3) managed with Terraform (AD-015); since 2026-12-18 the provider and tools are re-evaluated on merit at the steps that need them. | Confirmed |
| C-008 | Modular: each capability ships on its own, and no later module requires redoing earlier ones. Restates and extends "no rewrites". | Confirmed, OB-2026-11-13 |
| C-009 | Incremental budget: small spend per step. The full system with home control and voice is about €150–200 extra, spread over time. This raises the earlier planned total of about €75; each step's spend is still set when the step is planned. | Confirmed, OB-2026-11-13 |
| C-010 | Always available: core functions keep working when the personal computer (the Mac) is off. Met by an always-on production host (AD-012); not met while the stack runs on the owner's PC (since 2026-12-26). | Confirmed, OB-2026-11-13 |
| C-011 | Reliable and predictable: the same request always produces the same action. Applies to voice in particular (FR-044), and any model-based component needs evaluation gates. | Confirmed, OB-2026-11-13 |
| C-012 | Privacy-conscious: household data stays at home wherever practical; voice processing at home is preferred, with minimal running costs. Production moves to a home server; notification text through Telegram's cloud is accepted (OD-021, [AD-012](../arc42/decisions/AD-012-home-server-production.md)). The Bedrock assistant sends task names, states, and questions to AWS in an EU region; accepted by the owner on 2026-11-18 (AD-015). | Confirmed, OB-2026-11-13 |
| C-007 | Architecture decisions named by the owner: tasks as data, generic MQTT topics, WS2812 LEDs, configurable firmware, and devices that only publish events. [AD-001](../arc42/decisions/AD-001-event-only-devices.md)–[AD-005](../arc42/decisions/AD-005-configurable-firmware.md). | Confirmed |

## Non-goals and deferred work

**Deferred, with roadmap step:** more tasks (Step 2); the enclosure and arcade
buttons (Step 3); sensors (Steps 4, 5, 7, 8); the display, PWA, and REST API
(Step 6, **proposal**); Rust firmware (unscheduled).

**Non-goals for Step 1 (proposal unless confirmed):**

- No PWA, web UI, or REST API (confirmed: "comes later and is not the focus").
- No multi-household or multi-user accounts, and no public sign-up.
- No offline completion queue on the panel ([OD-010](../open-decisions.md)).
- No automatic import of the municipal calendar. It is entered manually (confirmed).
- No undo other than the panel long press ([OD-019](../open-decisions.md), FR-021).
- No high availability. One backend instance is acceptable.
- No code merged without agent review and green CI; one-way doors need the owner (C-003, AD-018).

## Open questions and acceptance

Decisions due at **Step 0 exit**: all resolved (OD-004 on 2026-11-09; OD-001,
OD-002, OD-003, OD-007, OD-011 on 2026-11-11). Licensing is OD-020.
Decisions due at **Step 1 start**: all resolved on 2026-11-15 (OD-005,
OD-006, OD-008, OD-009, OD-010, OD-013, OD-019; AD-003 details, AD-006–AD-009).
The 2026-11-13 expansion brief added OD-021 (where the system runs; resolved
2026-11-14 by AD-012) and OD-022–OD-025 (home control, voice, placement,
calendar and weather sources).
See the [OD register](../open-decisions.md) for all owners and deadlines.

**Review method (proposal):** the owner reads this specification, the roadmap,
and the OD register on the `docs/project-baseline` branch. The owner then answers
the Step 0 exit decisions, and the agent records each answer with its date.

Owner acceptance: recorded on 2026-11-11. The owner reviewed this baseline and
accepted it as written, in the initialization conversation. Scope: the requirements,
constraints, first-release scope, and non-goals above. Limits: items labeled
**proposal** and open ODs or proposed ADRs are not accepted by this, and Step 1
has not been started.
