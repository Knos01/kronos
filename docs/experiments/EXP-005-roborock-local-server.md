# EXP-005: Roborock local server for the owner's vacuum

- Outcome: not run
- Date / run ID: unset
- Owner: project owner
- Related requirement / OD / ADR / step: FR-058, FR-019; OD-027, OD-022; AD-012; Step 14
- Hypothesis and pass/fail criterion: see below. The criteria are proposals until the owner approves them.
- Source revision / configuration / fixture identity: unset. Upstream project version read: v1.2.1 (October 2026).
- Environment / versions / actual dependencies: unset. Planned: the home server (AD-012) and the owner's vacuum.
- Account, cost, permission, and fixture authorization: none granted. A domain, DNS records, a Cloudflare account, certificates and the vacuum's onboarding are owner actions and costs. The agent never handles tokens or logins.

## Why this experiment

The vacuum is the last step in the plan (Step 14), so nothing here is urgent. The
analysis below was done on 2026-11-25 from the upstream project's published
documents, so the choice can be made later without redoing the research.

## What the upstream project is (from its documents, 2026-11-25)

`Python-roborock/local_roborock_server` (MIT licence; created in March 2026 and
actively maintained when read) runs a local HTTPS and MQTT stack that stands in
for the vendor cloud. The vacuum connects to it instead of the cloud. The
upstream documents say no hardware change or firmware rooting is needed and
that resetting the vacuum's Wi-Fi undoes it; pass criterion 4 below still has
to show that here.

## Findings (from the upstream documents, not from running it)

- **The owner's model is on the tested list:** Roborock QV 35A (a168), firmware
  02.49.24. One report (issue 119, server v1.2.0, Home Assistant add-on) says
  onboarding worked after three runs, and the Home Assistant integration and the
  LocalRock app worked. The certificate table marks ZeroSSL as working; Actalis,
  Let's Encrypt and SSL.com are not reported for this model.
- **Requirements:**
  - a domain the owner controls, with a hostname starting `api-` and local DNS
    rewriting on the home network;
  - a certificate, by default ZeroSSL renewed through Cloudflare DNS validation;
  - an always-on host with Docker, at least 1 CPU core and 1 GB of RAM during onboarding;
  - a second computer with Wi-Fi and Python for the onboarding.
- **Known limits:** firmware updates do not work through it, schedules are
  experimental, and several China-market models fail. The upstream README
  marks the entry-level Q series (such as the Q7, which uses a different
  protocol) as unsupported; the QV 35A (a168) is not part of that group and is
  on the tested list (rechecked in the upstream documents on 2026-12-19).
  Controlling the official app needs a patched app or a network interception profile;
  Home Assistant or the LocalRock app are simpler.
- **Cost:** a domain is about €10 a year. This needs a C-001 and C-005 decision (OD-027).
- **Sharing a broker:** the server can use an external MQTT broker, but a separate one
  is safer than sharing Kronos's broker, which has its own users and ACLs.

## Alternatives (not evaluated)

1. Home Assistant's official Roborock integration through the vendor cloud: no domain,
   no certificates, but it depends on the vendor.
2. Firmware-level replacement (Valetudo): needs modifying the vacuum, and support for this
   model was not checked.
3. No integration.

## Hypothesis

The owner's vacuum can be onboarded to the local server, and a finished cleaning run
can become a `done` event on a Kronos task, with consumables as interval tasks (FR-058).

## Pass / fail criteria (proposed)

1. Onboarding completes, and the vacuum is controllable with the home internet
   connection blocked for 24 hours.
2. After a reboot of the home server, the vacuum reconnects without manual steps.
3. A real cleaning run produces exactly one `done` event, through the platform chosen in
   OD-022 (Home Assistant or the backend).
4. The owner can undo the setup: a factory Wi-Fi reset returns the vacuum to the
   vendor cloud and the app.

## Procedure

Planned, not run, and not before Step 13 is accepted. The first action is an owner
decision (OD-027): path, domain and certificate. Then the upstream installation and
onboarding guides are followed step by step, with each step explained to the owner.

## Results

None. The experiment has not run.

## Interpretation and limits

The research is one reading of the upstream documents on 2026-11-25. One report for
this model is encouraging but not proof, and a vendor firmware update could change
the behaviour. Nothing was run or tested on the owner's vacuum.

## Decision and follow-up

After a run the owner decides OD-027 and whether FR-058's commands (starting a
cleaning) are built. The result is recorded in this file and summarised in the
Step 14 document.
