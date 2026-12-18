# AD-010: Hosting path, from the Mac to the Oracle Cloud free tier

- Decision status: accepted for the path. The VM shape, region, and container
  layout are proposed.
- Implementation status: planned (feasibility experiment-gated by EXP-002)
- Date: 2026-11-09
- Owner / decision authority: project owner
- Decide by: the proposed details are due by Step 1 increment 1.7 start
- Related requirements / quality scenarios: C-005; QA-007
- Related ODs / experiments / step: OD-012; EXP-002; AD-011; Step 1
- Supersedes / superseded by: superseded by [AD-012](AD-012-home-server-production.md)
  for the long-term production host (2026-11-14). The Oracle stage remains valid
  as a stopgap if no home server exists at increment 1.7.

## Context and forces

The server must cost €0 (C-005). The Mac is available for development but is
not always on. The panel at home must reach the broker in production.

## Options

1. **The Mac in development, then the Oracle Cloud Always Free tier** (owner-stated).
2. A Raspberry Pi or other always-on home device. It adds hardware cost and is not in the brief.
3. Another cloud free tier.

## Proposed decision and rationale

Option 1, as stated by the owner. Proposed details: run the same Docker
Compose services (Mosquitto, PostgreSQL, backend) on one Always Free VM, which
keeps development and production alike. The shape (Ampere A1 or AMD micro) and
region depend on availability (EXP-002).

## Consequences

- Production makes the broker reachable from the internet, which requires AD-011.
- Oracle can reclaim idle Always Free instances, and capacity can be
  unavailable (risk, EXP-002).
- A single VM needs a backup policy (OD-012).

## Acceptance or resolution

The path was accepted on 2026-11-09 by the project owner, as stated in the
owner brief: "The server runs on the
Mac during development, then on the Oracle Cloud free tier at zero cost". The
shape, region, and container layout remain proposed. The agent recorded the
owner's stated decision during initialization. The owner confirmed this record on 2026-11-11 when accepting the Step 0 baseline.

On 2026-11-14 the owner moved long-term production to a home server
([AD-012](AD-012-home-server-production.md), resolving OD-021). This record keeps
its original meaning for the interim Oracle stage.

## Implementation and evidence

None. No Oracle account action has been taken by an agent.
