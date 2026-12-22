# Kronos

A home chores dashboard that keeps recurring chores from being forgotten. A
small ESP32 panel has one button and one WS2812B LED per task: green when the
task is up to date, yellow when it is nearly due, red when it is overdue. A
backend owns the schedules and the waste-collection calendar, and sends
Telegram notifications when something turns red. It starts with two tasks,
taking out the trash and refilling the cats' water fountain, for under €50 of
hardware.

**Current capability:** a Go backend (`backend/`) that reads its settings,
task file and waste-collection calendar, migrates PostgreSQL, stores the
`done` presses it receives over MQTT, once per press, and keeps every task's
state (green, yellow, red) retained on the broker, and writes to the household
on Telegram; the button and LED logic of the panel (`firmware/`), tested on the
computer only; local development services (MQTT broker and database in
`infra/`); and the documentation baseline. Nothing runs on the ESP32 yet, and
nothing is deployed.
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

**Step 1: 15 of 26 items, 58%**

| Increment | Done | Items |
| --- | --- | --- |
| 1.1 Hardware | 50% | [x] parts received<br>[ ] DC adapter for the breadboard power module (open purchase) |
| 1.2 Walking skeleton | 75% | [x] Mosquitto and PostgreSQL in Docker Compose<br>[x] backend receives and logs `done`<br>[x] firmware project and button logic<br>[ ] ESP32 publishes a message on the bench |
| 1.3 Domain model | 100% | [x] task state and thresholds<br>[x] interval schedule across clock changes<br>[x] idempotent completion<br>[x] persistence and migrations |
| 1.4 Collection calendar | 67% | [ ] calendar for five waste types in YAML<br>[x] holiday overrides<br>[x] trash due-time rules |
| 1.5 Scheduler and notifications | 100% | [x] scheduler publishing retained state<br>[x] Telegram adapter<br>[x] notification log<br>[x] escalation<br>[x] calendar renewal reminder |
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

The backend checks need Go and a running Docker engine (the tests start real
PostgreSQL and Mosquitto); the [development guide](docs/development.md#backend-commands)
has every command, the settings to run the backend, and a workaround for a
Docker error on Windows.

```sh
cd backend
gofmt -l .
go vet ./...
go test ./...
cd ..
```

The documentation checks are a small Python tool (Python 3.11 or newer), run
from the repository root. On Windows use `python` instead of `python3`
(`python3` there opens a Microsoft Store shortcut, not your installed Python).

```sh
python3 scripts/check_docs.py --initialized
git diff --check
```

## License

Kronos is released under the [MIT License](LICENSE), which also covers the
reused documentation foundation ([OD-020](docs/open-decisions.md)).
