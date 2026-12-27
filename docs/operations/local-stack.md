# Run Kronos on the owner's computer

The broker, the database and the backend in Docker Compose on one always-on
computer, so the household gets the Telegram messages before the panel and the
home server exist (owner direction, 2026-12-25). This is not the production
deploy of increment 1.7: messages wait while the computer is off or asleep, and
the [backups](#backups) are as safe as the folder that holds them.

**Status:** verified by the agent on 2026-12-25 on Windows, in a throwaway
project with made-up passwords and tasks and a made-up Telegram token
([record](../roadmap/records/step-1/increment-1.5-notifications.md)). First start
with the real settings on 2026-12-26, on the owner's Windows PC
([record](../roadmap/records/step-1/increment-1.5-done-buttons.md)). After the
computer was switched off and on again, the stack started by itself as soon as
Docker Desktop was opened (2026-12-27, same record).

You need Docker Desktop, the Telegram bot and group ([Telegram setup](../setup/telegram.md)),
and a private folder outside this repository with `tasks.yaml` and
`calendar.yaml`. Their formats are explained in
[`tasks.example.yaml`](../../backend/config/tasks.example.yaml) and
[`calendar.example.yaml`](../../backend/config/calendar.example.yaml).

## First start

Run everything in PowerShell, from the `infra` folder of the repository.

1. **Passwords.** Do steps 1 and 2 of the
   [local services setup](../setup/windows.md#4-local-services-broker-and-database):
   they create `infra\.env` and `infra\mosquitto\config\passwd`. Git ignores both.
2. **Settings.** Open the file with `notepad .env` and set these four values,
   adding the lines if they are missing:

   | Line | Value |
   | --- | --- |
   | `KRONOS_CONFIG_DIR=` | the private folder, with `/` instead of `\`, for example `C:/kronos-private/config` |
   | `KRONOS_BACKUP_DIR=` | the folder for the [backups](#backups), also with `/`; without this line, `infra/backups` |
   | `KRONOS_TELEGRAM_TOKEN=` | the token from BotFather |
   | `KRONOS_TELEGRAM_CHAT_ID=` | the group's ID, a negative number |

3. **Check the tasks and the calendar.** The first run also builds the image,
   which takes a few minutes:

   ```powershell
   docker compose --profile backend run --rm --build --no-deps backend check
   ```

   Compare the printed days with the municipal calendar. The last line must be
   `OK: N tasks`.
4. **Start:**

   ```powershell
   docker compose --profile backend up -d --build
   docker compose logs backend
   ```

   Expect `backend_ready` with the number of tasks and one `state_published`
   per task. `notifications_disabled` means that the two Telegram lines are
   empty.
5. **Start with the computer.** In Docker Desktop, open Settings > General and
   turn on "Start Docker Desktop when you sign in to your computer". Kronos
   then starts with it. In the Windows power settings, sleep must be "Never"
   while the computer is plugged in. Without the Docker setting, Kronos stays
   off after every restart until someone opens Docker Desktop, and no message
   says so.

6. **First real backup.** The one made at the very first start can be empty,
   because the tables may not exist yet. Make another:

   ```powershell
   docker compose exec backup bash /backup.sh now
   ```

   Expect `backup_done` with a file name, and that file in the backup folder.

An interval task that was never done counts from the first start, so its first
message comes one interval later. A collection already due is announced at once,
outside the quiet hours.

## Everyday commands

| Purpose | Command, from `infra` |
| --- | --- |
| See whether it works | `docker compose --profile backend ps`: the backend must be `healthy` |
| See what happened | `docker compose logs --tail 50 backend` |
| Apply a changed task file or calendar | the check of step 3, then `docker compose restart backend` |
| Apply a changed `.env` | `docker compose --profile backend up -d` |
| Update Kronos | `git pull`, then `docker compose --profile backend up -d --build` |
| Stop everything; the data stays | `docker compose --profile backend down` |

Never add `-v` to `down`: it deletes the history of completions. Do not run the
backend from the source code against this broker at the same time: both would
send every message.

## Backups

The `backup` service copies the whole database into `KRONOS_BACKUP_DIR` once a
day and keeps the last 14 copies (OD-012). It catches up after the computer was
off. A folder on the same disk protects from a mistake, not from a broken disk:
choose another disk, or a folder that is copied elsewhere. A drive that is
missing at the start stops the whole start, messages included, so do not use
one that is often unplugged. The files are **not
encrypted** and hold the household's history, so keep the folder private.

| Purpose | Command, from `infra` |
| --- | --- |
| See whether backups work | `docker compose --profile backend ps`: `backup` must be `healthy`, which means a copy of the last two days |
| Make one now | `docker compose exec backup bash /backup.sh now` |
| List them with their size, oldest first; a copy of an empty database is under 2 kB | `docker compose exec backup bash /backup.sh list` |

**Restore.** This replaces everything in the database: what was done after that
backup is lost.

1. Stop the backend, the only one that writes: `docker compose stop backend`.
2. Make a backup of the present state, in case you choose the wrong file. It
   can delete the oldest copy: to restore that one, first copy it in the folder
   under a name such as `kronos-keep.dump`, which is never deleted.
3. Choose a file from the list, and restore it:

   ```powershell
   docker compose exec backup bash /backup.sh restore FILE
   ```

   Expect `restore_done`. After `restore_failed` the database is as it was; the
   lines above it say why.
4. Start the backend: `docker compose --profile backend up -d`. Expect
   `backend_ready` in its log.

On a new computer, do the [first start](#first-start) with the old folder as
`KRONOS_BACKUP_DIR`, then restore the newest file from before that start.

## When something fails

- **No messages after the computer restarted:** open Docker Desktop; the
  containers start by themselves. Then turn on the setting of step 5 of the
  [first start](#first-start).
- **`backend_failed` in the log:** the line says why. The backend starts again
  by itself; a few such lines right after the computer restarts are normal,
  while the database is still starting.
- **`unhealthy` in the list of containers:** run
  `docker compose exec backend /kronos healthcheck`; it names what does not
  answer, `database` or `broker`. Start it with
  `docker compose --profile backend up -d`; the backend reconnects by itself.
  Docker only shows this state, a minute or two after the fault, and restarts nothing. It says nothing about
  Telegram: look for `notification_send_failed` in the log.
- **`backup_failed` in `docker compose logs backup`:** the lines above it say
  why, for example a full disk. It is tried again every 10 minutes.
- **`password authentication failed`:** the database keeps the password of its
  first start. Put that password back in `.env`.
- **`not Authorized` from the broker:** `MQTT_BACKEND_PASSWORD` in `.env` is not
  the one in `passwd`. Repeat step 2 of the local services setup, then
  `docker compose restart mosquitto`.
- **`notification_send_failed`:** Telegram's reason is in the line; see the
  [Telegram setup](../setup/telegram.md).
- **Going back to an older version:** check it out and run the update command
  without `git pull`. A version older than a database migration needs that
  migration's down step first.
