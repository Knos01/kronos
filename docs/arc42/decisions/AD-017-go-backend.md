# AD-017: Go for the backend

- Decision status: accepted
- Implementation status: partial (skeleton with CI, domain rules, store with migrations, MQTT subscriber, configuration and wiring; the collection rules next)
- Date: 2026-12-18
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: C-004, C-005, C-006, C-010; QA-003, QA-006
- Related ODs / experiments / step: OD-013; AD-009, AD-012, AD-013; Step 1
- Supersedes / superseded by: supersedes [AD-014](AD-014-spring-boot-backend.md) and [AD-016](AD-016-backend-skeleton-conventions.md)

## Context and forces

C-004 asked for Kotlin. On 2026-12-18 the owner dropped that requirement and
asked for the language that best fits what the backend does. The backend:

- runs all the time on an old laptop (AD-012), with the Oracle free tier as a
  stopgap, so memory and start-up time matter;
- listens to MQTT 3.1.1, runs a scheduler, and computes dates and times in
  Europe/Rome across daylight-saving changes (AD-009);
- writes to PostgreSQL, sends Telegram messages, and later serves a REST API
  (Step 6) and talks to Home Assistant and a language model (Steps 10 to 13).

The owner chose the criterion "a balance": low resources, code that anyone can
read (C-003), and mature libraries for MQTT, PostgreSQL and Telegram. The
earlier Kotlin prototype was about 400 lines and is not part of this
repository, so switching is cheap now.

## Options

| Option | Typical memory | Delivery | Readability | Libraries |
| --- | --- | --- | --- | --- |
| **Go** | 15–30 MB | one static binary, small container image | high: small language, one formatter | Eclipse Paho, pgx, standard `net/http` and `time` with time zones |
| Kotlin with Spring Boot (AD-014) | about 300 MB | JVM | medium: annotations and framework conventions | complete |
| Python | 50–100 MB | interpreter and packages | high | best for Home Assistant, voice and ML; optional types |
| TypeScript on Node.js | 60–120 MB | Node.js and `node_modules` | medium | good; same language as a future PWA |
| Rust | 5–15 MB | static binary | low for newcomers | good, more complex |

## Decision and rationale

**Go**, chosen by the owner on 2026-12-18. It fits the criterion best: a small
footprint on the home server, a deliberately small language that reads the
same everywhere, and mature libraries. If voice or ML later needs Python, that
part runs as a separate service connected over MQTT or HTTP (C-008).

Conventions, chosen by the owner on 2026-12-18 from the agent's recommendations:

| Topic | Decision | Rejected alternative |
| --- | --- | --- |
| Version | The latest stable Go release when the skeleton is written, pinned in `go.mod` | An older release |
| Layout | `backend/cmd/kronos` (main and wiring); `backend/internal/domain` (pure rules, no I/O); `internal/store` (PostgreSQL); `internal/mqtt`; `internal/config` | One flat package; `ports`/`adapters` folders |
| MQTT | `github.com/eclipse/paho.mqtt.golang`, protocol 3.1.1, fixed client ID `kronos-backend`, persistent session | `eclipse/paho.golang` (MQTT 5 only) |
| PostgreSQL | `github.com/jackc/pgx/v5` with hand-written SQL in the store package | `sqlc` code generation; GORM |
| Migrations | `github.com/pressly/goose/v3` with the SQL files embedded in the binary and applied at start-up; the prototype's schema (tables `task` and `completion`) is re-created as the first goose migration | `golang-migrate`; Atlas; Flyway |
| Tests | The standard `testing` package with table-driven tests; `testcontainers-go` for real PostgreSQL and Mosquitto (OD-013 unchanged) | `testify` |
| Configuration | Environment variables for runtime settings and secrets; a YAML file for tasks and the collection calendar, read with `go.yaml.in/yaml/v3`; the YAML path comes from an environment variable | Viper; everything in YAML |
| Logs | `log/slog` in JSON with stable event names, for example `done_event_received` | Plain text logs |
| Time | `time.LoadLocation("Europe/Rome")` and an injected clock in the domain (AD-009) | The system time zone |
| Container image | Added with the deploy increment (1.7), not before | Building an image from the skeleton |

**Note, 2026-12-25 (owner direction):** the household uses the Telegram messages
before the panel is ready, so the container image comes before increment 1.7
([Step 1](../../roadmap/step-1-mvp-trash-and-fountain.md#deliverables)). The
other choices in the table are unchanged.

## Consequences

- The firmware stays Arduino C++ with PlatformIO (AD-006).
- Development machines need Go instead of Java 21 (AD-013); the setup guides
  change in the skeleton pull request, when the commands exist.
- The GitHub Actions workflow builds the backend, runs `go vet`, and runs the
  tests, including those against real PostgreSQL and Mosquitto.
- The domain rules of the Kotlin prototype (task state, interval schedule,
  completion policy, collection rules and calendar) are ported test by test.
- Error handling in Go is explicit and verbose; this is accepted for
  readability.

## Acceptance or resolution

Accepted on 2026-12-18 by the project owner in the agent conversation
(criterion "a balance", then "Go", then each convention above).

## Implementation and evidence

Partial. The skeleton (`backend/cmd/kronos`, the `Backend` CI workflow) is
verified in the [increment 1.2 backend skeleton record](../../roadmap/records/step-1/increment-1.2-backend-skeleton.md);
the domain rules, the store, the MQTT subscriber and the wiring in the [increment 1.3 record](../../roadmap/records/step-1/increment-1.3-domain.md).
