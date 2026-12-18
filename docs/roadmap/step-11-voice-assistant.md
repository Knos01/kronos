# Step 11: Voice assistant

Status: planned

## Intent

Household members talk to the home: push-to-talk first, a wake word later. It answers what is due and sets reminders (tasks), and it controls the devices of Step 10. Requirements: FR-042 to FR-045.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Voice stack | [OD-023](../open-decisions.md), C-011, C-012 | Microphone, speech-to-text and text-to-speech, command grammar, latency target |
| Calendar and weather | [OD-025](../open-decisions.md) | Sources for answers |
| Telegram assistant | FR-056, [EXP-003](../experiments/EXP-003-bedrock-agent-prototype.md) | Shares the backend actions and the guardrail design |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 10 complete and accepted. The home server running. Tasks and reminders do not need Step 10, so a first increment can cover only tasks and reminders.

## Start decisions

[OD-023](../open-decisions.md) and [OD-025](../open-decisions.md).

## Deliverables

Push-to-talk on one device. Device commands use a fixed grammar so the same request always gives the same action (C-011). Answers about tasks match the backend's states. The vacuum is added when Step 14 lands.

## Non-goals

The wake word (a later increment), music (FR-045) until its stack is decided, and any model-based answer without evaluation gates.

## Exit criteria

Measured latency meets the target the owner sets. A fixed set of commands always hits the right device. Answers match the backend, checked against a test set. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
