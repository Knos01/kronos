# AD-003: Generic MQTT topics with retained state

- Decision status: accepted, including the payload, QoS, deduplication, and
  `undo` topic details in the [workflow contract](../../workflows/task-state-and-mqtt.md)
  (2026-11-15).
- Implementation status: planned
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: FR-014, FR-015, FR-016; QA-002, QA-003
- Related ODs / experiments / step: EXP-001; Step 1
- Supersedes / superseded by: none

## Context and forces

Buttons and sensors must be interchangeable, and a rebooted device must show
the right colours immediately.

## Options

1. `home/task/{id}/done` (devices to backend) and `home/task/{id}/state`
   (backend to devices, retained).
2. Per-device topics (`home/panel1/button3`), with the mapping done in the backend.
3. One topic with a JSON payload that names the task.

## Proposed decision and rationale

Option 1, as stated by the owner. The task ID is the routing key, so sources
are interchangeable. Broker-retained messages recover state without a
request/response protocol.

## Consequences

- Deleting a task needs an explicit clear of its retained message (an empty
  retained payload) so devices do not show a ghost state.
- Any client allowed to publish `done` can complete any task. ACLs limit this (AD-011).

## Acceptance or resolution

Accepted on 2026-11-09 by the project owner, as stated in the
owner brief ("Generic MQTT topics").
Scope: the two topic names and the retained `state` messages. The payload, QoS,
and deduplication rules are proposals in the contract. The agent recorded the
owner's stated decision during initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

Contract details accepted on 2026-11-15 at Step 1 start (owner answers in the
agent conversation): `state` payload is the bare state ID, retained, QoS 1;
`done` payload is empty, QoS 1, timestamped by the backend on receipt; a second
`done` within 60 s counts once. The owner also accepted a third topic,
`home/task/{id}/undo` (empty payload, QoS 1), for the long-press undo (OD-019).

## Implementation and evidence

None. No code or configuration exists.
