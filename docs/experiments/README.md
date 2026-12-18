# Experiments and evaluation gates

No project experiment has run. Model behavior enters with the Bedrock
assistant (EXP-003, FR-056); its evaluation gates are defined there (C-011).

| ID / record | Question | Step / decision gate | Required evidence | Outcome |
| --- | --- | --- | --- | --- |
| [EXP-001](EXP-001-esp32-mqtt-ws2812.md) | Does the ESP32 panel drive WS2812B and talk MQTT (retained, QoS 1, TLS) reliably? | Step 1, increments 1.2 (part A) and 1.7 (part B); AD-006, AD-011 | 10 repetitions of each check on real hardware and a real broker | not run |
| [EXP-003](EXP-003-bedrock-agent-prototype.md) | Can a Bedrock agent answer chore questions and request the right action through the backend? | Alongside Step 1; informs the FR-056 step and AD-015 | 10/10 answers, 5/5 correct action requests, 5/5 guardrail blocks, under €1 | not run |
| [EXP-002](EXP-002-oracle-free-tier-hosting.md) | Can Oracle Always Free host the stack at €0? | Step 1, increment 1.7; AD-010 | Provisioned VM, 72 hours uptime, €0 billing | not run |

Copy [the experiment template](experiment-template.md) to `EXP-NNN-topic.md`
and index it here. Probe code belongs under `experiments/EXP-NNN/`, not in
application modules; see [the probe-code convention](../../experiments/README.md).

Before execution, define the hypothesis, reproducible inputs, configuration
identity, pass/fail criteria, environment, cleanup, and applicable account/
credential/cost authorization. Use isolated fixtures and publish sanitized
results only.

Retain failures and inconclusive results. A correction creates a new run record,
not a rewritten historical success. Passing an experiment supplies evidence;
owner acceptance and ADR promotion remain separate decisions.

When repeated runs make a record unwieldy, keep its question, gate and outcome
summary in the indexed experiment and link separate identified run records from
it. Preserve every run's source/configuration identity, failures and limitations,
following [current state and history](../guides/current-state-and-history.md).
