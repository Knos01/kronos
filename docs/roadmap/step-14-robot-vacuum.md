# Step 14: Robot vacuum

Status: planned

## Intent

The owner's robot vacuum becomes part of Kronos: a finished run completes a task, consumables become interval tasks, and later Kronos can start a cleaning. Requirement: FR-058. It is last in the order because the owner does not need it soon.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Integration path | [OD-027](../open-decisions.md), FR-058, FR-019 | Local server, Home Assistant cloud integration, or none |
| Platform | [OD-022](../open-decisions.md) | The robot comes through the device layer chosen in Step 10 |
| Feasibility | [EXP-005](../experiments/EXP-005-roborock-local-server.md) | Research from the upstream documents, and the planned run |
| Cost | C-001, C-005 | A domain costs about €10 a year |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 13 complete and accepted. Home control (Step 10) working. The home server running.

## Start decisions

[OD-027](../open-decisions.md): the path, and the domain and certificate if the local server is chosen. An evaluation record with the model's upstream reports is written before the choice.

## Deliverables

A feasibility check first, then the chosen path. A finished run publishes a `done`, consumable tasks (filter, brushes, dust bin) reset when the owner replaces the part, and voice can start a cleaning.

## Non-goals

Replacing the vendor app for everything, firmware changes to the robot, and camera features.

## Exit criteria

A real cleaning run produces exactly one completion, and the integration keeps working across a restart of the home server. If the path needs the vendor cloud, that is recorded as a limit. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
