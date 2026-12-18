# AD-001: Devices only publish events; the backend owns state

- Decision status: accepted
- Implementation status: planned
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: FR-015, FR-016, FR-017; QA-002, QA-006
- Related ODs / experiments / step: OD-010; Step 1
- Supersedes / superseded by: none

## Context and forces

Panels and sensors are cheap, can be re-flashed, and reboot often. The
household needs one consistent view of each chore across the panel, Telegram,
and later the PWA. Schedule logic (calendars, DST, escalation) is the hardest
part and is the Kotlin practice target.

## Options

1. **Event-only devices.** Devices publish `done` and display retained state.
   All logic lives in the backend.
2. **Smart devices.** The firmware keeps timers and colours locally and syncs with the backend.
3. **Hybrid.** Local fallback timers on the device when the backend is unreachable.

## Proposed decision and rationale

Option 1. One source of truth, no logic duplicated in firmware, sensors become
interchangeable with buttons, and the logic stays in the Kotlin practice target.

## Consequences

- Without the backend or broker, LEDs show the last retained state, which may
  be stale. Presses while offline are lost unless they are queued (OD-010).
- Firmware stays small and configuration-driven (AD-005).
- Revisit if offline operation at home becomes a real problem in use.

## Acceptance or resolution

Accepted on 2026-11-09 by the project owner, as stated in the
owner brief: buttons and sensors only
publish MQTT events, and due dates, states and notifications all live in the
backend. Scope: exactly what the brief states. The agent recorded the owner's
stated decision during initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

## Implementation and evidence

None. No code or configuration exists.
