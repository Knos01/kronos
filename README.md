# Kronos

A home chores dashboard that keeps recurring chores from being forgotten. A
small ESP32 panel has one button and one WS2812B LED per task: green when the
task is up to date, yellow when it is nearly due, red when it is overdue. A
backend owns the schedules and the waste-collection calendar, and sends
Telegram notifications when something turns red. It starts with two tasks,
taking out the trash and refilling the cats' water fountain, for under €50 of
hardware.

**Current capability:** the documentation baseline and local development
services (MQTT broker and database in `infra/`). The backend is being rebuilt
in this repository; a first prototype was written elsewhere and is not part of
this history. No firmware, scheduler, notifications, or deployment exists yet.
Step 1 is active; the current checkpoint is in the
[handoff index](docs/handoffs/README.md).

```mermaid
flowchart LR
  P["Panel (ESP32)"] <-->|"MQTT: done / retained state"| B["Mosquitto"]
  B <--> K["Backend"]
  K <--> D[("PostgreSQL")]
  K -->|bot| T["Telegram"]
```

## Progress

Scope: [Step 1](docs/roadmap/step-1-mvp-trash-and-fountain.md), the MVP with
nine tasks, the panel, and Telegram. Later steps are not counted. The percentage
is the share of checked items, so it moves only when a pull request is merged. The step
document stays the source of truth; update this section in the PR that completes an item.

**Step 1: 2 of 26 items, 8%**

| Increment | Done | Items |
| --- | --- | --- |
| 1.1 Hardware | 50% | [x] parts received<br>[ ] DC adapter for the breadboard power module (open purchase) |
| 1.2 Walking skeleton | 25% | [x] Mosquitto and PostgreSQL in Docker Compose<br>[ ] backend receives and logs `done`<br>[ ] firmware project and button logic<br>[ ] ESP32 publishes a message on the bench |
| 1.3 Domain model | 0% | [ ] task state and thresholds<br>[ ] interval schedule across clock changes<br>[ ] idempotent completion<br>[ ] persistence and migrations |
| 1.4 Collection calendar | 0% | [ ] calendar for five waste types in YAML<br>[ ] holiday overrides<br>[ ] trash due-time rules |
| 1.5 Scheduler and notifications | 0% | [ ] scheduler publishing retained state<br>[ ] Telegram adapter<br>[ ] notification log<br>[ ] escalation<br>[ ] calendar renewal reminder |
| 1.6 Firmware | 0% | [ ] nine buttons and LEDs mapped by configuration, two groups<br>[ ] disconnected indication<br>[ ] long-press undo |
| 1.7 Deploy | 0% | [ ] stack on the production host<br>[ ] broker authentication and ACLs<br>[ ] backup and restore<br>[ ] runbooks |
| 1.8 Real use | 0% | [ ] two weeks of real use |

## Documentation

- [Documentation map and reading protocol](docs/README.md)
- [Product specification](docs/product/project-specification.md)
- [Architecture (arc42)](docs/arc42/README.md) and [decisions](docs/arc42/decisions/README.md)
- [Roadmap](docs/roadmap.md): Step 1 MVP, then seven expansions
- [Open decisions](docs/open-decisions.md)
- [Development](docs/development.md) and [operations](docs/operations/README.md)
- [Printed parts](hardware/README.md): 3D models and fit test plates
- [Agent instructions](AGENTS.md) and [contributing](CONTRIBUTING.md)
- [Method guides](docs/guides/README.md) from the FounDaTionZy foundation

## Checks

The only working commands today are the documentation checks (Python 3.11 or newer).
Run from the repository root. On Windows use `python` instead of `python3`
(`python3` there opens a Microsoft Store shortcut, not your installed Python).

```sh
python3 scripts/check_docs.py --initialized
git diff --check
```

## License

Kronos is released under the [MIT License](LICENSE), which also covers the
reused documentation foundation ([OD-020](docs/open-decisions.md)).
