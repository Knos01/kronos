# AD-002: Tasks are data records

- Decision status: accepted
- Implementation status: planned
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: FR-001, FR-002, FR-019, FR-030; QA-008
- Related ODs / experiments / step: OD-014, OD-017; Steps 1, 2
- Supersedes / superseded by: none

## Context and forces

Seven expansions are planned. Each should be a configuration change rather than
a code change.

## Options

1. **Task records in the database** with fields `id`, `name`, `schedule type`,
   `interval`, `yellow threshold`, and `source`.
2. Tasks hard-coded in Kotlin. Simpler at first, but every task needs a deploy.
3. Tasks in a configuration file loaded at start. No table is needed, but every change needs a restart.

## Proposed decision and rationale

Option 1, as stated by the owner. Adding a task is an insert, not a deploy. How
the running backend notices a new record (polling, restart, or an admin
command) is open in OD-014.

## Consequences

- No task-specific code branches. New behavior types, such as the washer
  notification in Step 5, may not fit the model; see OD-017.
- Changes to the task schema are migrations and should stay backward compatible.

## Acceptance or resolution

Accepted on 2026-11-09 by the project owner, as stated in the
owner brief: "Tasks are data", and
adding a task is an insert, not a deploy. Scope: exactly the fields and
principle the brief states. The agent recorded the owner's stated decision
during initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

## Implementation and evidence

None. No code or configuration exists.
