# Step 6: Display with last done and next due

Status: planned

## Intent

Show each task's last completion and next due time on an old phone running the
PWA (€0) or on a 1.3" SH1106 OLED (up to €8). Placement of the REST API and
Svelte PWA in this step is a proposal (OD-016). Requirements: FR-034, FR-035,
and FR-006 history.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Scope and choice | OD-016, OD-009, OD-019 in the [OD register](../open-decisions.md) | Display option, API exposure and auth, "who did what", undo |
| API data | [Building blocks](../arc42/README.md#5-building-block-view) (REST API row); [contract](../workflows/task-state-and-mqtt.md#vocabulary-and-data) | State and history semantics; a possible v1 payload with `nextDue` and `lastDone` |
| Security | [Cross-cutting concepts](../arc42/README.md#8-cross-cutting-concepts) | Authentication and privacy of the history |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 5 complete and accepted.

## Start decisions

OD-016 (display option, API exposure and auth). Revisit OD-009 and OD-019.

## Deliverables

REST API (current state, history, who did what), and the PWA or OLED display.

## Non-goals

Task administration UI, unless the owner adds it.

## Exit criteria

The displayed values match the backend for every task across a state change
and a restart. The API is unreachable without authentication.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
