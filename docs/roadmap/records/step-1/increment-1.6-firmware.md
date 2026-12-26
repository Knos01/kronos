# Increment 1.6: firmware, and its backend part

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.6; FR-015 to FR-018, FR-021 and FR-022 in the [product specification](../../../product/project-specification.md)
- Decisions: OD-010, OD-019 and OD-029 in the [OD register](../../../open-decisions.md); [task state and MQTT contract](../../../workflows/task-state-and-mqtt.md)
- Newest runs at the end.

## 2026-12-22: undo in the backend, Windows PC (owner's machine), run by the agent

**Change verified:** `home/task/{id}/undo` cancels the latest completion if it
is less than 10 minutes old (FR-021), on branch `feat/step-1-undo`.

**Environment:** Windows 11, Go 1.27.5, Docker Desktop with `postgres:17.12`
and `eclipse-mosquitto:2.0.22`. **Boundary:** the store and the subscriber
against the real services; the handler with a fake store; the whole backend
against both, with an injected clock and a test client as the panel.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -p 2 ./internal/domain ./internal/store ./internal/mqtt ./internal/notify ./cmd/kronos` with stubs (commit "test: expect an undo to cancel…") | `FAIL`: 10 of the 11 new tests; the one about notifications passes, because the notification log already remembers the red period. The test of a retained `undo` came with the implementation |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 157 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: the 10-minute limit at its boundary; the earlier completion counts
again and the undone one stays in the table; nothing to undo; a new press right
after an undo; retained and malformed events refused; a failed read or write
logged; no second first message for the restored red period. End to end: a
press turns an overdue task green, and the undo turns it red at once.

**Not verified:** a long press on the real panel.

After the agent review: tests for an `undo` queued while the backend is
offline, for the log line of a retained one, and for two tasks done at the same
instant; they passed at once, because the behaviour existed, and each kills a
mutant that survived before. `ok`, 159 top-level tests. The reviewer also ran
the migration up, down and up again on PostgreSQL 17.12 with existing rows, and
tried `infra/mosquitto/config/acl` on a throwaway Mosquitto 2.0.22 with made-up
logins: the panel could publish `undo` and the backend received it.

## 2026-12-22: backend status, Windows PC (owner's machine), run by the agent

**Change verified:** `home/device/backend/status` says whether the backend is
running (OD-029), on branch `feat/step-1-backend-status`.

**Environment:** as above. **Boundary:** the subscriber against real Mosquitto
2.0.22, through a TCP relay that the test cuts and restores; a test client as
the panel.

| Phase | Command (in `backend/`) | Result |
| --- | --- | --- |
| RED | `go test -count=1 -run Status ./internal/mqtt` (commit "test: expect the backend to publish whether it is running") | `FAIL`: both new tests, `no status within 10 s, want "online"` |
| GREEN | `go test -count=1 -p 2 ./...` | `ok` for all nine packages; 161 top-level tests |
| Format and vet | `gofmt -l .`, `go vet ./...` | no output |

Covered: `online` after the start; `offline` after a clean stop and after a cut
connection; `online` again after the reconnect; each both for a connected panel
and for one that connects later.

**Access list**, on two throwaway Mosquitto 2.0.22 with made-up logins, driven
with `mosquitto_pub` and `mosquitto_sub`: with the new
`infra/mosquitto/config/acl` the panel and the backend read `online`, and a
status published by the panel was dropped. With the old file the backend's
login and publish looked successful, but nobody received the status.

After the agent review: a start that gave up, or a stop soon after a reconnect,
could leave `online` on the broker, because the connect handler published it
after `offline`. A test holds back the broker's answer to the subscription: it
failed in 8 of 8 runs before the fix and passed in 12 of 12 after it. A second
new test checks that `online` waits for the subscription. `ok`, 163 top-level
tests. The reviewer measured `offline` 46 seconds after a connection went
silent, and found that a broker killed together with the backend comes back
with the old `online` (known limit in the contract).

**Not verified:** the white LED on the real panel.

## 2026-12-23: panel logic on the computer, Windows PC (owner's machine), run by the agent

**Change verified:** `firmware/lib/panel`, the button and LED logic of the
panel, on branch `feat/step-1-firmware-logic`.

**Environment:** `python:3.12-bookworm` container with PlatformIO 6.2.0,
platform `native` 1.2.1 and Unity 2.6.1. **Boundary:** plain C++ with a
simulated clock. No ESP32, button, LED or broker.

| Phase | Command (in `firmware/`) | Result |
| --- | --- | --- |
| RED | `pio test -e native` with stubs (commit "test: expect the panel's button and LED logic") | 15 of the 17 tests fail; the two others expect nothing to happen |
| GREEN | `pio test -e native` | 17 of 17 pass, no compiler warnings (`-Wall -Wextra -Werror`) |

Covered: a press counts once, on release, also with bouncing contacts; a hold
of 2 seconds is an undo and never also a completion; a button held at power-on
and a cancelled press report nothing; the wrap-around of the clock; the colour
of each state; an unknown or missing state is off; everything dim blue without
the broker; the white LED unless the backend is `online`; no press without the
broker, but presses count while only the backend is stopped.

Ten mutants: nine fail the tests. The tenth, a button that starts as released,
behaves the same, because its level starts as pressed.

After the agent review: `Cancel` did not stop a press still in its first 30
milliseconds, so a tap after a blocked main loop could read as a long press and
undo a completion. The new test failed before the fix ("Expected 0 Was 1") and
passes after it. Tests were also added for the exact debounce time, the clock
wrap during it, and for colours that differ. 20 of 20 pass, and ten mutants of
the corrected code all fail. The reviewer compiled the logic for the ESP32
(`espressif32@6.12.0`, Arduino core 2.0.17) without warnings; it did not run on
a device.

**Not verified:** anything on the real panel.

## 2026-12-23: the program for the ESP32, Windows PC (owner's machine), run by the agent

**Change verified:** `firmware/src/main.cpp` and the mapping of the nine tasks,
on branch `feat/step-1-firmware-esp32`.

**Environment:** as in the run above, plus `espressif32` 9.0.0 (Arduino core
4.0), Adafruit NeoPixel 1.16.0 and 256dpi MQTT 2.6.0. **Boundary:** the logic
and the mapping run on the computer; `main.cpp` is only compiled. **No board,
button, LED, Wi-Fi or broker was involved.**

| Phase | Command (in `firmware/`) | Result |
| --- | --- | --- |
| RED | `pio test -e native` with an empty mapping (commit "test: expect the panel's mapping...") | 4 tests fail: three on the mapping, and a press that continues while the main loop is blocked |
| GREEN | `pio test -e native` | 27 of 27 pass |
| Build | `pio run`, with a copy of `secrets.example.h` | success, no warnings from the project's code; 15% of RAM, 75% of flash |
| No secrets | `pio run` without `include/secrets.h` | stops and says which file to copy |

Mutants: 16, and all fail the tests.

**Not verified:** everything in the [bench check](../../../setup/panel.md#4-bench-check).

## 2026-12-24: Wi-Fi recovery, Windows PC (owner's machine), run by the agent

**Change verified:** the panel starts the Wi-Fi again after every 30 seconds
without it, on branch `fix/step-1-panel-wifi-recovery`. The agent review of #33
found that the ESP32 core gives up after some failures, by reading its source.

**Environment and boundary:** as in the run above; `main.cpp` is only compiled.

| Phase | Command (in `firmware/`) | Result |
| --- | --- | --- |
| RED | `pio test -e native -f test_wifi_watch` with a stub (commit "test: expect the panel to start the Wi-Fi again...") | the 3 new tests fail |
| GREEN | `pio test -e native` | 30 of 30 pass |
| Build | `pio run`, with a copy of `secrets.example.h` | success |

**Not verified:** a real Wi-Fi loss, which is a line of the
[bench check](../../../setup/panel.md#4-bench-check).

## 2026-12-26: firmware checks in CI, run by the agent

**Change verified:** `.github/workflows/firmware.yml`, on branch
`feat/step-1-firmware-ci`. No firmware code changed.

**Environment and boundary:** the test command in a `python:3.12-bookworm`
container with PlatformIO 6.2.0, on the owner's Windows PC. The two jobs
themselves run on GitHub; their result is on the pull request.

| Phase | Command (in `firmware/`) | Result |
| --- | --- | --- |
| RED | `pio test -e native` with `WifiWatch` changed to never restart the Wi-Fi | exit code 1, so the job fails |
| GREEN | `pio test -e native` | exit code 0, 30 of 30 pass |

**Not verified:** anything on the real panel.
