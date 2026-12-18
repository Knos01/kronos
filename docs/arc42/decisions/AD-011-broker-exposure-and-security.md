# AD-011: Broker exposure and security in production

- Decision status: proposed
- Implementation status: planned (experiment-gated by EXP-001)
- Date: unset
- Owner / decision authority: project owner
- Decide by: Step 1 increment 1.7 start (before anything is exposed to the internet)
- Related requirements / quality scenarios: QA-009; FR-015
- Related ODs / experiments / step: AD-006, AD-010; EXP-001; Step 1
- Supersedes / superseded by: none

## Context and forces

Since 2026-11-14 ([AD-012](AD-012-home-server-production.md)) the public broker
exists only in the Oracle stopgap stage. On the home server the broker stays on
the LAN; per-client authentication and ACLs still apply there (QA-009), but
TLS to the internet does not.

In production the panel at home connects to a broker on a public cloud VM. An
open broker would let anyone complete tasks or spoof states. ESP32 TLS is
feasible but uses memory and needs correct time and certificates.

## Options

1. **MQTT over TLS (8883) on the VM, with per-client username and password and
   Mosquitto ACLs.** Devices may publish `home/task/+/done` and subscribe to
   `home/task/+/state`. Only the backend may publish `state`. Plain 1883 is not
   exposed. PostgreSQL is not exposed.
2. **A VPN or overlay network** (WireGuard or similar) between home and the VM.
   The broker stays private, but there is more setup and a dependency on a
   home router or device.
3. Plain MQTT with a password and no TLS. Credentials travel in clear text.
   Not recommended.

## Proposed decision and rationale

Option 1. It needs no extra home infrastructure, and Mosquitto supports it
natively. The certificate approach (for example Let's Encrypt for a hostname,
or a self-signed CA pinned in firmware) is decided after EXP-001 shows what the
chosen firmware toolkit supports.

## Consequences

- Credentials and CA material are secrets kept outside Git.
- If TLS on the ESP32 panel fails in EXP-001, option 2 becomes the fallback.

## Acceptance or resolution

Pending owner decision.

## Implementation and evidence

None.
