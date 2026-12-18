# AD-015: A small AWS footprint, managed with Terraform

- Decision status: reopened on 2026-12-18. The provider (Bedrock or another),
  Terraform, and AWS are re-evaluated on merit at the steps that need them
  (OD-012 backups, FR-056 assistant). The needs themselves stay.
- Implementation status: planned (no AWS account action taken)
- Date: 2026-11-18
- Owner / decision authority: project owner
- Decide by: the proposed details are due before the first `terraform apply`
- Related requirements / quality scenarios: C-005, C-012; FR-043, FR-054, FR-056; QA-007
- Related ODs / experiments / step: OD-012, OD-024; EXP-003; AD-012
- Supersedes / superseded by: none

## Context and forces

Production runs on a home server (AD-012). Two needs fit the cloud anyway: an
off-site copy of the database backups (OD-012), and a language-model agent for
a Telegram assistant (FR-056) built on AWS Bedrock Agents. Both must stay
cheap (C-005) and reproducible, and AWS resources created by hand are hard to
review.

## Options

1. **Bedrock, S3 backups, and a budget alarm, all in Terraform.**
2. The same, plus an AWS EC2 instance replacing the Oracle stopgap (about
   €5–10 per month once free credits end).
3. Bedrock only; backups go elsewhere.

## Decision and rationale

Option 1, chosen by the owner on 2026-11-18. Terraform (in `infra/terraform/`)
defines:

- an S3 bucket for encrypted off-site database backups (OD-012), with
  versioning and an expiry rule;
- least-privilege IAM identities: one that can only upload backups, and one
  the backend uses only to call the Bedrock agent;
- the Bedrock agent, its action group, and its guardrail (EXP-003, then
  FR-056);
- a monthly AWS budget with an e-mail alarm, created before anything else.

Production hosting stays at home (AD-012); AWS hosts no Kronos service.

Proposed details (decided before the first `terraform apply`):

- Region: an EU region where Bedrock Agents and the chosen model are
  available (Frankfurt `eu-central-1` is the first candidate; to be checked).
- Terraform state: stored in its own S3 bucket with S3-native locking, so both
  development machines share it.
- Knowledge base: only with a low-cost vector store (S3 Vectors or pgvector).
  OpenSearch Serverless is excluded: it costs over €150 per month.
- Budget alarm threshold: €5 per month.

## Consequences

- C-005 changes from "no hosting fees" to "no hosting fees; AWS usage of a
  few euros a month at most, guarded by the budget alarm".
- C-012: the assistant sends task names, states, and the user's question to
  AWS in an EU region. Bedrock does not use them for training. The database,
  history, and backups (encrypted) are what stays under the owner's control.
- The owner creates the AWS account, enables model access, and holds all
  credentials. Agents never create accounts or handle keys.
- Terraform becomes a third toolchain on both development machines (setup
  steps when first used).

## Acceptance or resolution

Scope accepted on 2026-11-18 by the project owner in the agent conversation
("Bedrock + S3 backups + budget"). The proposed details above are not accepted yet.

## Reopened on 2026-12-18

The owner asked that every technology be chosen on its merit for Kronos. The
off-site backup (OD-012) and the Telegram assistant (FR-056) remain needs;
which cloud, model provider, and infrastructure tool serve them is decided
again when their step starts. Nothing in this record was implemented.

## Implementation and evidence

None.
