# Architecture

- Architecture status: target architecture accepted by the owner as the baseline on
  2026-11-11. Proposed ADRs inside it remain proposed.
- Current system: a Go backend (`backend/`) that reads its settings, task
  file and collection calendar, migrates PostgreSQL, stores the `done` presses
  it receives over MQTT, once per press, and publishes every task's retained
  state, and notifies the household on Telegram; the panel's firmware
  (`firmware/`), which compiles and has not run on a device yet; local Mosquitto and
  PostgreSQL in `infra/`; and a Python documentation checker. Nothing is
  deployed.
- Target application architecture: event-only ESP32 devices, an MQTT broker,
  and a Go backend that owns all task state, with PostgreSQL and Telegram
- Related: [product baseline](../product/project-specification.md),
  [roadmap](../roadmap.md), [ADRs](decisions/README.md),
  [task state and MQTT contract](../workflows/task-state-and-mqtt.md)

Every view below describes the **target** unless it is labeled **current**. ADR
statuses are recorded in the [ADR index](decisions/README.md). An accepted ADR
is not implementation evidence.

## 1. Introduction and goals

Kronos keeps a household from forgetting recurring chores. A physical button
marks a task done in a second, LEDs show each task's state, and the phone
receives Telegram notifications when a task turns red. Requirements are in the
[specification](../product/project-specification.md).

**Stakeholders:** the project owner (builder, operator, decision authority) and
the household members (users and notification recipients). AI agents write
the code and documentation; a reviewer agent reviews each pull request, and the
owner decides one-way doors and anything the agents are unsure about (C-003,
changed 2026-12-18, AD-018).

