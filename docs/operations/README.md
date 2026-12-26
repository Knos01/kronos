# Operations

**No production deployment exists.**
The whole stack can run on the owner's computer until then.

- [Run Kronos on the owner's computer](local-stack.md)
- [Runbook template](runbook-template.md)

## Planned operational concerns (Step 1)

Each runbook is written from the owner's actual procedure once it has been
performed.

| Planned runbook | Environment | Needed by | Related |
| --- | --- | --- | --- |
| [Local stack start and stop](local-stack.md) (Compose: Mosquitto, PostgreSQL, backend); written | Owner's Windows PC | Increment 1.2 | AD-012 |
| Flash and configure the panel (mapping, Wi-Fi, broker credentials) | Panel | Increment 1.6 | AD-005, AD-006 |
| Create the Telegram bot and configure chat IDs (owner-only, secrets outside Git) | Telegram | Increment 1.5 | OD-008 |
| Provision the Oracle VM and deploy the stack | Oracle Always Free | Increment 1.7 | AD-010, EXP-002 |
| Broker TLS certificates, user and ACL management | Oracle VM | Increment 1.7 | AD-011 |
| [Backup and restore of PostgreSQL](local-stack.md#backups); written for the local stack, the off-site copy is not | Owner's Windows PC; then the home server | Increment 1.7 | OD-012, AD-015 |
| Add or change a task, and edit the collection calendar (yearly) | Production | Step 1 calendar; Step 2 tasks | OD-006, OD-014 |
| Upgrade and rollback of the backend | Oracle VM | Increment 1.7 | — |

Each runbook names its environment, privileges, data boundaries, preconditions,
actual commands, expected observations, failure paths, cleanup/rollback, and
verification evidence. Never publish intended syntax as an installed command.

Keep secrets, native sessions, private datasets, and raw provider output out of
examples and evidence. Distinguish a local process restart from a demonstrated
backup restore or disaster-recovery test.
