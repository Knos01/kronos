# Increment 1.2: backend skeleton verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.2 (walking skeleton), PR B
  (split by the owner into B1, build setup, and B2, `done` logging)
- Decisions: [AD-016](../../../arc42/decisions/AD-016-backend-skeleton-conventions.md), AD-013, AD-014

## 2026-11-22: PR B1 build setup, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/` on branch `build/step-1-backend-build`.

**Environment:** Windows 11, Java `21.0.13.1` (Temurin; this is also the
Windows setup step 5 check: `java -version` printed `openjdk version
"21.0.13.1"` and `Temurin`), Gradle 9.9.1 through the wrapper, Spring Boot
4.2.0, Kotlin 2.4.21.

| Check | Command (in `backend/`) | Result |
| --- | --- | --- |
| Wrapper download checksum | first `./gradlew` run | Gradle 9.9.1 downloaded and accepted with `distributionSha256Sum` |
| Build | `./gradlew build` | `BUILD SUCCESSFUL`; `kronos-backend.jar` produced; no tests exist yet |
| Start | `java -jar build/libs/kronos-backend.jar` | `Started KronosApplicationKt in 0.967 seconds`, then exits (nothing keeps it running yet) |

**Not verified:** the Mac.

## 2026-11-22: PR B2 `done` logging, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/` on branch `feat/step-1-done-logging`; RED at
commit `c5a8f79` (test without subscriber), GREEN at `0e7e0b5`.

**Environment:** as for B1, plus Docker 29.9.3 (Docker Desktop), image
`eclipse-mosquitto:2.0.22` started by Testcontainers, HiveMQ MQTT Client
1.4.2, JUnit 6.1.3 and Testcontainers 2.0.5 from Spring Boot's BOM.

**Boundary:** real Mosquitto with the committed `infra/mosquitto/config/mosquitto.conf`
and `acl`; users `backend` and `panel` with throwaway test passwords created
inside the container. A test client logs in as `panel` and publishes
`home/task/fountain/done` with QoS 1; the backend runs in the same JVM as the
test. No fakes. No database (increment 1.3).

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED, `c5a8f79` | `./gradlew test` | 1 test, 1 failed: the application started and the panel's publish succeeded, but the output did not contain `done.received task=fountain` (AssertJ "to contain") |
| GREEN, `0e7e0b5` | `./gradlew test` | 1 test, 0 failures, 0 errors, 0 skipped; log line `dev.kronos.mqtt.DoneEventSubscriber : done.received task=fountain` |

Before the split, the same code also passed in PR #10 (closed), where a
refactor removed a shutdown warning (`MQTT client is not connected`); B2
already contains that refactor, and the GREEN run shows no warning.

**Not verified:** the Mac; `./gradlew bootRun` against the long-running
development broker in `infra/` with the passwords from `infra/.env`;
persistent-session delivery across a backend restart (Step 1 exit criterion 3,
needs its own test).

## 2026-11-23: PR B2 owner check, `bootRun` against the development broker, Windows PC

**Change verified:** `backend/` on branch `feat/step-1-done-logging` at
`e0c7950` (merged into `main` as `9d504b7`, PR #12).

**Environment:** as for B2; the long-running Mosquitto from `infra/compose.yaml`
with the real users and the passwords from `infra/.env`. Run by the owner.

**Boundary:** the backend started with `./gradlew bootRun`; the owner published
`home/task/fountain/done` as `panel`. No test harness, no
database.

| Check | Result |
| --- | --- |
| Start | `Started KronosApplicationKt in 1.535 seconds`; the process kept running (Gradle shows `bootRun` at 85% EXECUTING, which is expected) |
| `done` event | `dev.kronos.mqtt.DoneEventSubscriber : done.received task=fountain` |

**Not verified:** the Mac; persistent-session delivery across a backend
restart (Step 1 exit criterion 3, needs its own test).

## 2026-12-19: Go skeleton, Windows PC (owner's machine), run by the agent

**Change verified:** `backend/` on branch `build/step-1-go-skeleton`
(AD-017). The Kotlin records above are about the earlier prototype, which is
not in this repository; they stay as history.

**Environment:** Windows 11, Go 1.27.5 (windows/amd64), standard library only.

**Boundary:** unit test of `run` in `cmd/kronos` with an in-memory JSON
logger and an already-cancelled context. No broker, no database, no fakes.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test ./...` with an empty `run` | `FAIL TestRunLogsStartAndStopEvents`: `events = [], want [backend_started backend_stopped]` |
| GREEN | `go test -count=1 -v ./...` | `PASS TestRunLogsStartAndStopEvents`; `ok github.com/Knos01/kronos/backend/cmd/kronos` (1 test) |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

**Not verified:** the Mac; a manual `go run ./cmd/kronos` stopped with
Ctrl+C (the test covers the same path through a cancelled context); the CI
run is recorded in the pull request.
