# Delivery roadmap

Project: Kronos. **Step 1 is active** (started 2026-11-15). Step 0, the documentation baseline, was
accepted by the owner on 2026-11-11. The owner started Step 1 on
2026-11-15 after resolving its start decisions.

This index owns delivery order and status. Step documents own prerequisites,
scope, criteria, evidence, and acceptance. The status text must match exactly.

| Step | Outcome | Status |
| --- | --- | --- |
| [Step 0](roadmap/step-0-documentation-baseline.md) | Reviewable product, architecture, decisions, and delivery baseline | complete |
| [Step 1](roadmap/step-1-mvp-trash-and-fountain.md) | MVP: five collection tasks, three kitchen-bin tasks, and the fountain on a breadboard panel, backend on a home server (Oracle Cloud as a stopgap), two weeks of real use | active |
| [Step 2](roadmap/step-2-more-cat-tasks.md) | Litter box, kibble, and bowls added as data only (€0) | planned |
| [Step 3](roadmap/step-3-real-panel.md) | Enclosed panel with arcade buttons (about €12) | planned |
| [Step 9](roadmap/step-9-postponed-task-suggestions.md) | Suggestions to move tasks that keep being postponed, from the completion history (€0) | planned |
| [Step 4](roadmap/step-4-fountain-level-sensor.md) | Fountain completed automatically by a VL53L0X sensor (about €6) | planned |
| [Step 5](roadmap/step-5-laundry-vibration-sensor.md) | Washer and dryer finished notification through an SW-420 (about €5) | planned |
| [Step 6](roadmap/step-6-display-and-pwa.md) | Display of last done and next due: old-phone PWA or OLED (€0–8); REST API | planned |
| [Step 7](roadmap/step-7-office-presence.md) | Office presence: lights and Mac monitors through an LD2410C (about €8) | planned |
| [Step 8](roadmap/step-8-kibble-scale.md) | Kibble tracked automatically by a load cell and HX711 (about €8) | planned |
| [Step 10](roadmap/step-10-home-control.md) | Blinds, lights, and whole-home buttons through Home Assistant with Kronos on top (experiment first) | planned |
| [Step 11](roadmap/step-11-voice-assistant.md) | Voice assistant for reminders, tasks, and home control, push-to-talk first | planned |
| [Step 12](roadmap/step-12-monitoring-sensors.md) | Leaks, windows, climate, air quality, litter box use, and soil moisture | planned |
| [Step 13](roadmap/step-13-automations-and-briefing.md) | Heating and blind automations, morning briefing, contextual notifications | planned |
| [Step 14](roadmap/step-14-robot-vacuum.md) | Robot vacuum in Kronos: runs complete tasks, consumables become tasks | planned |

**Delivery order since 2026-11-25:** Steps 1, 2, 3, 9, 4 to 8, then 10 to 14.
Step 9 follows Step 3 because it needs weeks of real completion history and no
hardware. The numbers stay stable; the table order is the delivery order.

On 2026-11-13 the owner reported the Step 1 hardware received and a first
bench session ([bench log](roadmap/records/step-1/bench-log.md)); Step 1 is
still not started. The same day the owner added future expansions (home
control, voice, more monitoring, automations: FR-040–FR-055). They have no
step yet; placement is [OD-024](open-decisions.md). On 2026-11-14 production
hosting moved to a home server ([AD-012](arc42/decisions/AD-012-home-server-production.md));
if Step 1 deploys to Oracle first, the later migration is placed under OD-024 too.

## Why this order

- **Steps 1–8 are the owner's order** ("ordered by usefulness"), each gated on
  the previous one working and being actually used (C-002). Step numbers
  match the owner brief.
- **Step 1 carries the architectural risk.** It proves the event-only devices,
  generic topics, tasks as data, configurable firmware, retained-state
  recovery, and €0 hosting (AD-001–AD-005, AD-010). Its increments (1.1–1.8)
  follow the owner's checklist. Device and hosting feasibility are
  experiment-gated (EXP-001, EXP-002) before the deploy increment.
- **Step 2 immediately tests "no rewrites"** at €0. If it needs backend code,
  the Step 1 design is fixed before more hardware is bought.
- **Sensors (Steps 4, 5, 7, 8)** reuse the `done` topic. Steps 5 and 7 may
  extend the model beyond recurring tasks (OD-017, OD-018), which is why they
  carry explicit start decisions.
- **The REST API and PWA** were "not the focus", so they are placed with the
  display in Step 6 (proposal, OD-016).

Keep step IDs stable. The table order is delivery order; it need not be numeric
after insertions/deferrals. At most one step is selected as `active` or
`blocked` in this baseline. Parallel delivery requires an explicit policy change.

A completed step does not automatically activate the next one. Start and close
steps only after checking their due ODs/proposed ADRs and recording the relevant
owner direction. See [sequencing and done](roadmap/sequencing-and-done.md).
