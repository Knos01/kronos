# AD-014: Spring Boot with Spring Data JPA for the backend

- Decision status: superseded by [AD-017](AD-017-go-backend.md) on 2026-12-18
- Implementation status: not applicable (superseded; the backend is written in Go, AD-017)
- Date: 2026-11-18
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: C-004, C-006; QA-003, QA-006
- Related ODs / experiments / step: OD-013; AD-013; Step 1 increment 1.2 onwards
- Supersedes / superseded by: superseded by [AD-017](AD-017-go-backend.md); supersedes [AD-007](AD-007-backend-framework.md) (Ktor) and [AD-008](AD-008-persistence-library.md) (Exposed with Flyway)

## Context and forces

C-004 left the framework open between Spring Boot and Ktor, with Ktor if in
doubt. AD-007 picked Ktor on 2026-11-15. On 2026-11-18 the owner chose Spring
Boot. No backend code exists yet, so switching costs nothing.

## Options

1. Spring Boot with Spring Data JPA (Hibernate) and Flyway.
2. Spring Boot with Spring Data JDBC and Flyway.
3. Keep Ktor with Exposed.

## Decision and rationale

Option 1. It is the most common Spring stack in teams, and C-004 now points to
it directly. Flyway stays: migrations remain plain SQL files, independent of
the mapping library.

## Consequences

- The domain core stays framework-free (arc42 section 5): Spring is used in
  the adapters and wiring, not in the state rules.
- Kotlin with JPA needs the `kotlin-spring` and `kotlin-jpa` compiler plugins
  (open classes and no-argument constructors for entities).
- MQTT stays on the HiveMQ MQTT Client (AD-013), wrapped in a Spring bean,
  rather than Spring Integration MQTT, which is built on Eclipse Paho.
- Integration tests can use Spring Boot's built-in Testcontainers support
  (OD-013 unchanged: real PostgreSQL and Mosquitto).
- Spring Boot uses more memory than Ktor. Fine for a laptop as the home server
  (AD-012); a check if the Oracle stopgap is used.

## Acceptance or resolution

Accepted on 2026-11-18 by the project owner in the agent conversation
("Spring Boot + Spring Data JPA").

## Implementation and evidence

None.
