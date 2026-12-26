# Increment 1.7: health check

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.7, brought forward for the [local stack](../../../operations/local-stack.md)
- Decision: OD-030 in the [OD register](../../../open-decisions.md)

## 2026-12-26: Windows PC (owner's machine), run by the agent

**Change verified:** `GET /healthz`, `kronos healthcheck` and the container
health check, on branch `feat/step-1-healthcheck`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** real database and broker; no
Telegram and no panel.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test` on the five touched packages, with stubs (commit "test: expect a health check of the running backend") | all 12 new or changed tests fail |
| GREEN | `go test -count=1` on all ten packages, in four parallel groups | `ok` for all ten |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

**Whole stack**, in a throwaway Compose project with made-up passwords and
tasks, no published ports, and a check every 2 seconds instead of 30:

| Action | Status in Docker | `kronos healthcheck` |
| --- | --- | --- |
| Start | `healthy` | not run by hand |
| Stop PostgreSQL | `unhealthy`, no restart | `failed: database`, exit code 1 |
| Start PostgreSQL | `healthy` | not run by hand |
| Stop Mosquitto | `unhealthy`, no restart | `failed: broker`, exit code 1 |
| Start Mosquitto | `healthy` | not run by hand |

After the agent review: a test of the whole backend loses the database and then
the broker through TCP relays, because without it a check wired to always pass
stayed green. It passed at once; each of those two mutants fails it. The
reviewer also paused Mosquitto instead of stopping it: the command failed only
after about 50 seconds, because nothing closes the connection.

**Not verified:** the stack with the real settings; the 30-second interval.
