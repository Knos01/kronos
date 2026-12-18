# EXP-002: Oracle Cloud Always Free can host the Kronos stack

- Outcome: not run. Runs only if the home server is not available at increment
  1.7 ([AD-012](../arc42/decisions/AD-012-home-server-production.md), 2026-11-14).
- Date / run ID: unset
- Owner: project owner (the account and actions are the owner's)
- Related requirement / OD / ADR / step: C-005; QA-007; AD-010, AD-011, OD-012; Step 1 increment 1.7
- Hypothesis and pass/fail criterion: in the owner's home region, an Always
  Free VM can be provisioned. It runs Mosquitto, PostgreSQL, and the backend
  containers within its memory, and it accepts TLS MQTT from the home network,
  at €0 charges. **Pass:** the VM is provisioned, the stack stays up for 72
  hours without OOM or reclamation, and the billing page shows €0. **Fail:** no
  capacity, OOM, or any charge.
- Source revision / configuration / fixture identity: unset
- Environment / versions / actual dependencies: unset
- Account, cost, permission, and fixture authorization: the owner creates and
  operates the Oracle account. Agents do not create accounts or enter payment
  details. No authorization has been recorded to run it.

## Procedure

Planned. The owner provisions the VM and installs Docker. A runbook will be
written from the actual steps after the run. No commands are recorded yet.

## Results

None.

## Interpretation and limits

Not applicable until run. A 72-hour run does not prove long-term
non-reclamation, so that remains a monitored risk.

## Decision and follow-up

Informs the AD-010 details. If it fails, the owner decides between staying on
the Mac or another host.
