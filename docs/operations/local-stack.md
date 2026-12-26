# Run Kronos on the owner's computer

The broker, the database and the backend in Docker Compose on one always-on
computer, so the household gets the Telegram messages before the panel and the
home server exist (owner direction, 2026-12-25). This is not the production
deploy of increment 1.7: there is no backup (OD-012), and messages wait while
the computer is off or asleep.

**Status:** verified by the agent on 2026-12-25 on Windows, in a throwaway
project with made-up passwords and tasks and a made-up Telegram token
([record](../roadmap/records/step-1/increment-1.5-notifications.md)). Not yet
run with the real settings.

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
2. **Settings.** Open the file with `notepad .env` and set these three values,
   adding the lines if they are missing:

   | Line | Value |
   | --- | --- |
   | `KRONOS_CONFIG_DIR=` | the private folder, with `/` instead of `\`, for example `C:/kronos-private/config` |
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
   while the computer is plugged in.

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

## When something fails

- **`backend_failed` in the log:** the line says why. The backend starts again
  by itself; a few such lines right after the computer restarts are normal,
  while the database is still starting.
- **`unhealthy` in the list of containers:** run
  `docker compose exec backend /kronos healthcheck`; it names what does not
  answer, `database` or `broker`. Start it with
  `docker compose --profile backend up -d`; the backend reconnects by itself.
  Docker only shows this state, a minute or two after the fault, and restarts nothing. It says nothing about
  Telegram: look for `notification_send_failed` in the log.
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
