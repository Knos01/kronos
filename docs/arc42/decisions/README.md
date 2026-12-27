# Architecture decision index

Project ADRs for Kronos. "Accepted" records are the decisions stated in the
owner brief, recorded during
initialization and confirmed by the owner on 2026-11-11 (OD-002). No ADR has
implementation evidence yet.

Copy [the ADR template](adr-template.md) to `AD-NNN-topic.md`, using the next
unused identifier, and add it below. Preserve identifiers across supersession.

| ID / record | Decision | Decision status | Decide by | Implementation / evidence |
| --- | --- | --- | --- | --- |
| [AD-001](AD-001-event-only-devices.md) | Devices only publish events; the backend owns state | accepted | — | planned |
| [AD-002](AD-002-tasks-as-data.md) | Tasks are database records | accepted | — | planned |
| [AD-003](AD-003-generic-mqtt-topics.md) | `home/task/{id}/done` and retained `home/task/{id}/state` | accepted (details and `undo` topic 2026-11-15) | — | planned |
| [AD-004](AD-004-ws2812-leds.md) | WS2812B LEDs on one data pin | accepted | — | planned |
| [AD-005](AD-005-configurable-firmware.md) | Firmware mapping is configuration | accepted | — | planned |
| [AD-006](AD-006-firmware-toolkit.md) | Firmware toolkit: Arduino C++ with PlatformIO | accepted | — | planned |
| [AD-007](AD-007-backend-framework.md) | Backend framework: Ktor | superseded by AD-014 | — | not implemented |
| [AD-008](AD-008-persistence-library.md) | Persistence: Exposed with Flyway | superseded by AD-014 | — | not implemented |
| [AD-009](AD-009-derived-state-and-time.md) | Derived state, UTC storage, Europe/Rome rules, elapsed intervals | accepted | — | planned |
| [AD-010](AD-010-hosting-path.md) | Mac, then Oracle Always Free | accepted (path); superseded by AD-012 for the long-term host, still valid as the interim stage; shape and layout proposed | Step 1 increment 1.7 start (details, only if the Oracle stage happens) | planned; experiment-gated (EXP-002) |
| [AD-011](AD-011-broker-exposure-and-security.md) | TLS, per-client auth, and ACLs on the public broker | proposed | Step 1 increment 1.7 start | planned; experiment-gated (EXP-001) |
| [AD-013](AD-013-repository-layout-and-toolchain.md) | Repository layout, toolchain, MQTT libraries, Docker Desktop, both dev machines | accepted | — | in progress (`infra/` verified on Windows; `backend/` skeleton tested on Windows) |
| [AD-014](AD-014-spring-boot-backend.md) | Backend: Spring Boot with Spring Data JPA and Flyway | superseded by AD-017 | — | planned |
| [AD-015](AD-015-aws-with-terraform.md) | Small AWS footprint in Terraform: S3 backups, IAM, Bedrock agent, budget alarm | reopened 2026-12-18: provider and tools re-evaluated on merit | When the backup or assistant step starts | planned |
| [AD-016](AD-016-backend-skeleton-conventions.md) | Backend skeleton conventions (Kotlin): versions, version catalog, settings, packages, MQTT style, test broker, logs, test style | superseded by AD-017 | — | not in this repository (earlier prototype) |
| [AD-017](AD-017-go-backend.md) | Backend in Go: libraries, layout, tests, configuration, logs | accepted | — | planned |
| [AD-018](AD-018-agent-development-process.md) | Agent development with an agent reviewer; two-way doors merged by agents, one-way doors by the owner | accepted | — | planned |
| [AD-019](AD-019-printed-enclosure.md) | 3D-printed panel enclosure in sections, PLA structure and resin details | proposed | Step 3 start | partial (fit test plates) |
| [AD-020](AD-020-shared-phone-calendar.md) | Tasks in a shared iCloud calendar, for the phones without Telegram | proposed | merge of its pull request | implemented, not run against iCloud |
| [AD-012](AD-012-home-server-production.md) | Production on a home server (donated old laptop); Oracle only as a stopgap | accepted | — | planned |

A proposed ADR must have an owner and `Decide by` boundary matching its affected
roadmap step or another explicit gate. At the boundary, resolve it or record an
owner-directed deferral with consequences and a new deadline.

Accepted records need actual owner direction or an explicitly delegated decision
authority. Record acceptance independently from implementation evidence.
Use a new superseding record when changing an accepted decision; preserve the
old context and link both directions. Update relevant arc42 views, requirements,
workflow contracts, ODs, and roadmap in the same change.
