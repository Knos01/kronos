# Step 8: Kibble tracked automatically

Status: planned

## Intent

A 5 kg load cell with an HX711 (about €8) tracks the kibble, so the kibble task
(added in Step 2) updates automatically. Requirement: FR-037, FR-019.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Source switch | [AD-002](../arc42/decisions/AD-002-tasks-as-data.md), [AD-003](../arc42/decisions/AD-003-generic-mqtt-topics.md); [J-012](../product/user-journeys.md#j-012-a-sensor-completes-a-task-step-4) | Same pattern as the fountain sensor |
| Semantics | FR-037 in [requirements](../product/project-specification.md#requirements) | Is the trigger "refilled", "low", or both? Decide at start. |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 7 complete and accepted. Kibble task present (Step 2). Hardware bought.

## Start decisions

Detection rule (refill weight jump vs low threshold), calibration, and placement.

## Deliverables

Scale node and the kibble task source set to sensor.

## Non-goals

Consumption analytics.

## Exit criteria

Real refills produce one completion each. Calibration drift over the usage
period stays within an owner-agreed tolerance.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
