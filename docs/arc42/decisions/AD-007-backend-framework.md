# AD-007: Kotlin backend framework

- Decision status: superseded by [AD-014](AD-014-spring-boot-backend.md) on 2026-11-18
- Implementation status: planned
- Date: 2026-11-15
- Owner / decision authority: project owner
- Decide by: not applicable (accepted 2026-11-15)
- Related requirements / quality scenarios: C-004; QA-006
- Related ODs / experiments / step: AD-008, OD-013; Step 1
- Supersedes / superseded by: superseded by [AD-014](AD-014-spring-boot-backend.md)

## Context and forces

The owner requires Kotlin, with the framework still open and Ktor if in doubt
(C-004). The backend needs an MQTT
client, a coroutine scheduler, PostgreSQL access, an HTTPS client for Telegram,
and later REST endpoints. Practice value matters as much as feature coverage.

## Options

1. **Ktor.** Lightweight and coroutine-native, which suits the scheduler. You
   wire configuration and dependency injection yourself (more to learn, fewer
   hidden conventions). It pairs naturally with Exposed. MQTT through a plain
   Java or Kotlin client (for example Eclipse Paho or HiveMQ client) (**proposal**).
2. **Spring Boot (Kotlin).** Full ecosystem (Spring Data, scheduling,
   Actuator, Spring Integration MQTT), and is common in enterprise teams.
   Heavier memory use on a small VM. Coroutines are supported, but the
   framework is not coroutine-first.
3. **No framework** (plain Kotlin and libraries) until the REST API is needed.

## Proposed decision and rationale

Use Spring Boot if the owner prefers it by Step 1 start.
Otherwise use **Ktor**, per the owner's stated default. Either way the domain
core stays framework-free (arc42 section 5), which keeps a later switch
confined to the adapters.

## Consequences

- Ktor plus Exposed fits an Always Free VM comfortably. Spring Boot needs a
  memory check against the chosen shape (EXP-002).
- AD-008 (persistence library) follows from this choice.

## Acceptance or resolution

Accepted on 2026-11-15 by the project owner at Step 1 start (owner answers in
the agent conversation): **Ktor**, the owner's stated default. The domain core
stays framework-free.

## Implementation and evidence

None.
