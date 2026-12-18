# Step 0: Documentation baseline

Status: complete

## Intent

Turn the owner's Kronos brief into an honest, navigable, reviewable product and
delivery baseline. The baseline content was drafted on 2026-11-09 under the
owner's initialization request, and accepted by the owner on 2026-11-11.

## Required context

Follow the initialization path in
[the reading protocol](../README.md#required-reading-order) and
[the bootstrap guide](../guides/bootstrap.md) to reconstruct the full baseline.

| Concern | Canonical source | Why needed |
| --- | --- | --- |
| Owner input | Owner brief, 2026-11-09 | Source of every confirmed requirement |
| Requirements | [Specification](../product/project-specification.md), [journeys](../product/user-journeys.md), [glossary](../product/glossary.md) | What the owner reviews |
| Architecture | [arc42](../arc42/README.md), [ADR index](../arc42/decisions/README.md), [contract](../workflows/task-state-and-mqtt.md) | Accepted and proposed design |
| Decisions | [OD register](../open-decisions.md) | Items due at Step 0 exit and Step 1 start |
| Delivery | [Roadmap](../roadmap.md), [Step 1](step-1-mvp-trash-and-fountain.md) | Next step's gates |

## Prerequisites and start decisions

An application brief (received 2026-11-09) and authorized documentation
initialization scope (owner request, 2026-11-09). No implementation is authorized.

## Deliverables

- Consolidated product requirements, first-release scope, non-goals, journeys,
  and glossary.
- All twelve arc42 sections at the depth the application needs.
- Indexed ADRs with accurate decision/implementation status.
- Open questions with owners and explicit `Decide by` boundaries.
- A sequenced roadmap with per-step context maps, prerequisites and observable
  exit criteria.
- Project-specific agent constraints, development guidance, relevant workflow
  contracts, experiment gates, and operational needs.

## Non-goals

Application implementation, live account tests, deployment, privileged setup,
and acceptance of every proposed choice are not implied by documentation setup.
Hardware purchase is the owner's action and belongs to Step 1.1.

## Exit decisions

- [OD-001](../open-decisions.md): confirmed first-release scope and exclusions.
- [OD-002](../open-decisions.md): architecture choices needed before implementation.
- [OD-003](../open-decisions.md): validation, review, publication, and merge authority.
- [OD-004](../open-decisions.md): what agents may write. Resolved on 2026-11-09.
- [OD-007](../open-decisions.md): collection calendar inside Step 1.
- [OD-011](../open-decisions.md): repository visibility, license, personal data.
- Confirmation that AD-001–AD-005 and AD-010 correctly record the owner's stated decisions.

## Exit criteria

- The owner's requirements and exceptions are preserved without invented scope.
- Product, architecture, decisions, workflow, and roadmap agree.
- Proposed choices remain visibly proposed unless actually accepted.
- Future steps have useful outcomes, non-goals, observable criteria, evidence
  requirements and canonical context references; decisions due before the next
  step are identified.
- Project fields are populated, explicitly excluded, or replaced by linked ODs.
- New docs are indexed; structural checks and whitespace validation pass.
- The owner has reviewed and accepted this baseline with any stated limits.

## Evidence

- Baseline drafted on branch `docs/project-baseline` (2026-11-09) and updated
  with the owner's answers (2026-11-11). Not yet committed when acceptance was
  recorded.
- Structural validation on the working tree, 2026-11-11, Windows, Python 3.10
  (the documented minimum is 3.11):
  `python scripts/check_docs.py --initialized` reported PASS, and
  `git diff --check` reported no issues. Limits: these are structural checks
  only. They cannot judge requirement quality.
- Exit criteria assessment: requirements preserved (verbatim brief kept as the
  source record); documents agree (checked by review and links); proposals stay
  labeled; Steps 1–8 have outcomes, non-goals, criteria, evidence requirements,
  and context maps; no unresolved project fields remain (initialized-mode check);
  owner acceptance recorded below.
- Step 0 exit decisions: OD-001, OD-002, OD-003, OD-004, OD-007, and OD-011 are
  resolved in the [OD register](../open-decisions.md). Licensing was split into
  OD-020, due before the repository is made public.

## Owner acceptance

Accepted on 2026-11-11 by the project owner, in the initialization
conversation, after reviewing the documents. The owner answered the Step 0
questions: the collection calendar is in Step 1; the repository is private (at the time);
agents may merge a PR when explicitly asked; the baseline is accepted as
written. Limits: proposed ADRs and open ODs are not accepted by this. Step 1 is
not started. Completing Step 0 does not authorize implementation.
