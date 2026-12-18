# AD-016: Backend skeleton conventions

- Decision status: superseded by [AD-017](AD-017-go-backend.md) on 2026-12-18
- Implementation status: partial (increment 1.2: build setup and `done` logging; increment 1.3c: schema, entities and the completion repository)
- Date: 2026-11-20
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: FR-015, FR-014; QA-006, QA-009
- Related ODs / experiments / step: OD-013; AD-013, AD-014; EXP-001; Step 1 increment 1.2
- Supersedes / superseded by: superseded by [AD-017](AD-017-go-backend.md)

## Context and forces

PR B of increment 1.2 creates `backend/`: a Spring Boot app that connects to
the development broker as `backend`, subscribes to `home/task/+/done`, and logs
each event, with one integration test against a real broker. No database yet
(increment 1.3). The owner reviews every choice (C-003), so the conventions
are fixed before the first line of code.

## Decision and rationale

Chosen by the owner on 2026-11-20, from the agent's recommendations:

| Topic | Decision | Rejected alternative |
| --- | --- | --- |
| Versions | Spring Boot 4.2.0, Kotlin 2.4.21, Gradle 9.9.1 (wrapper) | Spring Boot 4.1.3; Gradle 9.9.2 (one day old at the time) |
| Dependency versions | Gradle version catalog `gradle/libs.versions.toml`; Spring's BOM for Spring-managed libraries | Versions inline in `build.gradle.kts` |
| Settings | `backend/src/main/resources/application.yaml` for non-secret defaults; Spring imports `infra/.env` (its `KEY=VALUE` lines are valid properties) for secrets such as `MQTT_BACKEND_PASSWORD`. On the home server the same keys come from environment variables. | Environment variables only |
| Packages | Base `dev.kronos`, one package per concern: `domain` (pure rules, never imports Spring), `mqtt`, `persistence`, `telegram`, `config` | `com.knos01.kronos`; packages per feature |
| MQTT | Protocol 3.1.1 (same as the panel's library), HiveMQ async client with a callback per message, persistent session with the fixed client ID `kronos-backend` | MQTT 5; blocking client |
| Integration test broker | Testcontainers runs `eclipse-mosquitto:2.0.22` with the real `infra/` `mosquitto.conf` and `acl`, plus a password file generated in the test with throwaway test users, so login, ACL, and delivery are proven together | Anonymous test broker |
| Log format | Spring's console format with a stable event name and `key=value` fields, for example `done.received task=fountain` | JSON logs |
| Test style | JUnit 5 with AssertJ; test names as sentences in backticks; MockK only at fake ports | `kotlin.test` assertions |

Added by the owner on 2026-11-22, while writing PR B (which the owner then
split into B1, build setup, and B2, `done` logging, to keep reviews short):

| Topic | Decision | Rejected alternative |
| --- | --- | --- |
| JUnit version | JUnit 6 (the Jupiter API, successor of JUnit 5) at the version Spring Boot's BOM sets; "JUnit 5" above and in the test strategy means this API | Overriding the BOM to pin JUnit 5 |
| MQTT client version | HiveMQ MQTT Client 1.4.2 (latest stable); Netty at the version Spring Boot's BOM sets (4.2), proven by the real-broker test | Pinning Netty 4.1, the version the client was built with |
| Gradle wrapper | Generated once with a temporary Gradle 9.9.1 outside the repository; build files written by hand; the wrapper verifies the download's SHA-256 (`distributionSha256Sum`) | Spring Initializr project; wrapper without checksum |

## Consequences

- Running the backend tests needs Java 21 and Docker on the machine.
- The domain package stays testable without Spring or a broker.
- Adding JPA and Flyway (AD-014) happens in increment 1.3; PR B has no
  database dependency, so it starts without PostgreSQL.

## Acceptance or resolution

Accepted on 2026-11-20 by the project owner in the agent conversation
(two rounds of questions for PR B).

## Implementation and evidence

Partial: PR B1 adds the build setup (wrapper, version catalog, build script,
application class); it builds and starts on the owner's Windows PC
([evidence](../../roadmap/records/step-1/increment-1.2-backend-skeleton.md)).
PR B2 adds the subscriber: `backend/` connects as `backend`, subscribes to
`home/task/+/done` with QoS 1 and a persistent session, and logs
`done.received task=…`; its integration test passes against real Mosquitto on
the same PC, and the owner saw the same log line with `bootRun` against the
long-running development broker. Not yet run on the Mac.
