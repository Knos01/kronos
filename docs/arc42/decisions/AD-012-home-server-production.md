# AD-012: Production runs on a home server; Oracle Cloud only as a stopgap

- Decision status: accepted
- Implementation status: planned (no home server available yet)
- Date: 2026-11-14
- Owner / decision authority: project owner
- Decide by: not applicable (accepted). Hardware details are settled when the
  laptop arrives.
- Related requirements / quality scenarios: C-005, C-010, C-012; QA-007, QA-009
- Related ODs / experiments / step: OD-021 (resolved), OD-012, OD-023, OD-024; EXP-002; AD-011; Step 1 increment 1.7
- Supersedes / superseded by: supersedes [AD-010](AD-010-hosting-path.md) for
  the long-term production host. AD-010 still governs the interim Oracle stage.

## Context and forces

AD-010 put production on the Oracle Cloud Always Free tier. The 2026-11-13
brief added "household data stays at home wherever practical" (C-012),
"works when the Mac is off" (C-010), and a preference for voice processing at
home (OD-023). A cloud host keeps the completion history (a record of when the
household is home) off-site, needs an internet-exposed broker (AD-011), and
leaves the panel without a backend whenever the home internet is down.

## Options

1. Oracle Cloud permanently (AD-010 as is).
2. An always-on home server, with Oracle as a stopgap until it exists.
3. Buy a home device (for example a used mini PC, about €70–100) at increment 1.7.

## Decision and rationale

Option 2. The target production host is an always-on home server: an old
laptop that the owner expects to be given, not available on 2026-11-14.

- If the laptop is available at increment 1.7 start, Step 1 deploys straight
  to it, and the Oracle stage and EXP-002 are skipped.
- If not, Step 1 deploys to Oracle Always Free as a stopgap (AD-010, AD-011,
  EXP-002 apply unchanged), and production migrates to the laptop once it
  arrives. The migration is its own roadmap item, placed under OD-024.
- Notifications still pass through Telegram's cloud. The owner accepts this:
  the database, history, and future voice processing stay home; only
  notification text leaves.

## Consequences

- The internet-facing broker security in AD-011 becomes temporary work if the
  Oracle stage happens. On the home server, the broker stays on the LAN.
  Remote access, if needed later (PWA), goes through a VPN or overlay, not open
  ports.
- C-005 ("server cost €0") becomes "no hosting fees; the home server's
  electricity is an accepted running cost" (roughly €10–25 per year for a
  laptop, estimate).
- The home server needs off-device backups (OD-012), because a disk failure at
  home loses the history.
- The laptop's CPU, RAM, and architecture are unknown. If it is x86, it matches
  the Mac's container images. Whether it can also run local voice is checked
  when OD-023 is decided.
- Migration is cheap by design: the same Docker Compose stack and a small
  PostgreSQL dump and restore.

## Acceptance or resolution

Accepted on 2026-11-14 by the project owner in the agent conversation, resolving
OD-021: home server as the target ("it will be like that in future versions"),
using a donated old laptop; Oracle as a stopgap if the laptop is not available
at increment 1.7; Telegram passing notifications through its cloud is
acceptable.

**Interim choice, 2026-12-27 (owner, in the agent conversation):** there is no
home server yet. For now the stack stays on the owner's Windows PC
([runbook](../../operations/local-stack.md)), for two weeks of real use, and the
Oracle stopgap is not started: it needs an account and more security work, and
would keep the household's history in the cloud. Accepted limit: messages wait
while the PC is off, so C-010 is not met. The home server stays the target.

## Implementation and evidence

No home server is available yet, and nothing is deployed to production. The
local stack runs on the owner's PC since 2026-12-26.
