# Step 9: Suggestions for postponed tasks

Status: planned

## Intent

Kronos notices a task that keeps being postponed and suggests a better interval or day in Telegram, so the schedule fits real life. Requirement: FR-057. It uses the completion history of Step 1 and needs no hardware (€0).

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Suggestion rule | FR-057 and [OD-026](../open-decisions.md) | What counts as postponed, and how a suggestion is accepted |
| History | [AD-009](../arc42/decisions/AD-009-derived-state-and-time.md), the `completion` table | State is derived, so the history is the only evidence |
| Notifications | FR-011, FR-012, [OD-008](../open-decisions.md) | A suggestion must not break the no-flood bound |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 3 complete and accepted (it precedes Step 9 in the delivery order) and at least four weeks of real completion history from Step 1 (proposal; confirm at start). Telegram notifications working.

## Start decisions

[OD-026](../open-decisions.md): the rule, the period, and how a suggestion is accepted.

## Deliverables

A pure rule in the domain that reads the history and an injected clock, and one Telegram message per suggestion with its evidence (for example "turned red in 3 of the last 5 cycles"). Rule-based first (C-011). The household changes the task by hand.

## Non-goals

Changing a schedule automatically, a language model that writes or ranks suggestions (it would need evaluation gates), and editing tasks from Telegram.

## Exit criteria

Tests with an injected clock: a task that was often red produces one suggestion, a task on time produces none, no suggestion repeats inside the period, and a suggestion never breaks the FR-012 bound. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
