# Step 10: Home control

Status: planned

## Intent

Blinds, lights, and whole-home buttons ("all blinds down") work from Kronos, replacing Alexa for those devices. The owner chose to try Home Assistant as the device layer with Kronos on top, as an experiment. Requirements: FR-040, FR-041.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Platform | [OD-022](../open-decisions.md), C-008 | Home Assistant as device layer, Kronos as task and voice layer, decided by the experiment |
| Generic topics | [AD-003](../arc42/decisions/AD-003-generic-mqtt-topics.md) | How panel buttons trigger actions |
| Experiment | [EXP-004](../experiments/EXP-004-home-assistant-device-layer.md) | The planned run that decides OD-022 |
| Hosting | [AD-012](../arc42/decisions/AD-012-home-server-production.md) | Home Assistant runs on the home server |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 8 complete and accepted. A device inventory from the owner (blinds, lights, current Alexa devices). The home server from Step 1 running.

## Start decisions

[OD-022](../open-decisions.md): the outcome of the experiment decides the platform. Also what "leaving home" means, if it is needed here.

## Deliverables

An experiment record first: Home Assistant on the home server, a small set of devices, and Kronos calling it (API or MQTT). Then the owner's blinds and lights controllable, and panel buttons that run named whole-home actions.

## Non-goals

Voice, automations (Step 13), monitoring sensors (Step 12), and the robot vacuum (Step 14).

## Exit criteria

The experiment's result is written down with what worked and what did not. Every device the owner lists can be operated, Alexa is not needed for them, and a whole-home button runs its action on every included device. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
