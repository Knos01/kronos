# Step 1: MVP, trash and fountain

Status: active

## Intent

The household stops forgetting the waste collections, the kitchen bins, and
the fountain refill. A breadboard panel shows the nine tasks' states (FR-020),
with collection tasks and kitchen-bin tasks visibly separate (FR-022). One button press marks a task
done. The household's Telegram group gets a message when a task turns red. The
system runs on an always-on production host (a home server, or Oracle Cloud
at €0 as a stopgap: AD-012) and is used for two weeks before any
expansion (C-002). It proves the four "growth without rewrites" decisions
(AD-001–AD-005) end to end, which every later step depends on.

Requirements: FR-001–FR-022. Quality: QA-001–QA-007, QA-009, QA-010.
Agents write the code and a reviewer agent reviews each pull request; the
owner decides one-way doors and doubts (C-003, changed 2026-12-18, AD-018).

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| All increments | [Specification: requirements](../product/project-specification.md#requirements) FR-001–FR-020; [constraints](../product/project-specification.md#constraints-and-confirmed-decisions) C-001–C-007 | Defines the behavior to build, the budget, and the hand-written-code rule |
| All increments | [AGENTS.md project constraints](../../AGENTS.md#kronos-project-constraints) | What agents may and may not do in this step (C-003, OD-004) |
| 1.1 Hardware | Owner brief shopping list; [AD-004](../arc42/decisions/AD-004-ws2812-leds.md) | Exact parts and budget, and the WS2812B 3.3 V/5 V caveat |
| 1.2 Walking skeleton | [AD-003](../arc42/decisions/AD-003-generic-mqtt-topics.md); [AD-006](../arc42/decisions/AD-006-firmware-toolkit.md); [AD-013](../arc42/decisions/AD-013-repository-layout-and-toolchain.md); [AD-014](../arc42/decisions/AD-014-spring-boot-backend.md) (replaces AD-007); [AD-016](../arc42/decisions/AD-016-backend-skeleton-conventions.md); [EXP-001](../experiments/EXP-001-esp32-mqtt-ws2812.md) part A; [deployment view](../arc42/README.md#7-deployment-view) | Topic names, toolkit and framework choices, and the device feasibility check on the LAN |
| 1.3 Domain model | [Domain rules](../product/project-specification.md#domain-rules-and-authority); [contract: vocabulary and transitions](../workflows/task-state-and-mqtt.md#transitions-and-effects); [AD-009](../arc42/decisions/AD-009-derived-state-and-time.md); [AD-008](../arc42/decisions/AD-008-persistence-library.md); [building blocks](../arc42/README.md#5-building-block-view) | State thresholds (FR-004), interval rule (FR-007), DST rule (FR-013), and derived state. The trigger is any completion or clock tick. Preserved: completions are facts. Invalidated: the previously published state. Required effect: publish a retained state on change. |
| 1.3 Idempotency | [Contract: failure semantics](../workflows/task-state-and-mqtt.md#failure-and-concurrency-semantics); FR-014; [J-005](../product/user-journeys.md#j-005-double-press-or-duplicate-mqtt-message-exception-step-1) | Dedup window and forbidden effects (no second completion or notification) |
| 1.4 Collection calendar | FR-008–FR-010; OD-005, OD-006, OD-007, OD-031 in the [OD register](../open-decisions.md); [J-002](../product/user-journeys.md#j-002-trash-goes-out-for-a-collection-normal-step-1), [J-008](../product/user-journeys.md#j-008-collection-moved-because-of-a-public-holiday-exception-step-1) | Collection due-time semantics, data format, and holiday overrides; data in the owner's private collection calendar |
| 1.5 Scheduler and notifications | FR-011, FR-012; OD-008, OD-031, OD-032, OD-033, OD-034; [runtime view](../arc42/README.md#6-runtime-view); [J-003](../product/user-journeys.md#j-003-a-task-turns-red-and-the-household-is-notified-step-1), [J-004](../product/user-journeys.md#j-004-a-task-is-ignored-for-several-cycles-exception-step-1), [J-007](../product/user-journeys.md#j-007-backend-restart-or-outage-recovery-step-1); QA-005, QA-006 | The trigger is a transition to overdue. Required effect: one logged notification, then escalation only under the OD-008 bound. Forbidden: a duplicate after restart beyond the at-least-once allowance. |
| 1.6 Firmware | FR-015–FR-018; AD-005, AD-006; OD-010, OD-029; [J-006](../product/user-journeys.md#j-006-panel-reboots-or-loses-wi-fi-recovery-step-1) | Mapping configuration, retained-state recovery, disconnected indication, long-press undo (FR-021), and grouped layout (FR-022) |
| 1.7 Deploy | [AD-012](../arc42/decisions/AD-012-home-server-production.md); [AD-010](../arc42/decisions/AD-010-hosting-path.md), [AD-011](../arc42/decisions/AD-011-broker-exposure-and-security.md); [EXP-002](../experiments/EXP-002-oracle-free-tier-hosting.md); OD-012, OD-030; [operations](../operations/README.md); QA-007, QA-009 | Hosting, broker security, backups, and runbooks |
| 1.8 Real use | OD-015; C-002 | Defines the "actually used" exit evidence |
| Testing | [Project test strategy](../development.md#project-test-strategy); OD-013 | Test levels and real or fake boundaries |

Apply [the reading protocol](../README.md#required-reading-order) as well.
Maintain these references as scope and dependencies change. Missing references
require discovery; this map does not narrow the common core or step-boundary audit.

## Prerequisites

- Step 0 complete: baseline accepted by the owner, and the Step 0 exit
  decisions resolved.
- Owner direction that authorizes Step 1.
- Hardware for 1.2 onwards: ordered and delivered by the owner (increment 1.1).
- Docker and Go on the development machine (AD-017). The Go version is set
  in `backend/go.mod`.

## Start decisions

All **Step 1 start** decisions were resolved on 2026-11-15 by the owner in the
agent conversation: OD-005, OD-006, OD-008, OD-009, OD-010, OD-013, OD-019;
AD-003 details (plus the `undo` topic), AD-006 (Arduino C++ with PlatformIO),
AD-007 (Ktor), AD-008 (Exposed with Flyway), AD-009 (elapsed intervals). See
the [OD register](../open-decisions.md) and the [ADR index](../arc42/decisions/README.md).

Still due at **increment 1.7 start** (an explicit gate inside this step):
whether the home server exists (AD-012). If not: AD-011, the AD-010 details,
and the EXP-002 outcome for the Oracle stopgap. OD-012 was resolved on 2026-12-26.
On 2026-12-27 the owner said that there is no home server and kept the stack on
their PC for now, without Oracle (AD-012); 1.7 has not started.

**Step start authorization:** on 2026-11-15 the owner said "let's start" and
answered every start decision. Scope changed at start: nine tasks instead of
two (FR-020), long-press undo (FR-021), grouped panel (FR-022).

## Deliverables

**Backend rebuild, 2026-12-18 (owner direction):** the backend moves to Go
([AD-017](../arc42/decisions/AD-017-go-backend.md)) and is developed by agents
with an agent reviewer ([AD-018](../arc42/decisions/AD-018-agent-development-process.md)).
The Kotlin prototype of 1.2 (backend part), 1.3 and part of 1.4 is not in this
repository; those items are rebuilt in Go in this order: skeleton with CI,
domain rules, store with migrations, MQTT subscriber, collection rules and
calendar. Then 1.5 continues. Container packaging waits for 1.7 (changed on 2026-12-25, below).

Increments follow the owner's checklist order. Each one is a small vertical
slice, delivered as one or more cohesive pull requests under AD-018.

**Order change, 2026-11-24 (owner direction):** hardware testing is paused
for now, so the software-only increments run first: 1.3 (as 1.3a pure domain,
1.3b idempotent completion, 1.3c persistence), then 1.4, then 1.5. The
remaining hardware work, the firmware part of 1.2 (PR C1) and then 1.6, resumes
when the owner can test on the bench. The numbering and content of the
increments do not change, only the order they are worked in. The domain code
uses an injected clock (owner answer, 2026-11-24); since 2026-12-18 in Go
(AD-017).

**Order change, 2026-12-25 (owner direction):** the panel is not tested yet, so
software work goes on without it, and until the panel is ready the household
gets the Telegram messages for all nine tasks. The stack runs in containers on
the owner's computer for that ([runbook](../operations/local-stack.md)). This
brings the backend's container image forward from 1.7, and since 2026-12-26 the
health check (OD-030) and a daily backup (OD-012); the 1.7 deploy and the two
weeks of 1.8 do not start with it.

**Order change, 2026-12-27 (owner direction):** still without the panel, some
additions come before the two weeks of C-002: the `/stato`, `/raccolta` and
`/aiuto` commands (FR-062 to FR-064), the shared calendar (FR-065) and the Telegram part of the three cat tasks of [Step 2](step-2-more-cat-tasks.md),
which are data only. The household uses the stack on the owner's PC for two
weeks. Whether that counts for exit criterion 7 is decided with OD-015.

1. **1.1 Hardware:** the owner's order of 2026-11-11 received: ESP32-WROOM-32
   38-pin USB-C dev board ×1, ZHITING starter kit (breadboard, wires, buttons,
   resistors, capacitors), and BTF-LIGHTING WS2812B 1 m 60 LEDs/m strip
   (€48.97), plus a reused data-capable USB-C cable. Owner action.
   **Received 2026-11-13** (owner report). A first pre-start bench session
   is in the [bench log](records/step-1/bench-log.md). **Open purchase (C-001):**
   the kit's breadboard power module needs a 7–12 V DC adapter (barrel plug,
   centre positive), which the order did not include. Until it is bought, the
   strip runs from the ESP32's 3V3 pin at low brightness (bench log, 2026-11-24).
2. **1.2 Walking skeleton:** Docker Compose with Mosquitto and PostgreSQL on
   the Mac. The ESP32 publishes a test message, and the backend receives and
   logs it (EXP-001 part A).
3. **1.3 Domain model and tests:** `Task`, `Completion`, `TaskState`,
   interval schedule, state calculation with an injected clock,
   persistence and migrations, and idempotent completion.
4. **1.4 Collection calendar:** the municipal calendar for five waste types in
   a YAML configuration file (OD-006; the real file is private configuration),
   holiday overrides, and trash due-time rules (OD-005).
5. **1.5 Scheduler and notifications:** coroutine scheduler, retained state
   publishing, Telegram adapter, notification log, escalation (OD-008), the calendar renewal reminder (FR-060),
   and the `kronos check` command (OD-031, moved here from 1.4).
6. **1.6 Firmware:** 9 buttons and 9 task LEDs mapped by configuration to the nine
   tasks, in two visibly separate groups (FR-022), with the disconnected
   indication (OD-010), the white LED for a stopped backend (OD-029) and
   long-press undo (FR-021). Check that the kit has nine
   push buttons; if not, the shortfall is a small purchase under C-001.
7. **1.7 Deploy:** the stack on the home server (AD-012), or, if it is not
   available yet, on Oracle Always Free with TLS, auth, and ACLs as a stopgap.
   Backup job and runbooks (start, stop, deploy, backup and restore, credential setup).
8. **1.8 Real use:** two weeks in production, with the evidence defined by OD-015.

## Non-goals

No PWA or REST API (Step 6). No more tasks (Step 2), except the three cat tasks in Telegram (owner, 2026-12-27). No enclosure (Step 3).
No sensors (Steps 4, 5, 7, 8). No offline queue on the panel. No undo beyond the long press.
No calendar import. No HA. No code merged without an agent review, and one-way doors only by the owner or with the owner's explicit permission (AD-018).

## Exit criteria

1. FR-001–FR-020 have passing automated tests or recorded bench or production
   checks, as named in each acceptance condition.
2. Domain tests cover: thresholds at their boundaries; spring and autumn DST
   for interval and calendar tasks; a holiday move; a double press and a QoS 1
   duplicate; a task overdue for several cycles with notifications at or below
   the OD-008 bound; and the backend restart rules (contract examples).
3. Integration tests against **real** PostgreSQL and Mosquitto show retained
   state delivery to a fresh subscriber, persistent-session delivery of `done`
   after a backend restart, and no duplicate effective completion.
4. Bench evidence on real hardware: QA-001 measured on 10 presses, QA-002 on 10
   reboots, and the disconnected indication observed.
5. Production: an unauthenticated connection is refused, and a device cannot
   publish `state` (QA-009). A backup was taken and restored once (OD-012). The
   billing page shows €0 (QA-007).
6. A real Telegram message reached the household's group on a real red
   transition. Escalation behaved per OD-008.
7. Two weeks of real use meet the OD-015 definition. Any wrong colour or
   missed or extra notification is explained and fixed or accepted by the owner.
8. Development and operations docs list only verified commands. arc42 current
   state, ADR implementation statuses, and this step agree.

## Exit decisions

OD-015 (usage evidence definition), plus any OD or ADR introduced during the
step. Re-check that AD-006–AD-011 are resolved.

## Validation and evidence

Records so far (no exit criterion assessed yet):

- [Bench log](records/step-1/bench-log.md): pre-start bench sessions.
- [Increment 1.2 local services](records/step-1/increment-1.2-local-services.md):
  broker and database verified on Windows (2026-11-20).
- [Increment 1.2 backend skeleton](records/step-1/increment-1.2-backend-skeleton.md):
  build setup verified, and `done` logging tested against real Mosquitto, on Windows (2026-11-22); Go skeleton tested on Windows (2026-12-19).
- [Increment 1.3 domain](records/step-1/increment-1.3-domain.md):
  task state, interval schedule and duplicate completion in Go, and the store
  against real PostgreSQL, tested on Windows (2026-12-19); the MQTT `done`
  subscriber against real Mosquitto, and the backend wired end to end, tested
  on Windows (2026-12-20).
- [Increment 1.4 calendar](records/step-1/increment-1.4-calendar.md):
  collection days, holiday moves and the evening-before due time in Go, then
  the calendar file and calendar task states end to end, tested on Windows
  (2026-12-20).
- [Increment 1.5 notifications](records/step-1/increment-1.5-notifications.md):
  2026-12-20 to 2026-12-22, from the notification policy to the Telegram bot,
  with the owner's check with the real bot.
- [Increment 1.5 done buttons](records/step-1/increment-1.5-done-buttons.md):
  the "Fatto" buttons under the Telegram messages (2026-12-25), and the local
  stack with the real settings, bot and group (2026-12-26), also after the
  computer was switched off (2026-12-27).
- [Increment 1.5 commands](records/step-1/increment-1.5-status-command.md):
  `/stato`, `/raccolta` and `/aiuto` in the Telegram group (2026-12-27).
- [Increment 1.5 shared calendar](records/step-1/increment-1.5-shared-calendar.md):
  the tasks in a shared Google calendar (2026-12-27).
- [Increment 1.7 health check](records/step-1/increment-1.7-health-check.md):
  the container health check, on the local stack only.
- [Increment 1.7 backup](records/step-1/increment-1.7-backup.md): the daily
  database copy and its restore, on the local stack only.
- [Increment 1.6 firmware](records/step-1/increment-1.6-firmware.md): the
  backend part of the undo and the backend status (2026-12-22), and the
  panel's firmware (2026-12-23), which has not run on a board yet.

Required for exit: exact commands, revision, environment (Mac, home server, or Oracle,
versions), real or fake boundary for each test, test counts from the runner,
bench observation notes, and the production check results. Detailed records go
beside this file, following
[current state and history](../guides/current-state-and-history.md).

## Exit review

Not started.

## Owner acceptance

Pending. Record actual authority, date, direction, accepted scope, and limits.
A merge does not fill this section automatically.
