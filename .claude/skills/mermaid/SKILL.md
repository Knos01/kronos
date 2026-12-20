---
name: mermaid
description: Draw Mermaid diagrams that render correctly on GitHub, for pull request descriptions, ADRs and Markdown docs. Use whenever a PR, ADR or doc needs a diagram of a flow, an interaction between components, a data model, a state machine or a package structure, and whenever a PR template asks for a "Flow" section.
---

# Mermaid diagrams for PRs and docs

A diagram exists to make one change easy to understand in a few seconds. Draw
only the part the change adds or touches, and make what changed stand out.

## 1. Pick the diagram type from what the change is about

| The change is about | Diagram | Mermaid keyword |
| --- | --- | --- |
| Steps, decisions, a pipeline, a request path | Flowchart | `flowchart LR` (or `TD` when tall) |
| Two or more components talking over time (broker, DB, HTTP, device) | Sequence | `sequenceDiagram` |
| Lifecycle of one thing (task due/overdue/done) | State machine | `stateDiagram-v2` |
| Tables, columns, relations, a migration | Entity relationship | `erDiagram` |
| Package or module dependencies, new files | Flowchart of packages | `flowchart TD` with subgraphs |
| Types and their methods (rarely needed) | Class | `classDiagram` |
| Ordering over calendar time | Timeline / Gantt | `timeline`, `gantt` |

If no type fits in under about 15 nodes, split it into two diagrams or describe
the change in prose instead. Never draw the whole system in a PR.

## 2. Mark what changed

Use the same three classes everywhere so readers learn them once:

```mermaid
flowchart LR
    broker[(MQTT broker)] --> sub[DoneEventSubscriber]
    sub --> policy[CompletionPolicy]
    policy --> store[(PostgreSQL)]

    classDef added fill:#d4f8d4,stroke:#2e7d32,color:#000
    classDef changed fill:#fff3c4,stroke:#b8860b,color:#000
    classDef removed fill:#f8d4d4,stroke:#c62828,color:#000,stroke-dasharray:4 3
    class policy added
    class sub changed
```

- `added`: new in this change; `changed`: behaviour or interface changed;
  `removed`: deleted (dashed border). Unmarked nodes are unchanged context.
- In a `sequenceDiagram`, classes do not apply: wrap the new messages in
  `rect rgba(46, 160, 67, 0.15)` ... `end` and add a `Note over` saying "new".
  Use this translucent green, never an opaque light colour: a `rect` cannot
  set the text colour, and in GitHub's dark theme the text is light, so it
  disappears on a pale band such as `rgb(212, 248, 212)`.
- Add a one-line legend under the diagram when classes are used:
  `Green: added · Yellow: changed · Red dashed: removed`.

## 3. Rules that keep it rendering on GitHub

- Fence it as ` ```mermaid `. GitHub renders it in PR descriptions, comments,
  issues and `.md` files.
- Node IDs are short and plain (`sub`, `store`), no spaces, dots or dashes.
  Put the readable text in the label: `sub[DoneEventSubscriber]`.
- Quote any label containing `( ) [ ] { } : ; , # / < > "` or a keyword:
  `id["done (60 s window)"]`. Write a quote inside a label as `#quot;`.
- Never use `end` as a bare node ID or label word; write `End` or quote it.
- Line breaks inside a label: `<br/>`. No other HTML, no Markdown links, no
  `click` callbacks (GitHub strips them).
- Shapes: `[box]` component, `[(cylinder)]` database or broker,
  `([stadium])` start/stop, `{diamond}` decision, `[/parallelogram/]` input.
- Edge labels: `a -->|on done| b`. Keep them to a few words.
- Use `flowchart`, not the legacy `graph`, and `stateDiagram-v2`.
- Do not set a theme or `%%{init}%%` block: GitHub picks light or dark, and
  the `classDef` colours above set `color:#000` so text stays readable in both.
- Names in the diagram match the code exactly (type, package, topic, table).

## 4. Public-safe content

Diagrams are published with the PR. Use generic names only: no home address,
town, real names, credentials, hostnames, IPs, chat IDs or topic values that
reveal personal data. Write `kronos/<device>/done`, not a real device name tied
to a place.

## 5. Check before publishing

1. Render it. If `mmdc` is on PATH, run
   `mmdc -i diagram.mmd -o diagram.svg` and confirm exit code 0. Otherwise use
   `npx -y @mermaid-js/mermaid-cli -i diagram.mmd -o diagram.svg` (the first
   run downloads a headless browser), working in the scratchpad directory.
   If neither can run, say so in the PR instead of claiming it renders.
   Then render it to a PNG with `-t dark -b "#0d1117"` and look at it: all
   text must stand out from its background in GitHub's dark theme too.
2. After the PR is opened, the agent cannot look at the page itself: rely on
   the `mmdc` render above, and ask the owner to glance at the PR page only
   if the render could not run. Fix any "Unable to render rich display"
   error reported.
3. Re-read the diagram against the diff: every node and arrow must exist in
   the code as drawn, and every marked change must be in the diff. A reviewer
   checks this too.

## 6. Where it goes

- PR description: under the template's flow section (for example `## Flow`),
  with the legend and one sentence saying what to look at.
- ADR: under "Decision and rationale" or "Consequences".
- Long-lived docs (arc42): only diagrams that describe current behaviour, not
  a single change. Do not mark added/changed there.