**Prioritized quality goals** (scenarios in [section 10](#10-quality-requirements)):

1. **Correct state:** the right colour at the right time, including DST
   changes, holiday moves, reboots, and restarts (QA-002, QA-004, QA-006).
2. **Trustworthy notifications:** notify on red, never flood, never silently
   drop (QA-005).
3. **Growth without rewrites:** a new task or sensor is a data or configuration
   change (QA-008).
4. **Near-zero cost:** a small hardware budget (€48.97 actually spent on Step 1)
   and €0 for the server (QA-007).
5. **Readable and reviewable:** a simple, conventional Go design that anyone
   can read, delivered in cohesive pull requests with a diagram and a list of
decisions (C-003, C-004).

## 2. Architecture constraints

**Binding (owner-stated, see the
[constraints table](../product/project-specification.md#constraints-and-confirmed-decisions)):**

- Go backend (C-004, AD-017).
- MQTT with Mosquitto between devices and backend, PostgreSQL for persistence,
  and a Telegram bot for notifications. The Svelte PWA comes later (C-006).
- ESP32 devices with WS2812B LEDs: an ESP32-WROOM-32 dev board for the Step 1
  panel (owner choice, 2026-11-11), with ESP32-C3 Super Minis planned for sensor
  nodes. Firmware is ESPHome or Arduino
  C++ to start (C-006).
- Devices publish events only, and logic lives in the backend (C-007, AD-001).
- No hosting fees: the Mac in development, then a home server, with the Oracle
  Cloud free tier as a stopgap (C-005, AD-012).
- Hardware budget: about €30 planned, €48.97 actually spent on Step 1, then €0–8
  per expansion (C-001).
- Agents write the code and a reviewer agent reviews it; the owner decides
  one-way doors and doubts. Readability and maintainability come first
  (C-003, AD-018).
- Tests use Go's `testing` package and testcontainers-go (AD-017).

**Derived constraints (proposal):**

- Single backend instance. No clustering or HA (cost and simplicity).
- Must run on one Oracle Always Free VM alongside Mosquitto and PostgreSQL.
  Memory use must fit the chosen shape. The shape is not chosen yet (AD-010,
  EXP-002).
- ESP32 limits: 2.4 GHz Wi-Fi only; 3.3 V logic driving 5 V WS2812B data; boot
  strapping pins (GPIO 0, 2, 5, 12, 15) and input-only pins without pull-ups
  (GPIO 34–39) must not be used for the LED or unpulled buttons (see
  [risks](#11-risks-and-technical-debt)).

## 3. Context and scope

```mermaid
flowchart LR
  HM["Household members"] -- press --> PANEL["Panel (ESP32)"]
  PANEL -- "LED colours" --> HM
  SENS["Sensor nodes (Steps 4, 5, 7, 8)"]
  subgraph Kronos["Kronos system boundary"]
    BROKER["MQTT broker"]
    BACKEND["Go backend"]
    DB[("PostgreSQL")]
  end
  PANEL <-- "done / retained state" --> BROKER
  SENS -- "done / events" --> BROKER
  BROKER <--> BACKEND
  BACKEND <--> DB
  BACKEND -- "Bot API (HTTPS)" --> TG["Telegram"]
  TG -- notifications --> HM
  BACKEND -- "Calendar API (HTTPS)" --> GC["Shared Google calendar (optional)"]
  GC -- "alerts, widget" --> HM
  PWA["Phone PWA (Step 6)"] <-- "REST API" --> BACKEND
  OWNER["Owner"] -- "tasks, calendar, config" --> DB
  MAC["Mac agent (Step 7)"] <-- MQTT --> BROKER
```

| Partner | Exchanged information | Data authority / trust |
| --- | --- | --- |
| Household members | Button presses on the panel and under Telegram messages; LED colours; Telegram messages and the `/stato`, `/raccolta` and `/aiuto` commands | Trusted home users; no authentication on physical buttons; in Telegram, whoever is in the household's group |
| Panel and sensor nodes | `done` events out, retained `state` in | Untrusted network clients; authenticate to the broker (AD-011) |
| Telegram | Notification messages out; the menu of commands out (FR-064); presses of their buttons and the `/stato`, `/raccolta` and `/aiuto` commands in, over a connection the backend opens (FR-061–FR-064) | External service; bot token is a secret owned by the owner |
| Google Calendar | Events with the name and time of the tasks out, into one shared calendar; the names of its own events in; off without its settings (FR-065, AD-020) | External service; the key of the service account is a secret owned by the owner |
| Owner | Task records, calendar configuration, firmware mappings, credentials | Sole configuration authority |
| Phone PWA (later) | State, history, completions over REST | Authentication and exposure: OD-016 |
| Mac agent (Step 7) | Presence commands over MQTT | Runs on the owner's Mac; scope in OD-018 |

**Outside the system:** the GitHub repository, CI, development tools, the
the municipality (its calendar is copied manually and has no integration),
Amazon purchases, and the Oracle Cloud account itself.

## 4. Solution strategy

| Goal / constraint | Strategy | Decision |
| --- | --- | --- |
| Correct state after any reboot or restart | The backend computes state from persisted facts and the clock, and publishes it **retained**. Devices are stateless displays. | [AD-001](decisions/AD-001-event-only-devices.md), [AD-003](decisions/AD-003-generic-mqtt-topics.md), [AD-009](decisions/AD-009-derived-state-and-time.md) |
| Growth without rewrites | Tasks are records. Topics are generic by task ID. Firmware mapping is configuration. Sensors reuse the `done` topic. | [AD-002](decisions/AD-002-tasks-as-data.md), [AD-003](decisions/AD-003-generic-mqtt-topics.md), [AD-005](decisions/AD-005-configurable-firmware.md) |
| Few pins, cheap hardware | One WS2812B data pin for all LEDs | [AD-004](decisions/AD-004-ws2812-leds.md) |
| DST and holiday correctness | Store instants in UTC, compute in Europe/Rome with an injected clock, and keep schedule calculation as pure domain functions | [AD-009](decisions/AD-009-derived-state-and-time.md) |
| Idempotency | Deduplicate `done` events per task within a window. The state is a function of facts, so recomputing is safe. | [Workflow contract](../workflows/task-state-and-mqtt.md) |
| No hosting fees, data at home | Docker Compose locally, then the same containers on a home server (Oracle Always Free as a stopgap) | [AD-012](decisions/AD-012-home-server-production.md), [AD-010](decisions/AD-010-hosting-path.md) |
| Internet-facing broker safety | TLS, per-client credentials, and topic ACLs | [AD-011](decisions/AD-011-broker-exposure-and-security.md) |
| Readable Go | Domain package with no I/O; packages for MQTT, database, Telegram, and configuration, wired in `cmd/kronos` | [AD-017](decisions/AD-017-go-backend.md) |

## 5. Building-block view

```mermaid
flowchart TB
  subgraph backend["Go backend (single process)"]
    DOM["domain: Task, Schedule, Completion, TaskState, StateCalculator, CollectionCalendar"]
    APP["application: CompletionService, StateScheduler, NotificationPolicy"]
    MQ["adapter: MQTT in/out"]
    PER["adapter: persistence"]
    TGA["adapter: Telegram"]
    CFG["adapter: calendar config loader"]
    API["adapter: REST API (Step 6)"]
    CLK["port: Clock"]
  end
  MQ --> APP
  APP --> DOM
  APP --> PER
  APP --> TGA
  APP --> MQ
  CFG --> DOM
  API --> APP
  APP --> CLK
```

| Component | Responsibility / interface | Dependencies / data owner | Current vs target |
| --- | --- | --- | --- |
| Domain core | `Task`, `Schedule` (interval or calendar), `Completion`, `TaskState` sealed class (`UpToDate`, `DueSoon`, `Overdue`), and a pure state calculation `(task, latestCompletion, calendar, now) → state + nextDue` | No framework or I/O. Owns the business rules. | Partial: `backend/internal/domain` has the states, the interval schedule, `CurrentState` for interval and calendar tasks, duplicate completion and the collection rules (days, holiday moves, evening-before due time, validity period); the calendar file is read by `internal/config` |
| Collection calendar | Answers "next collection day(s) after instant X" for the trash task, including holiday moves | Loaded from owner configuration (OD-006) | Current: `config.LoadCalendar` reads the YAML file, and `domain.CollectionRules` and `CollectionSchedule` answer the next collection, including holiday moves; `kronos check` (`internal/check`) validates the files and prints the next collections without database or broker (OD-031) |
| Completion service | Validates `done` events, deduplicates, persists the completion, triggers a recompute | Persistence, domain | Partial: `mqtt.DoneHandler` validates, deduplicates and persists, `mqtt.UndoHandler` cancels a completion less than 10 minutes old (FR-021), and both ask `state.Refresher` to recompute |
| State scheduler | Coroutine loop that recomputes states periodically or at the next transition, publishes changed retained states, and asks the notification policy what to send | Clock, MQTT out, notification policy | Partial: `state.Refresher` recomputes at start-up, after each completion and every minute, and publishes changed states of every task, clearing the state of a collection task once its calendar has ended (OD-033); the notification policy is target |
| Notification policy | Decides which notifications are owed (overdue transition, escalation per OD-008), records them as sent, and prevents duplicates | Persistence (notification log), Telegram port | Partial: `domain.NotificationPolicy` decides what is owed (OD-008) and the calendar renewal warnings (FR-060), `store` keeps the notification log with a unique key per message, and `notify.Notifier` records what is owed, sends it as one grouped message (OD-032) and retries with backoff; `cmd/kronos` checks every minute; the renewal warnings go in the same message and are recorded in their own table |
| MQTT adapter | Subscribes to `home/task/+/done` and `home/task/+/undo`, and publishes `home/task/{id}/state` and its own `home/device/backend/status` retained | Eclipse Paho for Go (AD-017) | Partial: `backend/internal/mqtt` subscribes to `done` and `undo` with a persistent QoS 1 session and publishes retained `state` with QoS 1, again in full after a reconnect; clearing the state of a deleted task is target |
| Persistence adapter | Tasks, completions, notification log; schema migrations | PostgreSQL; pgx and goose (AD-017) | Partial: `backend/internal/store` with tasks, completions, the notification log (migration `00002`), the renewal warnings sent (migration `00003`), the undone completions (migration `00004`) and migrations applied at start-up |
| Telegram adapter | Sends one message with its "Fatto" buttons to the household's chat, and asks Telegram for the presses and the commands by long polling (FR-061–FR-064); at start-up it publishes the menu of commands; the notifier retries, `notify.ButtonHandler` stores the completions, and `notify.StatusReport` and `notify.CollectionReport` write the answers to the commands | Bot token and chat ID (secrets) | Partial: `backend/internal/telegram`, tested against a local HTTP server, and with the real bot by hand: the sending (2026-12-22) and one button (2026-12-26) |
| Shared calendar | Decides which events the tasks need (`agenda`) and writes them to Google (`googlecalendar`); keeps no state of its own | Service account key (secret) | Partial: `backend/internal/agenda` and `backend/internal/googlecalendar`, tested against a local HTTP server; not yet run against Google |
| Panel firmware | Reads mapping config, publishes `done` on press (debounced), and sets LEDs from retained state | Arduino C++ with PlatformIO (AD-006) | Partial: `firmware/lib/panel` holds the logic (debounce, short and long press, colours, disconnected and backend status), tested on the computer; `firmware/src/main.cpp` adds Wi-Fi, MQTT and the LEDs, and `firmware/include/config.h` the mapping. It compiles and has not run on a board yet |
| REST API + Svelte PWA | Current state, history, who did what | Application layer | Target (Step 6, proposal) |
| Mac agent | Subscribes to a presence topic and runs `pmset displaysleepnow` | Mac, broker | Target (Step 7) |

Dependency direction: adapters → application → domain. The domain never
imports framework, MQTT, database, or Telegram types (AGENTS.md rule).

## 6. Runtime view

Detailed semantics are in the
[task state and MQTT contract](../workflows/task-state-and-mqtt.md).

**Button completion (J-001, J-005):**

```mermaid
sequenceDiagram
  participant P as Panel
  participant B as Broker
  participant K as Backend
  participant D as PostgreSQL
  P->>B: PUBLISH home/task/fountain/done (QoS 1)
  B->>K: deliver
  K->>K: validate task id, dedupe window
  K->>D: INSERT completion (transaction)
  K->>K: recompute state with Clock
  K->>B: PUBLISH home/task/fountain/state "up_to_date" (retained)
  B->>P: deliver
  P->>P: LED green
```

**Time-driven transition and notification (J-003, J-004):** the scheduler wakes
(proposal: every minute, or at the earliest next transition). It computes states,
publishes only changed states, and for each task newly overdue asks the
notification policy. The notifier writes a notification-log row for each task **before**
calling Telegram, sends one message for everything owed (OD-032), then marks the
rows delivered. An undelivered first message is sent later while the task stays
red for the same due time; an undelivered reminder only on its own day. A crash between the two steps can produce at
most one resend after restart. This is the accepted direction of the trade-off
if the owner agrees (at-least-once delivery, rare duplicate). The alternative
(at-most-once) can lose reminders.

**Reconnect (J-006):** the panel connects and subscribes to `home/task/+/state`.
The broker delivers the retained messages, and the LEDs update. With an MQTT
last will (proposal), the backend can log panel availability.

**Backend restart (J-007):** while the backend is not running,
`home/device/backend/status` reads `offline`, published by the backend at a clean
stop or by the broker as its last will (OD-029). On start the backend loads tasks and the calendar, recomputes
all states, republishes them retained, reconciles owed notifications against
the log, and resumes its persistent MQTT session to receive queued `done` events.

## 7. Deployment view

**Current:** nothing is deployed in production. The development stack below can
also run the backend in a container ([runbook](../operations/local-stack.md)).

**Target, development (Step 1, increments 1.2–1.6):**

| Node | Runs | Notes |
| --- | --- | --- |
| Development machine (Mac or Windows PC, AD-013) | Docker Compose from `infra/`: Mosquitto (login and ACLs), PostgreSQL (localhost only). Backend from the IDE or a container. | LAN only. The panel connects over home Wi-Fi to the machine's LAN address. |
| Panel (ESP32-WROOM-32 dev board) | Firmware | USB-C power from a reused charger; LEDs powered from the board's 5 V (VIN) pin |

**Target, production (AD-012):** a home server (a donated old laptop, not yet
available) on the home LAN runs Mosquitto, PostgreSQL, and the backend. The
broker is not exposed to the internet; only outbound traffic (Telegram) leaves.
Backups go off the device (OD-012).

**Interim production, only if the home server is not available at increment 1.7:**

| Node | Runs | Notes |
| --- | --- | --- |
| Oracle Cloud Always Free VM (shape and region not chosen; EXP-002) | Mosquitto, PostgreSQL, backend (containers, proposal) | Public IP. Only the MQTT TLS port is exposed, plus SSH restricted to the owner (AD-011). PostgreSQL is not exposed. |
| Home network | Panel and sensor nodes | Outbound connection to the broker over the internet with TLS |
| Owner's Mac | Mac agent (Step 7) | Connects to the same broker |
| AWS, EU region (AD-015) | S3 bucket for encrypted backups; Bedrock agent and guardrail (FR-056, later); budget alarm | No Kronos service runs there. Managed with Terraform. |

Secrets (Telegram token, chat IDs, MQTT passwords, Wi-Fi credentials) live in
untracked environment or secret files on each node, never in Git. Backups
(OD-012): the local stack copies its database every day into a folder of the
owner; no off-device copy is built yet. No installer, deploy script, or production runbook exists yet.

## 8. Cross-cutting concepts

- **Time:** store instants as UTC. Use `ZoneId.of("Europe/Rome")` for all
  calendar and wall-clock rules. A `java.time.Clock` is injected everywhere, and
  tests use fixed or offset clocks (AD-009).
- **Validation:** topic task IDs are matched against existing tasks. Payloads
  are validated (format proposed in the contract). Invalid input is logged and dropped.
- **Idempotency:** deduplicate `done` events, use a notification log with unique
  keys, and recompute state with no side effects.
- **Identity and permissions:** per-device MQTT credentials with topic ACLs
  (devices may publish only `done` and subscribe only `state`; AD-011). Telegram presses and commands count only from the
  household's chat (FR-061–FR-064). The
  owner is the only administrator. PWA authentication is OD-016.
- **Configuration:** the task file is copied into the database at start-up.
  The collection calendar is a versioned YAML file read at start-up (OD-006,
  `backend/config/calendar.example.yaml`). Firmware mappings live in firmware configuration. Secrets
  live in the environment.
- **Persistence and migrations:** versioned schema migrations (tool chosen with
  AD-008). There is no destructive migration without a backup (OD-012).
- **Logging and observability:** structured logs with stable event names (proposal:
  `done.received`, `done.duplicate`, `done.rejected`, `state.changed`,
  `notification.sent`, `notification.failed`, `device.online`, `device.offline`)
  and correlation fields `taskId`, `completionId`, `notificationId`. Logs contain no
  secrets or chat IDs. No metrics stack in Step 1 (proposal).
- **Error handling:** adapters retry transient failures (Telegram, broker
  reconnect) with backoff. Domain errors are values, not crashes.
- **Testing:** see the [project test strategy](../development.md#project-test-strategy).
- **Privacy:** completion history reveals household routines. Keep the database
  private, logs minimal, and the repository free of personal data (OD-011).

## 9. Architecture decisions

See the [ADR index](decisions/README.md). AD-001–AD-005 and AD-010 record
decisions the owner stated in the brief. AD-006–AD-009 and AD-011 are
**proposed** and need owner decisions before their `Decide by` boundaries.

## 10. Quality requirements

All targets are **unmeasured** unless their row says otherwise. Evidence for the backend so far is in the [increment 1.3 record](../roadmap/records/step-1/increment-1.3-domain.md).

| ID | Stimulus / environment | Required response | Verification / status |
| --- | --- | --- | --- |
| QA-001 | A button is pressed with the panel, broker, and backend connected (LAN in development, internet in production) | The LED turns green promptly. Owner phrase: "in a second". Proposed target: ≤ 1 s on LAN and ≤ 2 s in production, on 10 consecutive presses. | Bench measurement in Step 1. Unmeasured. |
| QA-002 | The panel reboots or reconnects after an outage during which states changed | The LEDs show current backend states before any new change, with no button press needed | Bench test with the real broker. Unmeasured. |
| QA-003 | A duplicate `done` (double press or QoS 1 redelivery) | One effective completion and no extra notification | Unit and real-broker integration test. Partly verified: unit tests and an end-to-end test with real Mosquitto and PostgreSQL (2026-12-20); a QoS 1 redelivery is not exercised yet. |
| QA-004 | Interval and calendar computations across the DST transitions in March and October | No skipped or duplicated transition or notification. Calendar times keep local wall-clock time. | Unit tests with a fixed clock. Unmeasured. |
| QA-005 | A task stays overdue for N cycles or days | Notifications follow the OD-008 policy, with a hard upper bound per day (proposal: ≤ 1 per task per day after the first) | Unit test with a simulated clock. Partly verified: the policy over 5 days, minute by minute, across both clock changes (2026-12-20, increment 1.5 record); the backend sends them through a fake chat in the end-to-end test; with the real bot only a first message was checked. |
| QA-006 | Backend restart or crash at any point | No lost completion that the broker or database accepted. States are republished on start. Owed notifications are sent at most once more. | Integration test with real PostgreSQL and Mosquitto. Unmeasured. |
| QA-007 | Monthly operation in production | Server cost €0 on Oracle Always Free. Hardware spend within C-001 per step. | Oracle billing page check by the owner. Purchase records. |
| QA-008 | The owner adds a task (Step 2) | No backend code change or redeploy. Firmware change limited to mapping configuration. | Step 2 evidence: diff shows only data and configuration changes. |
| QA-009 | An unauthenticated client connects to the production broker | The connection is refused, and a device cannot publish to another task's `state` topic | Real-broker check after deploy. Unmeasured. |
| QA-010 | The owner asks why a notification was or was not sent | Logs show the state transition and notification decision with `taskId` and time | Log inspection in Step 1. Unmeasured. |

## 11. Risks and technical debt

No technical debt is recorded yet; the backend is early and follows AD-017. The risks are:

| Risk | Impact | Mitigation / owner of resolution |
| --- | --- | --- |
| Oracle Always Free capacity is unavailable in the home region, or the account is limited, or idle Always Free instances are reclaimed | Production hosting at €0 is not possible as planned | [EXP-002](../experiments/EXP-002-oracle-free-tier-hosting.md) before increment 1.7. Only relevant if the Oracle stopgap is needed (AD-012). Fallback: wait for the home server. |
| ESP32 TLS to a remote broker (certificates, time sync); lower risk with the WROOM-32's larger memory | Panel cannot connect securely in production | [EXP-001](../experiments/EXP-001-esp32-mqtt-ws2812.md); AD-011 |
| WS2812B needs 5 V data. The ESP32 outputs 3.3 V. | Flicker or wrong colours | 330 Ω series resistor on the data line and a 100 µF capacitor across the strip supply (both in the kit), with a short data line. Level shifter as the fallback. Bench check in EXP-001. |
| The donated laptop never arrives, or is too weak or unreliable | Oracle stays longer than planned, or a device must be bought | Oracle stopgap per AD-012; buying a used mini PC (about €70–100, C-009) is the fallback, decided by the owner |
| AWS cost surprise (Bedrock, knowledge-base vector store) | Unexpected bill | Budget alarm before any resource; no OpenSearch Serverless; `terraform destroy` after experiments (AD-015) |
| Scope growth from the 2026-11-13 brief (home control, voice) | Step 1 delayed; hosting reworked if privacy moves production home | Keep the expansions unscheduled until OD-024; decide OD-021 before increment 1.7 |
| Mosquitto 2.0 only warns about `passwd` ownership and `acl` permissions; later versions refuse to start | Broker breaks on an upgrade | Keep the pinned 2.0.22 until file ownership is handled ([evidence](../roadmap/records/step-1/increment-1.2-local-services.md)) |
| Wiring mistakes on the bench (reversed strip power already overheated the board once) | Damaged board or strip | Check polarity before power-on; label the strip connector; take strip power from the 5 V rail, never from a GPIO |
| Trash semantics ambiguity ("evening before" vs "red only") | Wrong reminders | OD-005 at Step 1 start |
| Manual calendar entry errors or a forgotten holiday move | Missed collection | Calendar review checklist. J-008 failure path is documented. |
| Notification policy too noisy or too quiet | Notifications get ignored, or chores get missed | OD-008; review during two weeks of use (OD-015) |
| Single VM: disk loss loses history | Completion history lost | Backup policy OD-012 |
| Internet-exposed broker | Abuse or spoofed completions | AD-011 (TLS, auth, ACLs) |
| Agent review misses a defect (C-003, AD-018) | A bug or a risky change merged without the owner | Fresh-context reviewer, CI on every PR, one-way doors reserved to the owner, every choice listed in the PR, Step 1 split into 1.1–1.8 |
| Backend language changed mid-step (C-004) | Rework of the prototype | AD-017: rebuild in Go before more features; the domain package has no I/O, so later adapters change without touching the rules. |

## 12. Glossary

Domain terms are in the [domain glossary](../product/glossary.md).
Architecture-specific terms:

| Term | Meaning |
| --- | --- |
| QoS 1 | MQTT "at least once" delivery. Duplicates are possible, so consumers must be idempotent. |
| Persistent session | An MQTT session (`cleanSession=false` / `cleanStart=false`) whose QoS 1 messages the broker queues while the client is offline |
| Last will (LWT) | A message the broker publishes when a client disconnects ungracefully. Used for device availability. |
| Port / adapter | Domain-defined interface (port) and its I/O implementation (adapter) |
| Always Free | Oracle Cloud resources offered at no cost within published limits |
