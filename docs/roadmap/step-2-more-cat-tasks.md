# Step 2: Litter box, kibble, and bowls as tasks

Status: planned

## Intent

Add three cat chores using parts already bought (€0). This is the first real
test of "tasks are data" (FR-002, QA-008): if it needs backend code changes,
the Step 1 design failed. Requirements: FR-030, FR-002, FR-018.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Adding tasks | [AD-002](../arc42/decisions/AD-002-tasks-as-data.md), [AD-005](../arc42/decisions/AD-005-configurable-firmware.md); OD-014 in the [OD register](../open-decisions.md); [J-011](../product/user-journeys.md#j-011-adding-a-new-task-step-2) | The procedure and what counts as "no deploy" |
| Task values | [Requirements](../product/project-specification.md#requirements) FR-030 | Intervals and thresholds the owner must supply |
| Pins and LEDs | [AD-004](../arc42/decisions/AD-004-ws2812-leds.md) | Pin budget (8–9 buttons) and LED chain |
| Evidence | [Quality requirements](../arc42/README.md#10-quality-requirements) QA-008 | Shows that only data and configuration changed |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 1 complete and accepted, including two weeks of real use (C-002, OD-015).

**Exception, 2026-12-27 (owner direction):** the three tasks already run in
Telegram, before Step 1 is complete ([record](records/step-2/cat-tasks-in-telegram.md)).
The step itself has not started: the buttons, the LEDs and the exit criteria wait.

## Start decisions

OD-014 (procedure and thresholds; the intervals were given on 2026-12-27, FR-030). Any OD
or ADR deferred to Step 2.

## Deliverables

Three task records, three firmware mapping lines, and the extra buttons and
LEDs wired on the breadboard.

## Non-goals

Enclosure, sensors, new backend features.

## Exit criteria

- All five tasks work end to end (press → green, time → yellow → red → Telegram).
- The diff from Step 1 contains no backend code change. Firmware changes are
  limited to mapping configuration (QA-008).
- Real use per the OD-015 rule.

## Exit decisions

None identified yet.

## Validation and evidence

- [Cat tasks in Telegram](records/step-2/cat-tasks-in-telegram.md) (2026-12-27).

Required: the diff showing data and configuration only, bench
checks for each new task, and the usage evidence.

## Exit review

Not started.

## Owner acceptance

Pending.
