# AD-004: WS2812B addressable LEDs on a single pin

- Decision status: accepted
- Implementation status: planned
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: FR-003, FR-018, FR-031; QA-008
- Related ODs / experiments / step: EXP-001; Steps 1–3
- Supersedes / superseded by: none

## Context and forces

Each task needs a three-colour indicator. The planned ESP32-C3 Super Mini has few GPIOs. The Step 1 panel uses an
ESP32-WROOM-32, which has more, but sensor nodes may still use C3 boards.

## Options

1. WS2812B strip segments. All LEDs share one data pin.
2. Common RGB LEDs, which need three pins per LED.
3. Separate red, yellow, and green LEDs, which need three pins per task.

## Proposed decision and rationale

Option 1. One pin for all LEDs leaves room for 8–9 buttons. One 1 m strip
covers every expansion.

## Consequences

- WS2812B uses 5 V power and expects a 5 V data level. The ESP32 outputs
  3.3 V. Bench validation is in EXP-001, with a level shifter as the fallback.
- The driver is timing-sensitive (RMT peripheral). The library is chosen with AD-006.

## Acceptance or resolution

Accepted on 2026-11-09 by the project owner, as stated in the
owner brief: WS2812 LEDs instead of
classic RGB LEDs, with all LEDs sharing one pin. The agent recorded the owner's
stated decision during initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

## Implementation and evidence

Hardware received 2026-11-13. A first bench session (owner-reported,
[bench log](../../roadmap/records/step-1/bench-log.md)) confirmed the 3.3 V
data-level risk at 5 V supply. Not yet validated by EXP-001.
