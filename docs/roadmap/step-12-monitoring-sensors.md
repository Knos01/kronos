# Step 12: Monitoring sensors

Status: planned

## Intent

Cheap sensors report problems the household would otherwise find late: leaks, open windows, temperature and humidity, air quality, litter box use, and soil moisture. Requirements: FR-046 to FR-051. They reuse the event and task model (FR-019).

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Task model | [AD-002](../arc42/decisions/AD-002-tasks-as-data.md), FR-019 | Soil moisture and litter box fit it; leaks are alerts |
| Sensors on the platform | [OD-022](../open-decisions.md) | Which sensors come through Home Assistant |
| Notifications | FR-011, FR-012 | Alerts must respect the no-flood bound |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 11 complete and accepted. A sensor list and rules agreed with the owner (mould risk, ventilation threshold).

## Start decisions

The rules and thresholds for FR-047 to FR-050, decided per sensor at the start of its increment.

## Deliverables

One increment per sensor kind, each a vertical slice from reading to alert or task, with a printed housing where needed (FR-059).

## Non-goals

Heating and blind automations (Step 13).

## Exit criteria

Each sensor produces its alert or task state within the agreed time in a real test, and false alarms stay within a tolerance the owner sets. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
