# Increment 1.7: backup and restore

- Scope: [Step 1](../../step-1-mvp-trash-and-fountain.md), increment 1.7, brought forward for the [local stack](../../../operations/local-stack.md#backups)
- Decision: OD-012 in the [OD register](../../../open-decisions.md)

## 2026-12-26: Windows PC (owner's machine), run by the agent

**Change verified:** `infra/backup/backup.sh` and the `backup` service, on
branch `feat/step-1-backup`.

**Environment:** Windows 11, Docker Desktop, `postgres:17.12`. **Boundary:** a
real database with made-up data; no real settings.

| Phase | Command | Result |
| --- | --- | --- |
| RED | `bash infra/backup/test.sh` with a stub (commit "test: expect a daily database backup that can be restored") | 11 of 21 checks fail; the others expect a refusal or nothing |
| GREEN | the same command | 23 of 23 pass |

The first GREEN run failed one check because of a mistake in the test itself:
it took a foreign file for the newest backup. Four mutants: a restore without a
transaction survived at first, so a restore that stops halfway was added (the
two extra checks); now each one fails.

**Whole stack**, in a throwaway Compose project with made-up passwords, the
real backend and a Windows folder for the copies: the first start made a
backup; after a completion, another one was made and the completion deleted; the
restore was refused while the backend ran, and brought the completion back once
it was stopped; the backend then started and was healthy.

The backup of the very first start was empty, because the backend had not
created the tables yet. The runbook has a step for it.

After the agent review (approved, no blocking finding): only names given by the
script count and are deleted, `list` shows sizes, a restore that cannot connect
says so, and the tests leave no volumes. Three checks changed or were added:
24 of 24 pass. Reading each copy back is still not covered by a test: it would
need a disk that damages the file.

**Not verified:** a backup of real data; a full disk; another computer; any
off-site copy.

## 2026-12-26: the tests in CI, run by the agent

**Change verified:** `.github/workflows/backup.yml` and one more check in
`infra/backup/test.sh`, on branch `feat/step-1-backup-ci`: the database and the
backup service in `infra/compose.yaml` must use the PostgreSQL version that the
tests use. Same environment and boundary as above.

| Phase | `bash infra/backup/test.sh` with | Result |
| --- | --- | --- |
| RED | another PostgreSQL version in `compose.yaml` | exit code 1, only the new check fails |
| RED | a restore without a transaction | exit code 1, one check fails |
| GREEN | the real files | exit code 0, 25 of 25 pass |

The runs in CI are on the pull request.
