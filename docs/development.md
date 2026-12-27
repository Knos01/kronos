# Development and documentation checks

This checkout holds the Kronos documentation, a Python standard-library
checker, the local development services in `infra/` (verified on Windows;
see [Setup and local services](#setup-and-local-services)), and the backend
skeleton in `backend/` (see [Backend commands](#backend-commands)), and the
panel's logic in `firmware/` (see [Firmware commands](#firmware-commands)).

## Current commands

Use Python 3.11 or newer. No Python package installation is required.
Run from the repository root. On Windows use `python` instead of `python3`
(`python3` there opens a Microsoft Store shortcut, not your installed Python).

```sh
python3 scripts/check_docs.py
git diff --check
```

After initializing a derivative application's concrete baseline:

```sh
python3 scripts/check_docs.py --initialized
```

The initialized mode additionally rejects remaining `TBD(project)` fields in
the concrete product, arc42, roadmap, and Step 0 documents. Replace unknown
fields with a linked OD and honest status, not an invented answer. This mode
does not decide whether the owner accepted the result.

## What the checker covers

- Required baseline files and UTF-8 text hygiene: final newline, LF endings,
  and trailing whitespace in supported text files.
- Closed Markdown fences.
- Relative inline and reference-style links, target paths, and fragments for
  ordinary GitHub-style ATX headings in Markdown.
- Markdown discoverability from the root README/agent/contribution entry points.
- ADR/experiment records discoverable from their indexes.
- Roadmap rows linked to step documents, matching status, valid step statuses,
  and at most one selected active/blocked step.
- Twelve numbered arc42 sections.
- Unresolved project-field markers in initialized mode.

It supports this repository's Markdown conventions, not every extension of
Markdown. Use relative Markdown links, ATX headings, and simple destinations;
custom HTML anchors, generated docs, and other schemas need explicit tooling.

It does not check external URL availability, semantic correctness, complete
requirements, actual OD/ADR acceptance, application behavior, secrets, provider
capabilities, live repository settings, or CI enforcement. Review those directly.
A clean result does not make an application ready for release.

For `Required context` maps, the checker verifies supported links and anchors;
it does not assess completeness, correct reading-path selection, or whether an
agent followed the protocol. Review those against the requested outcome and its
dependencies. Context savings and reliable continuation require usage evidence.

The checker follows links to handoffs and historical records, but does not verify
that a handoff is current, its tree identity matches the checkout, an authorization
still applies, or an old result supports today's claim. Review those using the
[resume checks](guides/agent-workflow.md#resume-from-a-handoff) and
[history guide](guides/current-state-and-history.md).

## Hosted CI

[The documentation workflow](../.github/workflows/docs.yml) runs the checker
and committed whitespace checks on pushes to `main`, PRs targeting `main`,
and manual dispatch. It uses read-only contents permission, disables persisted
checkout credentials, pins its checkout action by commit SHA, and needs no
owner secrets or private accounts.

It does not install branch protection, metadata enforcement, Git hooks, harness
permission rules, or application test jobs. A workflow definition and an actual
successful run are separate facts. The project owner decides which checks
become required and verifies the live settings in explicit setup work.

## Setup and local services

Step-by-step setup for each development machine
([AD-013](arc42/decisions/AD-013-repository-layout-and-toolchain.md)):

- [Windows setup](setup/windows.md)
- [macOS setup](setup/macos.md)
- [Telegram bot setup](setup/telegram.md), written for PowerShell on Windows; the macOS commands are not written yet
- [Shared phone calendar setup](setup/shared-calendar.md), optional
- [Panel setup](setup/panel.md): wiring, first flash and bench check

The Windows and macOS guides cover the same tools in the same order: Git and GitHub CLI, Docker
Desktop, the local services, Go, PlatformIO, and later Terraform and the
AWS CLI. **Status:** Windows steps 1–4 verified; step 5 (Go) checks passed, its install command not yet; the rest not yet.

The local services in `infra/compose.yaml`:

| Service | Image | Reachable from | Purpose |
| --- | --- | --- | --- |
| `mosquitto` | `eclipse-mosquitto:2.0.22` | the home network, port 1883 | MQTT broker for the panel and the backend. Login and topic permissions required. |
| `postgres` | `postgres:17.12` | this machine only, port 5432 | Database for the backend |
| `backup` | `postgres:17.12` | nobody | Daily copies of the database, only with `--profile backend` ([runbook](operations/local-stack.md#backups)). Its tests need Docker and take about a minute: `bash infra/backup/test.sh`, last line `all passed`. CI runs them (`.github/workflows/backup.yml`) on every pull request that touches `infra/backup/` or `infra/compose.yaml` |
| `backend` | built from `backend/Dockerfile` | nobody: it opens no port | The backend itself, only with `--profile backend` ([runbook](operations/local-stack.md)) |

Two files hold secrets and are never committed: `infra/.env` (database
and broker passwords, Telegram token) and `infra/mosquitto/config/passwd` (broker passwords).

## Backend commands

The backend is written in Go ([AD-017](arc42/decisions/AD-017-go-backend.md)),
one module in `backend/`. Run these from `backend/`; the CI workflow
`.github/workflows/backend.yml` runs the same checks on every pull request
that touches the backend.

| Purpose | Command | Expected result |
| --- | --- | --- |
| Format check | `gofmt -l .` | No output |
| Static checks | `go vet ./...` | No output |
| Container image | `docker build -t kronos-backend .` | An image of about 10 MB (compressed) that holds only the binary and the TLS certificates; CI builds it and runs its `check` command |
| Build | `go build ./...` | No output; writes `kronos` (`kronos.exe` on Windows) in `backend/`, ignored by git |
| Tests | `go test ./...` | `ok` for each package with tests |
| Run locally | `go run ./cmd/kronos` with the variables below | JSON lines `backend_started`, `mqtt_connected`, `backend_ready` (with the task count), and one `state_published` per task; Ctrl+C prints `backend_stopped`. A missing variable prints `backend_failed` naming it, and exit code 1 |
| Check the task file and calendar | `go run ./cmd/kronos check` with `KRONOS_TASKS_FILE` and `KRONOS_CALENDAR_FILE` set | For each collection task, the next 5 collections with the times it turns yellow and red, and the calendar's last valid day; then `OK: N tasks`. Mistakes are listed all at once, with exit code 1; moves are checked last, and the output says when they were not. Needs no database or broker (OD-031) |
| Ask a running backend whether it works | `go run ./cmd/kronos healthcheck` with the same `KRONOS_HEALTH_ADDRESS` as that backend | No output and exit code 0; otherwise what fails, `database` or `broker`, and exit code 1 (OD-030) |

`go test ./...` includes integration tests against real PostgreSQL
(`internal/store`, testcontainers-go, OD-013). They need Docker running; without
it they fail instead of being skipped. On Windows, if a package fails in
`TestMain` with `rootless Docker is not supported on Windows`, rerun with
`go test -p 1 ./...` so the packages start their containers one at a time.
The `internal/mqtt` tests run the same way against real Mosquitto 2.0.22,
with anonymous access in a throwaway broker, and `cmd/kronos` runs the whole
backend against both.

The backend reads its settings from environment variables (AD-017):

| Variable | Required | Example | Meaning |
| --- | --- | --- | --- |
| `KRONOS_DATABASE_URL` | yes | `postgres://kronos:<password>@localhost:5432/kronos?sslmode=disable` | PostgreSQL connection; holds the database password from `infra/.env` |
| `KRONOS_MQTT_BROKER` | yes | `tcp://localhost:1883` | Broker address |
| `KRONOS_MQTT_USERNAME` | no | `backend` | Broker user; empty for a broker without logins |
| `KRONOS_MQTT_PASSWORD` | no | the `MQTT_BACKEND_PASSWORD` of `infra/.env` | Broker password |
| `KRONOS_TASKS_FILE` | yes | `config/tasks.example.yaml` | The task file; [`backend/config/tasks.example.yaml`](../backend/config/tasks.example.yaml) documents its format. The real one is private configuration. |
| `KRONOS_CALENDAR_FILE` | only with calendar tasks | `config/calendar.example.yaml` | The collection calendar; [`backend/config/calendar.example.yaml`](../backend/config/calendar.example.yaml) documents its format. The real one is private configuration, updated every year. |
| `KRONOS_TELEGRAM_TOKEN` | no | the token from BotFather | The Telegram bot; secret. Without both Telegram variables the backend runs, sends nothing and logs `notifications_disabled`; with only one it does not start. [Setup](setup/telegram.md) |
| `KRONOS_TELEGRAM_CHAT_ID` | no | `-1000000000001` | The household's group chat; private |
| `KRONOS_ICLOUD_USERNAME` | no | `somebody@example.com` | The Apple Account of the shared calendar; private. Without all three iCloud variables nothing is sent to Apple; with only some the backend does not start. [Setup](setup/shared-calendar.md) |
| `KRONOS_ICLOUD_PASSWORD` | no | an app-specific password | Secret |
| `KRONOS_ICLOUD_CALENDAR` | no | `Kronos` | The name of the calendar |
| `KRONOS_HEALTH_ADDRESS` | no | `127.0.0.1:8081` | Where `GET /healthz` answers (OD-030); no endpoint when empty. Use a loopback address: the endpoint has no login |

At start-up the backend checks the task file and the calendar, applies the migrations, copies
the tasks into the database (new tasks are added and changed ones updated;
none is deleted), and connects to the broker. **Verified 2026-12-20** on
Windows against throwaway PostgreSQL and Mosquitto containers without broker
logins. **Verified 2026-12-26** in a container against the `infra/compose.yaml`
services, with broker logins and the real settings
([record](roadmap/records/step-1/increment-1.5-done-buttons.md)).

## Firmware commands

The panel is written in Arduino C++ with PlatformIO
([AD-006](arc42/decisions/AD-006-firmware-toolkit.md)). `firmware/lib/panel`
holds the logic that needs no hardware: buttons, colours and when to restart
the Wi-Fi. Its tests run on the computer. `firmware/src/main.cpp` connects it to
the board, Wi-Fi and MQTT, and `firmware/include/config.h` maps buttons and LEDs
to tasks (AD-005).

The CI workflow `.github/workflows/firmware.yml` runs on every pull request that
touches the firmware, in two parallel jobs: `firmware-test` runs the tests below, and
`firmware-build` compiles the whole program for the ESP32 with the example
credentials. Nothing in CI runs on a board; that stays the owner's
[bench check](setup/panel.md#4-bench-check).

Run the tests from `firmware/`, one of the two ways. They cover the logic and
the mapping, not `main.cpp`:

| Needs | Command | Expected result |
| --- | --- | --- |
| Docker | `docker run --rm -v "${PWD}:/src:ro" python:3.12-bookworm sh -c "pip install -q platformio==6.2.0 && cp -r /src /fw && cd /fw && pio test -e native"` | `30 test cases: 30 succeeded` |
| PlatformIO and a C++ compiler (`g++`) | `pio test -e native` | the same |

**Verified 2026-12-24:** the Docker command, in Windows PowerShell. The second
one ran inside that container, not on Windows or the Mac.

Build for the board with `pio run`, which needs `include/secrets.h`; a copy of
`include/secrets.example.h` is enough to compile. **Verified 2026-12-24** in the
same container. Flashing: [panel setup](setup/panel.md).

## Add project-specific development guidance

**Status: planned.** Nothing below is executable yet. Commands are added only
after the owner's scaffold exists and each command has been run.

Components and toolchains ([AD-013](arc42/decisions/AD-013-repository-layout-and-toolchain.md)); versions are pinned in each component's PR:

| Component | Planned tooling | Decision |
| --- | --- | --- |
| Backend (`backend/`) | Go (latest stable at the skeleton PR), one module; `paho.mqtt.golang`; `log/slog` | [AD-017](arc42/decisions/AD-017-go-backend.md) (replaces AD-014 and AD-016) |
| Persistence | PostgreSQL 17; `pgx` with hand-written SQL; `goose` migrations embedded in the binary | [AD-017](arc42/decisions/AD-017-go-backend.md) |
| Local services (`infra/`) | Docker Desktop and Docker Compose with Mosquitto 2.0 and PostgreSQL 17 on the development machine (Mac or Windows) | AD-013; [Setup and local services](#setup-and-local-services) |
| Firmware (`firmware/`) | Arduino C++ with PlatformIO; Adafruit NeoPixel; 256dpi arduino-mqtt | [AD-006](arc42/decisions/AD-006-firmware-toolkit.md), AD-013 |
| PWA (Step 6) | Svelte | OD-016 |

Planned local gates for Step 1, to become real commands when they exist: backend
unit tests, backend integration tests (which need Docker), a firmware build, and
the documentation checks above. Hardware gates are the owner's local bench
checks and cannot run in hosted CI.

Agents write the code, tests, and setup in cohesive pull requests; a reviewer
agent reviews each one, and the owner decides one-way doors and open choices
(C-003, [AD-018](arc42/decisions/AD-018-agent-development-process.md)); see
[AGENTS.md](../AGENTS.md#kronos-project-constraints). Every tool the owner
must install gets numbered setup steps here, written when the tool is introduced.

Keep unit, contract/fake, real integration, and E2E boundaries explicit. Some
gates may require owner-controlled hardware, accounts, installed services, or
real models. Report those as local gates with exact results; do not replace
their dependencies and retain the same acceptance claim.

Language-specific docstrings, source layout, logging implementation, coverage
policies, and cross-platform support belong to the initialized project's
accepted choices. Planned commands must remain visibly planned.

## Project test strategy

During initialization or adoption, the agent proposes a concise strategy based
on requirements, architecture, risks, and existing tests. Explain the recommended
approach, meaningful alternatives, costs, and evidence limits. Suite layout,
tools, and thresholds follow the project; the foundation supplies the outline.

**Kronos strategy: accepted by the owner on 2026-11-15 (OD-013).** Testcontainers needs Docker on the Mac.

| Risk / behavior | Level | Real vs fake | Status |
| --- | --- | --- | --- |
| State thresholds, interval rule, DST in both directions, calendar and holiday moves, escalation bound, dedup window (FR-004, FR-007–FR-014) | Unit tests on the pure domain with an injected `Clock`. JUnit 5 and MockK (confirmed; JUnit 5's Jupiter API now ships as JUnit 6, AD-016). | No fakes needed in the domain. MockK only at ports. | Accepted |
| Completion persistence, migrations, notification log uniqueness | Integration | **Real PostgreSQL** (Testcontainers) | Accepted |
| Retained state to a fresh subscriber, QoS 1 duplicate, persistent session across a backend restart (FR-014, FR-016, QA-006) | Integration | **Real Mosquitto** (Testcontainers) | Accepted |
| Telegram sending and retry | Unit tests with a fake port. One manual real-bot check per release. | Fake in automation; real bot in manual evidence only | Accepted |
| Panel behavior: LEDs, debounce, reconnect (QA-001, QA-002) | Recorded bench checks on real hardware | Real device and real broker | Accepted |
| Production security (QA-009), backup and restore (OD-012), cost (QA-007) | Manual checks on the deployed system | Real | Accepted |

Notes:

- A test using a fake broker or database must not be reported as an integration result.
- No numeric coverage threshold is proposed. The edge-case list in the owner
  brief is the minimum regression set.
- Test-first: the agent writes a failing test, then the code, and reports the
  real runner output in the PR. The reviewer agent checks both (C-003, AD-018).

The general outline follows.

1. **Behavior and risk:** identify critical journeys, invariants, failure/recovery
   paths, and observable assertions. Include regressions for relevant defects.
2. **Verification boundaries:** select the levels needed, such as unit, contract,
   real integration, E2E, or model evaluations. State actual dependencies, where
   fakes are appropriate, and what each result can establish.
3. **Organization and reliability:** follow the language/ecosystem's conventions;
   describe test placement, fixtures, isolation, deterministic inputs, cleanup,
   and useful failure diagnostics. Keep assertions focused on behavior.
4. **Execution and evidence:** document verified commands, local/CI placement,
   required environments, revision identity, outcomes, and skipped/not-run gates.
5. **Acceptance and tradeoffs:** propose required checks and accepted gaps.
   Choose coverage targets or advanced techniques only when justified by risk
   and maintenance cost; no universal directory tree or numeric threshold applies.

The owner decides material guarantees, accepted risks, and required gates.
The agent handles reversible details within existing authorization. Record
agreed choices here and unresolved items in the
[OD register](open-decisions.md) with a deadline before they are relied on.
Use an ADR when the choice has significant architectural consequences.

### Test-first behavior changes

Use this default sequence within the agreed strategy:

1. **RED:** add a focused test for the intended behavior and run it against the
   unchanged implementation. Verify that it fails for the expected missing or
   incorrect behavior; infrastructure/setup errors do not establish RED.
2. **GREEN:** implement the behavior and run the focused test and affected checks.
3. **REFACTOR:** improve the design while keeping the relevant checks green.

A pure refactor starts from passing tests. If a new test already passes because
the behavior exists, retain useful regression coverage and record that fact.
Documentation-only changes use structural checks and review. When test-first is
impractical, record the reason and alternative validation in the change evidence;
resolve any resulting change to accepted guarantees or gates with the owner.
Preserve earlier authorization and avoid seeking approval for every test detail.

## Before publishing

Inspect the entire diff, run applicable checks, review private material, and
update affected indexes/statuses. Follow [the contribution process](../CONTRIBUTING.md)
and [the evidence template](templates/evidence-template.md).
