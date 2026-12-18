# Step 4: Fountain marked done automatically after a refill

Status: planned

## Intent

A VL53L0X distance sensor (about €6) detects a refill and publishes
`home/task/fountain/done`, so the task source switches from button to sensor
without backend changes. Requirements: FR-032, FR-019.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Source switch | [AD-001](../arc42/decisions/AD-001-event-only-devices.md), [AD-002](../arc42/decisions/AD-002-tasks-as-data.md), [AD-003](../arc42/decisions/AD-003-generic-mqtt-topics.md); [J-012](../product/user-journeys.md#j-012-a-sensor-completes-a-task-step-4) | The sensor must publish on the same topic, with no backend change |
| Idempotency | [Contract: failure semantics](../workflows/task-state-and-mqtt.md#failure-and-concurrency-semantics); FR-014 | A noisy sensor must not create repeated completions |
| Broker access | [AD-011](../arc42/decisions/AD-011-broker-exposure-and-security.md) | A new device needs credentials and an ACL |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 9 complete and accepted (it follows Step 3 in the delivery order). Sensor bought. A board for the sensor is bought (only one ESP32 was bought in Step 1; an
ESP32-C3 Super Mini is the cheap option), or
the sensor attaches to the panel (decide at start).

## Start decisions

The refill detection rule: level-rise threshold, debounce, and mounting. Should
the fountain button stay as a manual fallback?

## Deliverables

Sensor firmware (configuration-driven), a device credential, and the task
record's `source` set to sensor.

## Non-goals

Low-water alerts (not requested). Other sensors.

## Exit criteria

10 real refills produce exactly 10 completions. No false completions over the
usage period. No backend code change.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
