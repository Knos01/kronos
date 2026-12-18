# EXP-003: A Bedrock agent can answer chore questions and request actions through the backend

- Outcome: not run
- Date / run ID: unset
- Owner: project owner (AWS account, model access, and credentials are the
  owner's). Probe code is agent-written and owner-reviewed (C-003).
- Related requirement / OD / ADR / step: FR-056, FR-043, FR-054; C-011, C-012;
  AD-015; OD-024. Runs alongside Step 1; it is a throwaway prototype, not Step 1 scope.
- Hypothesis and pass/fail criterion: a Bedrock agent with one action group in
  **return-of-control** mode (the agent asks the caller to run a function, so no
  AWS Lambda is needed), called from a small Kotlin program, answers chore
  questions from a fixed, fake task list and requests the right action.
  **Pass:**
  - 10 of 10 scripted questions ("what's due today?", "is the plastica going
    out tomorrow?", …) get correct answers based only on the fake task list;
  - 5 of 5 action requests ("I refilled the fountain") produce a
    `markDone(taskId)` call with the correct task ID, after asking the user to
    confirm;
  - the guardrail blocks 5 of 5 off-topic or unsafe prompts;
  - total AWS cost of the run is under €1.

  **Fail:** a wrong task ID in any action request, an answer that invents a
  task, or a cost above €1. Inconclusive results are kept, not rewritten.
- Source revision / configuration / fixture identity: unset
- Environment / versions / actual dependencies: unset (AWS SDK for Kotlin,
  Terraform, model chosen at run time from those available in the region)
- Account, cost, permission, and fixture authorization: the owner creates the
  AWS account and enables model access. The budget alarm (AD-015) exists before
  the first run. Not authorized to run yet.

## Procedure

Planned. Terraform under `experiments/EXP-003/` creates the budget, the agent,
its action group, and its guardrail. A Kotlin probe sends the scripted prompts,
answers return-of-control requests from the fake task list, and records each
response. The knowledge-base part (household notes and collection rules) is
optional and runs only if a low-cost vector store is available (AD-015).
`terraform destroy` after the run.

## Results

None.

## Interpretation and limits

Not applicable until run. Scripted prompts are a small sample; passing them
does not establish quality for real use. FR-056 needs its own evaluation set
(C-011) when it becomes a step.

## Decision and follow-up

Informs the FR-056 step (placement under OD-024) and the AD-015 proposed details.
