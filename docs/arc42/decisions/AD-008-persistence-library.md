# AD-008: Persistence library and migrations

- Decision status: superseded by [AD-014](AD-014-spring-boot-backend.md) on 2026-11-18
- Implementation status: not applicable (superseded; the Go backend uses pgx and goose, AD-017)
- Date: 2026-11-15
- Owner / decision authority: project owner
- Decide by: not applicable (accepted 2026-11-15)
- Related requirements / quality scenarios: FR-001, FR-006, FR-014; QA-006
- Related ODs / experiments / step: AD-007, OD-012, OD-013; Step 1
- Supersedes / superseded by: superseded by [AD-014](AD-014-spring-boot-backend.md)

## Context and forces

PostgreSQL is confirmed (C-006). The owner names "Exposed or JPA". The schema
holds tasks, completions, and a notification log, and needs versioned
migrations from day one, because history accumulates during real use.

## Options

1. **Exposed (DSL), with Flyway migrations.** Kotlin-idiomatic SQL with
   explicit transactions, and a natural fit with Ktor.
2. **JPA/Hibernate (Spring Data JPA), with Flyway.** Standard with Spring Boot,
   and common in enterprise teams. More implicit behavior to learn.
3. Plain JDBC or jOOQ, which the owner did not name.

## Proposed decision and rationale

Follow AD-007. Use **Exposed with Flyway** if the framework is Ktor, or
**Spring Data JPA with Flyway** if it is Spring Boot. Flyway is a proposal for
both, because plain SQL migrations stay readable and independent of the ORM.

## Consequences

- Integration tests should run against real PostgreSQL (Testcontainers,
  proposed in the [test strategy](../../development.md#project-test-strategy)).

## Acceptance or resolution

Accepted on 2026-11-15 by the project owner at Step 1 start, following AD-007:
**Exposed with Flyway** migrations.

## Implementation and evidence

None.
