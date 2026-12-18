# AD-018: Autonomous agent development with an agent reviewer

- Decision status: accepted
- Implementation status: planned (applies from the first pull request after this record)
- Date: 2026-12-18
- Owner / decision authority: project owner
- Decide by: not applicable (accepted)
- Related requirements / quality scenarios: C-002, C-003
- Related ODs / experiments / step: OD-003; all steps
- Supersedes / superseded by: none (changes C-003, 2026-11-15 version, and OD-003)

## Context and forces

Since 2026-11-15 agents wrote the code, and the owner decided every choice and
reviewed every short pull request (C-003). On 2026-12-18 the owner asked for
a different split. Agents develop the whole project and open the pull
requests. Another agent reviews each one, and the two agree and fix the
findings. The owner wants a summary of every choice, and to be asked whenever
the agents are unsure. Hardware, accounts, credentials, purchases and deploys
stay with the owner.

## Options

1. **Owner reviews and merges everything** (the 2026-11-15 rule).
2. **Agents merge everything** after their own review; the owner reads
   summaries.
3. **Split by reversibility:** agents merge reversible changes inside the
   recorded guideline; one-way doors wait for the owner.

## Decision and rationale

Option 3, chosen by the owner on 2026-12-18.

**Roles.** The author agent writes the code, the tests, and the pull request.
The reviewer agent gets a fresh context for every pull request: the diff, the
pull request text, and this guideline, but not the author's reasoning. It
reviews for correctness, readability, test quality, public safety, the diagram,
and the door classification. It posts its review as a pull request comment
ending in `Verdict: APPROVE` or `Verdict: REQUEST CHANGES` and a
`Door agreed:` line. Both agents use the owner's GitHub account, which cannot
approve its own pull request, so that comment is the approval of record.

**Agreement.** Every finding ends one of two ways. The author fixes it, or the
reviewer accepts the author's written reason. After two rounds without
agreement, the point goes to the owner with both positions.

**Door and merge.** Each pull request states its door in the template:

- **Two-way door:** a reversible change inside the recorded decisions. The
  author agent merges it (squash) after the reviewer approves and CI is green.
- **One-way door:** a change that is hard to reverse or new to the recorded
  decisions. This covers the database schema, the MQTT contract, a new external
  dependency or service, security, cloud resources, purchases, and anything
  needing an owner action. It also covers CI workflows (`.github/workflows/`), deleting or weakening
  existing tests or checks, and any change to the guideline: AGENTS.md,
  CONTRIBUTING.md, C-003, this ADR, the pull request template, and the
  `mermaid` skill. The owner merges it.
- **When unsure, one-way.** The author proposes the door; the reviewer must
  state it agrees (`Door agreed: one-way` or `Door agreed: two-way`). If
  they differ, the stricter door applies.

**When to ask the owner.** Ask on a one-way door, on a choice not covered by an
ADR or OD, and on a reviewer disagreement after two rounds. Questions come in
one batch, each with a recommendation, while work continues on everything that
does not depend on them. The agents decide reversible internal details
themselves (names, function structure, test layout) and list them.

**Summaries.** Choices are reported in three places:

- each pull request's "Decisions in this PR" section;
- a short chat summary to the owner at the end of each session or batch: what
  was merged, what the agents decided alone, and what waits for the owner;
- a handoff in the repository.

**Pull requests.** One cohesive change per pull request, with a soft target of
about 400–500 changed lines excluding lock and generated files. A larger pull
request explains why. Every pull request has a Flow section with a Mermaid
diagram of what it adds or changes, drawn with the repository's `mermaid`
skill (`.claude/skills/mermaid/`).

**Unchanged rules.**

- Test-first, with the real failing output shown before the fix.
- Readable code.
- Public-safe content, and no secrets.
- Owner-only actions stay with the owner.
- The C-002 gates between steps.

Autonomous work stops at an owner action or a gate, and leaves a handoff.

## Consequences

- The owner no longer reads every line. Safety rests on the reviewer, CI, the
  door rule, and the summaries.
- The backend needs CI before the first agent merge: a two-way door cannot
  merge without green checks.
- Nothing on GitHub enforces the door rule while branch protection is off; the
  rule relies on the agents following this record. Branch protection with
  required CI is a repository setting and stays the owner's choice.
- Reviewer and author are the same model family. The reviewer's fresh
  context reduces anchoring but is not an independent human review; the
  pull request says "agent review", never "independent review".

## Acceptance or resolution

Accepted on 2026-12-18 by the project owner in the agent conversation.
The owner gave these answers:

- the door split (option 3);
- a fresh reviewer per pull request, with two rounds before escalation;
- the escalation threshold;
- the three summary places;
- no hard 200-line cap, with a soft target instead;
- a Mermaid diagram in every pull request.

## Implementation and evidence

None yet.
