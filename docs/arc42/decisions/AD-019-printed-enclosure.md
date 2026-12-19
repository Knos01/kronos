# AD-019: 3D-printed panel enclosure, in sections

- Decision status: proposed
- Implementation status: partial (fit test plates delivered, see `hardware/models/`)
- Date: 2026-11-26
- Owner / decision authority: project owner
- Decide by: Step 3 start
- Related requirements / quality scenarios: FR-031, FR-059, FR-022, FR-018; QA-008
- Related ODs / experiments / step: OD-028; AD-004, AD-005; Steps 3, 4, 5, 6, 7, 8
- Supersedes / superseded by: none

## Context and forces

Step 3 moves the panel from the breadboard into an enclosure (FR-031). The owner
chose to print it (2026-11-25) and has a resin printer and a PLA printer. The
owner reviews only the final model in the slicer, and the repository keeps only
the final models (FR-059). Later steps add a display window (Step 6) and sensor
housings (Steps 4, 5, 7, 8), and the panel grows from 9 tasks to 12 after Step 2
([C-008](../../product/project-specification.md#constraints-and-confirmed-decisions):
no later module may require redoing earlier ones).

Fixed by existing decisions: one WS2812B strip on one data pin (AD-004). A strip
of 60 LEDs per metre has an LED every 16.7 mm, so a button pitch that is a
whole multiple of 16.7 mm puts an LED behind each button. A pitch of 50 mm uses
every third LED and fits a 30 mm button with room for a bezel. The firmware
mapping gives each button an LED index (AD-005), so using every third LED is
a configuration choice, not a firmware change.

## Options

1. **One enclosure with all positions printed at once.** Simple, but a new task
   or a changed layout means reprinting everything, and it may not fit the printer bed.
2. **Sections that join, one per group of buttons.** A new group or a repair is one
   new section. Needs a joint design and a continuous LED strip behind the sections.
3. **A bought enclosure.** No printing, but it constrains the layout and the owner
   already decided to print.

## Proposed decision and rationale

Option 2, with these rules:

- **Sections follow the task groups** (FR-022): "bring out for collection",
  "empty the kitchen bin", and the cat tasks. Each section is sized to fit the
  smaller printer bed (to be recorded in OD-028).
- **Materials.** PLA for the structure, the sections and the mounts. Resin for small
  precise parts: the translucent LED diffusers and the label frames with the task
  icons. Resin is brittle and is not used for load-bearing parts.
- **Button pitch is a multiple of the LED pitch** (proposal: 50 mm), set once in the
  design so a new button position never needs a new wiring rule.
- **Room to grow.** The first enclosure has 12 positions (9 tasks plus the 3 of Step 2),
  and the layout leaves space to add a section.
- **Parts per step.**

| Step | Printed part | Material |
| --- | --- | --- |
| 1 | Fit test plates (models delivered, not yet printed) and, if the owner wants it, a holder for the breadboard and strip | PLA |
| 3 | Panel sections with button holes, LED diffusers, label frames, back cover, wall mount | PLA and resin |
| 4 | Mount for the VL53L0X sensor at the fountain | PLA |
| 5 | Housing for the vibration sensor with a firm mount | PLA |
| 6 | A display window section, only if the OLED option is chosen (OD-016) | PLA |
| 7 | Wall housing for the presence sensor | PLA |
| 8 | Base for the kibble load cell | PLA |

Dimensions that depend on the real parts (button diameter and depth, panel
thickness, strip width) are not fixed here. They come from the printed fit test
and are decided in OD-028.

## Consequences

- Each printed part is delivered as a final model in `hardware/models/`, opened in
  the slicer for review. A changed dimension replaces the model.
- The enclosure design depends on the button size from the fit test (OD-028) and on a
  possible larger pack of buttons (FR-031 says a pack of 10, the panel needs 12;
  flagged against C-001).
- Joining sections needs a joint that holds without glue and a strip run that
  crosses the joints. The first section prototype tests it before the others are printed.

## Acceptance or resolution

Proposed by the agent on 2026-11-26 from the owner's direction of 2026-11-25
(print the enclosure, resin and PLA, reviewed in the slicer). Pending the owner's review.

## Implementation and evidence

Partial: two fit test plates (24 mm and 30 mm families) are in `hardware/models/`.
Nothing has been printed or measured yet, so no evidence about the fit exists.
