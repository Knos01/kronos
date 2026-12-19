# EXP-004: Home Assistant as the device layer under Kronos

- Outcome: not run
- Date / run ID: unset
- Owner: project owner
- Related requirement / OD / ADR / step: FR-040, FR-041; OD-022, OD-023; Step 10
- Hypothesis and pass/fail criterion: see below. The criteria are proposals until the owner approves them.
- Source revision / configuration / fixture identity: unset
- Environment / versions / actual dependencies: unset. Planned: Home Assistant on the home server (AD-012).
- Account, cost, permission, and fixture authorization: none granted. Installing Home Assistant and pairing devices are owner actions.

## Why this experiment

The owner wants blinds and lights controlled from one place, replacing Alexa
(FR-040), and agreed on 2026-11-25 to try Home Assistant as the device layer with
Kronos on top: task logic, reminders and voice in the Kronos backend, device
drivers in Home Assistant. OD-022 stays open until this experiment gives a result.

## Hypothesis

Home Assistant can operate the owner's blinds and lights, and the Kronos backend
can ask it to do so through one generic adapter, so Kronos holds no
device-specific driver.

## Pass / fail criteria (proposed)

1. Every blind and light on the owner's inventory can be operated from Home
   Assistant itself. A device that cannot is listed as a limit, not hidden.
2. A Kronos action (a test command from the backend) runs the matching device
   command: 10 of 10 attempts, with the latency recorded. A numeric latency target is
   set by the owner (OD-023); until then the measurement is recorded without a verdict.
3. Adding a device changes only Home Assistant's configuration, not Kronos code.
4. When Home Assistant is unreachable, Kronos logs the failure and keeps its chore
   functions running (C-010).
5. Whole-home actions ("all blinds down", FR-041) run on every included device.

## Procedure

Planned, not run. The device inventory (OD-022) comes first.

1. The owner lists the blinds, lights and current Alexa devices (no addresses or
   account names in the repository).
2. The owner installs Home Assistant on the home server and pairs the devices. The
   agent explains each step and never handles credentials.
3. The agent writes a small adapter in the backend behind a domain interface, tested
   against a fake, plus one integration check against the real Home Assistant.
4. Record counts, latencies and failures, including the unreachable case.

## Results

None. The experiment has not run.

## Interpretation and limits

Not applicable yet. A result about one set of devices does not prove other
brands work. Zigbee or other radios, if needed, are a purchase outside the
current budget table (C-001, C-009).

## Decision and follow-up

After a run the owner decides OD-022: keep Home Assistant under Kronos, move the
control into Kronos, or another path. An accepted result becomes an ADR.
