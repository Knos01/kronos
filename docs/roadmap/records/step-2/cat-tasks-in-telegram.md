# Step 2: the cat tasks in Telegram

- Scope: [Step 2](../../step-2-more-cat-tasks.md), the part without the panel; FR-030, FR-002

## 2026-12-27: the local stack on the owner's Windows PC, run by the agent

**Change verified:** three interval tasks (`litter-box`, `bowls`, `kibble`)
added to the household's private task file; no code change and no new image.
**Boundary:** everything real.

| Check | Result |
| --- | --- |
| `docker compose --profile backend run --rm --no-deps backend check` | `OK: 12 tasks` |
| `docker compose restart backend` | `healthy`; `backend_ready` with 12 tasks |
| New states | `state_published` for the three tasks, `up_to_date` |

FR-002 holds for the code, but the backend had to restart to see the new tasks
(OD-014).

**Not verified:** a message for one of the three tasks, which count from this
start; the panel.
