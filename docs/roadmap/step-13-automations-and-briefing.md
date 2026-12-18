# Step 13: Automations and morning briefing

Status: planned

## Intent

Heating pauses when a window is open, blinds follow sun and temperature, a morning briefing summarises weather, calendar, and chores, and notifications name what is due. Requirements: FR-052 to FR-055.

## Required context

| Concern / increment | Canonical source / section / IDs | Why needed |
| --- | --- | --- |
| Briefing sources | [OD-025](../open-decisions.md) | Calendar, weather, and the channel |
| Platform | [OD-022](../open-decisions.md) | Heating and blinds come through the device layer |
| Notifications | FR-011, FR-055 | A briefing is a new notification type |

Apply [the reading protocol](../README.md#required-reading-order) as well.

## Prerequisites

Step 12 complete and accepted for the sensors each automation uses.

## Start decisions

[OD-025](../open-decisions.md), plus the rules for FR-052 and FR-053.

## Deliverables

Deterministic automations that can be overridden by hand, and one briefing per day at the agreed time with weather, calendar, and chores.

## Non-goals

A language model deciding actions on its own.

## Exit criteria

An open window pauses that room's heating within the agreed time and closing resumes it. One briefing per day arrives at the agreed time with the three parts. Real use per OD-015.

## Exit decisions

None identified yet.

## Validation and evidence

None recorded.

## Exit review

Not started.

## Owner acceptance

Pending.
