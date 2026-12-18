# EXP-001: The ESP32 panel drives WS2812B and talks MQTT reliably

- Outcome: not run
- Date / run ID: unset
- Owner: project owner (owner-run on the bench. Probe code is agent-written and owner-reviewed, per C-003.)
- Related requirement / OD / ADR / step: FR-015, FR-016; QA-001, QA-002; AD-004, AD-006, AD-011; Step 1 (increments 1.2 and 1.7)
- Hypothesis and pass/fail criterion: with the toolkit chosen in AD-006, one
  ESP32-WROOM-32 dev board (ordered 2026-11-11) drives 2 WS2812B LEDs from
  3.3 V data through a 330 Ω series resistor without flicker.
  It publishes `done` with QoS 1, receives retained `state` within 2 s of
  reconnecting, and (part B) connects to a remote Mosquitto over TLS with
  username and password. **Pass:** all checks succeed on 10 repetitions.
  **Fail:** any wrong colour, missed retained state, or TLS handshake failure
  that cannot be fixed by configuration.
- Source revision / configuration / fixture identity: unset
- Environment / versions / actual dependencies: unset (needs the purchased
  hardware, the Mac broker for part A, and a TLS broker for part B)
- Account, cost, permission, and fixture authorization: hardware purchase by
  the owner (C-001). Part B needs a reachable TLS broker, which may depend on
  EXP-002. No authorization has been recorded to run it.

## Procedure

Planned and not executable yet. Part A runs on the LAN against Mosquitto on
the Mac: flash a probe, press 10 times, reboot 10 times, and observe the LEDs
and broker logs. Part B repeats it against a TLS listener. Probe code goes
under `experiments/EXP-001/`.

## Results

No run yet. Preliminary owner bench observations from 2026-11-13 (not a run:
no repetitions, versions, or MQTT) are in the
[Step 1 bench log](../roadmap/records/step-1/bench-log.md). With the strip at
5 V, the 3.3 V data signal was not recognized, even before the series resistor
was in place; at 3.3 V supply it worked with shifted colours. The run should
therefore include a level shift or the first-pixel trick at 5 V.

## Interpretation and limits

Not applicable until run.

## Decision and follow-up

Informs AD-006 (toolkit) and AD-011 (TLS, or the VPN fallback).
