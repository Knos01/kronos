## Outcome

<!-- What problem does this solve and what will be different after the change? -->

## Scope and roadmap

<!-- Link the active step and requirement/decision IDs, or explain maintenance scope. -->

## Flow

<!-- Required in every Kronos PR (AD-018). A Mermaid diagram of only the part
     this PR adds or touches, drawn with the `mermaid` skill
     (.claude/skills/mermaid/): flowchart, sequence, state, ER or package graph.
     Mark added, changed and removed nodes, add the legend, and say in one
     sentence what to look at. -->

```mermaid
flowchart LR
    a[Component] --> b[Component]

    classDef added fill:#d4f8d4,stroke:#2e7d32,color:#000
    classDef changed fill:#fff3c4,stroke:#b8860b,color:#000
    classDef removed fill:#f8d4d4,stroke:#c62828,color:#000,stroke-dasharray:4 3
    class b added
```

Green: added · Yellow: changed · Red dashed: removed

## Changes and reasoning

<!-- One line per component: what changed and why. Link ADRs where appropriate. -->

## Decisions in this PR

<!-- Every choice made (library, version, structure, naming, pattern), why, and
     what was rejected. Small ones too. Owner-decided items: cite where.
     Mark the ones the agents decided alone. -->

## Validation

<!-- Before: the failing test or command output (RED). After: the passing output
     (GREEN). Exact commands, revision, counts, real vs fake boundaries,
     skipped/not-run gates with reasons. -->

## Door and risk

<!-- Door (AD-018). Two-way: reversible and inside the recorded decisions; the
     author agent merges after the reviewer's "Verdict: APPROVE" and green CI.
     One-way: schema, MQTT contract, new external dependency or service,
     security, cloud, purchases, owner actions, CI workflows, deleting or
     weakening tests, or guideline files; the owner merges. When unsure,
     one-way. Blast radius in one word; what could break and how to roll back. -->

Door: <one-way | two-way> · Blast radius: <one word>

## Documentation and operations

<!-- Product, architecture, ADR, glossary, workflow, roadmap, runbook changes;
     migrations, restart/rollback requirements. Use "not applicable" with a reason. -->

## Open decisions and follow-ups

<!-- Questions for the owner, residual limitations, deferred work. -->

## Checklist

- [ ] Format, vet and tests pass in CI; evaluation gates show no regression when relevant.
- [ ] Tests were written first for new behavior, and the RED output is above.
- [ ] Exported Go identifiers have doc comments.
- [ ] The Flow diagram renders and matches the diff.
- [ ] Glossary, ADRs, arc42 and roadmap are updated where affected, and indexes agree.
- [ ] The diff, commit messages, this description and the diagram contain no secrets or personal data, and commits use the noreply e-mail (public repository).
- [ ] Commits use one author and contain no co-author attribution.
- [ ] Labels follow the label standard (CONTRIBUTING.md, "Pull request labels").
- [ ] Agent review done: findings fixed or answered (AD-018).
