# Step 3: A real panel off the breadboard

Status: planned

## Intent

Move the panel into an enclosure with arcade buttons (pack of 10, about €12),
so it survives daily use. Requirement: FR-031.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Hardware and budget | [Constraints](../product/project-specification.md#constraints-and-confirmed-decisions) C-001; owner brief | Parts and cost (about €12, above the €0–8 guideline) |
| Wiring and mapping | [AD-004](../arc42/decisions/AD-004-ws2812-leds.md), [AD-005](../arc42/decisions/AD-005-configurable-firmware.md) | LED chain and configurable mapping |
| Enclosure | [AD-019](../arc42/decisions/AD-019-printed-enclosure.md), [OD-028](../open-decisions.md), FR-059 | Printed in sections; button size and count come from the fit test |
| Behavior unchanged | [Task state and MQTT contract](../workflows/task-state-and-mqtt.md) | The panel must keep the same contract |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 2 complete and accepted. Arcade buttons bought by the owner. The fit test
plates printed and the hole size recorded (OD-028). The enclosure design
accepted ([AD-019](../arc42/decisions/AD-019-printed-enclosure.md)).

## Start decisions

Enclosure type: 3D-printed (owner, 2026-11-25; the design is proposed in
[AD-019](../arc42/decisions/AD-019-printed-enclosure.md)). Open: the mounting
location, and the button size and count ([OD-028](../open-decisions.md)).

## Deliverables

An enclosed panel with every mapped task, the breadboard retired, and updated
mapping configuration only.

## Non-goals

Sensors, display, new tasks.

## Exit criteria

Every task works from the enclosed panel. QA-001 and QA-002 are re-measured.
No backend change. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
