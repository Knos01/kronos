# Step 7: Office presence turns lights and monitors on and off

Status: planned

## Intent

An LD2410C mmWave sensor (about €8) on another ESP32 detects presence in the
office. A small Mac agent receives the MQTT message and runs
`pmset displaysleepnow`, with no smart plug. Lights are also controlled, with
the method open. Requirement: FR-036.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Lights and Mac agent | OD-018 in the [OD register](../open-decisions.md); [context](../arc42/README.md#3-context-and-scope) | What controls the lights; the Mac agent's scope and permissions |
| Privacy | [Data and integrations](../product/project-specification.md#data-and-integrations) | Presence data is personal (occupancy) |
| Broker access | [AD-011](../arc42/decisions/AD-011-broker-exposure-and-security.md) | New device and Mac agent credentials |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 6 complete and accepted. Sensor bought.

## Start decisions

OD-018. Whether presence logic lives in the backend (AD-001 suggests yes) or
on the node. Presence data retention.

## Deliverables

Presence node, the Mac agent, and the backend presence handling.

## Non-goals

Presence in other rooms. Security alarm use.

## Exit criteria

Leaving the office turns the monitors off within the agreed delay. Returning
does not turn them off. The light behavior is per OD-018.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
