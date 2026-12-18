# Increment 1.2: local services verification

- Record type: dated evidence record. Add new runs at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.2 (walking skeleton), PR A
- Change verified: `infra/` from the local-services change (PR #6 in the earlier private repository),
  merged into `main` as `1fe8bfe`
- Decisions: [AD-013](../../../arc42/decisions/AD-013-repository-layout-and-toolchain.md), AD-011

## 2026-11-20: Windows PC (owner's machine)

**Environment:** Windows 11, Windows PowerShell 5.1.26100, Docker 29.9.3
(Docker Desktop, WSL2), images `eclipse-mosquitto:2.0.22` and `postgres:17.12`.
Source: the PR #6 branch shortly before commit `3874beb`.

**Who ran what:** the owner ran [Windows setup](../../../setup/windows.md)
steps 1–4.4. At the owner's request, the agent generated new development
passwords on the machine and wrote them only to the untracked `infra/.env`,
never displaying them. It then rebuilt the broker password file, changed the
database user's password, and ran the checks below.

| Check | Result |
| --- | --- |
| Broker log | `mosquitto version 2.0.22 running` |
| Panel `done` reaches a subscriber logged in as `backend` | passed: `home/task/fountain/done (null)` |
| Anonymous client | refused: `Connection Refused: not authorised.` |
| Panel publishing `state` (forbidden by the ACL) | dropped: the panel's own subscriber timed out with no message |
| Database login with the password from `infra/.env` | passed: `PostgreSQL 17.12` |

**Problems found and fixed in PR #6:**

- CPU virtualization (SVM Mode) was off in the BIOS, so WSL2 and Docker could
  not start. The fix is now in the Windows guide.
- Windows PowerShell 5.1 breaks a program argument that contains a double
  quote, or a space together with a trailing backslash (reproduced). Broker
  passwords are now read into variables, and the guides recommend letters,
  digits, and `-_.`.
- `mosquitto_passwd` leaves `passwd.backup.*` files holding password hashes;
  they are now git-ignored.

**Known limitations** (harmless on the pinned 2.0.22; must be handled before
any Mosquitto upgrade):

- "File /mosquitto/config/passwd owner is not root … Future versions will
  refuse to load this file." The image's entrypoint makes everything under
  `/mosquitto` owned by the `mosquitto` user.
- "File /mosquitto/config/acl has world readable permissions. Future versions
  will refuse to load this file."

**Not verified:** the Mac; Windows setup steps 5–7 (Java 21, PlatformIO,
Terraform and AWS CLI).
