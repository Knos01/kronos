# AD-013: Repository layout, toolchain, and development machines

- Decision status: accepted
- Implementation status: in progress (`infra/` exists; the Go `backend/` and `firmware/` follow)
- Date: 2026-11-15
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: C-003, C-006; QA-009
- Related ODs / experiments / step: AD-006, AD-007, AD-008, AD-011; EXP-001; Step 1 increment 1.2
- Supersedes / superseded by: the backend rows (layout language, backend build, backend MQTT client) are superseded by [AD-017](AD-017-go-backend.md) on 2026-12-18

## Context and forces

Increment 1.2 adds the first code. Agents write it and the owner reviews every
choice (C-003), so the layout and tools must be obvious to a reader and work
the same on both of the owner's machines.

## Decision and rationale

Chosen by the owner on 2026-11-15, from the agent's recommendations unless noted:

| Topic | Decision | Rejected alternative |
| --- | --- | --- |
| Development machines | **Both** the Mac and a Windows PC. Everything must work on either; setup steps cover both. | Mac only; Windows only |
| Repository layout | Top-level `backend/` (Kotlin, Gradle), `firmware/` (PlatformIO), `infra/` (Docker Compose, broker config) | `apps/backend`, `apps/firmware` |
| Backend build | Java 21 LTS (Temurin), Kotlin 2.x and the backend framework (Ktor at first; Spring Boot since 2026-11-18, AD-014) pinned to the latest stable at the time of the PR, Gradle wrapper with Kotlin build scripts, **one Gradle module** with packages per concern | Multi-module Gradle; Maven |
| MQTT client, backend | HiveMQ MQTT Client (actively maintained, persistent sessions) | Eclipse Paho Java |
| MQTT client, firmware | 256dpi `arduino-mqtt` (simple API, QoS 1 publish, retained, last will). The classic PubSubClient can only publish QoS 0, which the contract does not allow for `done`. | `espMqttClient` |
| Container runtime | Docker Desktop on both machines | OrbStack on the Mac |
| Development broker | Login and topic permissions (ACLs) from day one, as in production (AD-011) | Anonymous access until increment 1.7 |
| Increment 1.2 delivery | Three short PRs: `infra/`, then `backend/`, then `firmware/` | One larger PR |

## Consequences

- The docs' "the owner's Mac" for development now means "a development
  machine (Mac or Windows)". Shell commands in setup steps must work in both
  macOS Terminal and Windows PowerShell, or be given for each.
- Line endings stay LF in the repository on both machines (the documentation
  checker already enforces it for docs).
- Development broker passwords live in an untracked file
  (`infra/mosquitto/config/passwd`); the database password in an untracked
  `infra/.env`.

## Acceptance or resolution

Accepted on 2026-11-15 by the project owner in the agent conversation
(answers to the increment 1.2 decision questions).

## Implementation and evidence

`infra/` merged (PR #6) and verified on the owner's Windows PC on 2026-11-20:
[evidence](../../roadmap/records/step-1/increment-1.2-local-services.md). The Mac
is not verified. The `backend/` skeleton follows
[AD-016](AD-016-backend-skeleton-conventions.md); its integration test passes
on Windows ([evidence](../../roadmap/records/step-1/increment-1.2-backend-skeleton.md)).
`firmware/` compiles, and has not run on a board yet
([evidence](../../roadmap/records/step-1/increment-1.6-firmware.md)).
