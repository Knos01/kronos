# Step 5: Notification when the washer or dryer finishes

Status: planned

## Intent

An SW-420 vibration sensor (about €5) on an ESP32 detects the
end of a washer or dryer cycle and triggers a notification. Requirement: FR-033.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Fit with the task model | OD-017 in the [OD register](../open-decisions.md); [AD-002](../arc42/decisions/AD-002-tasks-as-data.md) | An event rather than a recurring chore, which may need a model extension (a backend code change, recorded deliberately) |
| Notifications | FR-011, FR-012 in [requirements](../product/project-specification.md#requirements); OD-008 | Reuses the notification channel and anti-flood rules |
| Broker access | [AD-011](../arc42/decisions/AD-011-broker-exposure-and-security.md) | New device credentials |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 4 complete and accepted. Sensor bought, plus a board if none is spare
(the brief assumed a spare ESP32; only one was bought in Step 1).

## Start decisions

OD-017. Cycle-end detection rule (vibration stops for N minutes). Which
appliance or appliances.

## Deliverables

Sensor node, the backend handling chosen in OD-017, and the notification.

## Non-goals

Energy monitoring, cycle progress.

## Exit criteria

Real cycles each produce one notification after the end, and running cycles
and door slams produce none, over the usage period.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
