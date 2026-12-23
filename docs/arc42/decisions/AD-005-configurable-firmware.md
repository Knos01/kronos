# AD-005: Firmware mapping is configuration

- Decision status: accepted
- Implementation status: partial
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: not applicable (accepted). The firmware toolkit is AD-006.
- Related requirements / quality scenarios: FR-018, FR-030; QA-008
- Related ODs / experiments / step: OD-014; Steps 1, 2
- Supersedes / superseded by: none

## Context and forces

Adding a task should mean adding a line, not rewriting firmware logic.

## Options

1. A mapping table (button pin → task ID → LED index) in firmware
   configuration, applied by re-flashing or OTA.
2. A mapping fetched at runtime from the backend over MQTT. No re-flash, but an extra protocol.
3. A mapping hard-coded in firmware logic.

## Proposed decision and rationale

Option 1, as stated by the owner. Option 2 is a possible later refinement that
Step 1 does not need.

## Consequences

- Adding a task still needs a firmware build and a flash (or OTA), with only
  the configuration changed. OD-014 records whether that is acceptable.

## Acceptance or resolution

Accepted on 2026-11-09 by the project owner, as stated in the
owner brief ("Configurable
firmware"). The agent recorded the owner's stated decision during
initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

## Implementation and evidence

`firmware/lib/panel` takes the mapping as data (`panel::Mapping`) and is tested
on the computer ([increment 1.6 record](../../roadmap/records/step-1/increment-1.6-firmware.md)).
The mapping of the nine tasks is `firmware/include/config.h`, checked by
`firmware/test/test_config`. It has not run on a board yet.
