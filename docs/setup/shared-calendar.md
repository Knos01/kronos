# Shared phone calendar

Kronos can write the tasks in a shared Google calendar (FR-065,
[AD-020](../arc42/decisions/AD-020-shared-phone-calendar.md)). The phones that
have it remind at the right time and can show a widget. Without the setting
below, nothing is sent to Google.

Kronos gets an account of its own, a service account, which sees only the
calendar you share with it. Its key is a file: never put it in a repository, a
pull request or a chat. It takes about 15 minutes, on a computer. Google
changes its pages often, so names can differ a little.

1. **Create a project.** Open <https://console.cloud.google.com> with your
   Google account, accept the terms, and create a project named `kronos`. Do not
   add a billing account: this use needs none.
2. **Turn on the calendar service.** With the project selected, search for
   "Google Calendar API" at the top, open it, and press Enable.
3. **Create the service account.** Open IAM & Admin > Service Accounts > Create
   service account, name it `kronos`, and finish without giving it any role.
   Copy its e-mail address, which ends in `.iam.gserviceaccount.com`.
4. **Get the key.** Open the service account > Keys > Add key > Create new key >
   JSON. The browser downloads a file. Move it to your private configuration
   folder, the one of `KRONOS_CONFIG_DIR`, and rename it to
   `google-calendar.key`. In File Explorer, turn on View > Show > File name
   extensions first, so it does not become `google-calendar.key.json`. If that
   folder is under Git, first make sure that its `.gitignore` has a line
   `*.key`, then check that `git status` does not list the file.
5. **Share the calendar.** Open <https://calendar.google.com>. Next to the
   calendar, choose the three dots > Settings and sharing > Shared with > Add
   people, paste the address of step 3, and choose the permission to make
   changes to events, not to manage sharing. If somebody else owns the calendar,
   they do this step.
6. **Copy the calendar's ID.** On the same page, under Integrate calendar, copy
   the Calendar ID. It often ends in `@group.calendar.google.com`.
7. **Setting.** In PowerShell, from the `infra` folder, open `notepad .env`, add
   this line, save and close:

   ```text
   KRONOS_GOOGLE_CALENDAR_ID=the ID of step 6
   ```

8. **Start with the new setting:**

   ```powershell
   docker compose --profile backend up -d
   docker compose logs --tail 30 backend
   ```

   Expect `shared_calendar_updated` with the number of events added.
9. **Alerts.** Everybody chooses their own, once: in the Google Calendar app,
   Menu > Settings > the calendar > Add a notification > At time of event. It
   also holds for the other events of that calendar. Whoever already gets the
   Telegram messages can leave it out.
10. **Widget.** On an iPhone, touch and hold an empty area of the Home Screen >
    Edit > Add Widget > Google Calendar.

## What appears

- **Collections:** the next 14 days, at the due time on the evening before.
- **Interval tasks:** one event, when the task is due; between 22:00 and 08:00
  it moves to 08:00. While the task is not done, it moves to 19:00 of each day.
- A task marked done disappears or moves within a minute, while the backend
  runs. A deleted event does not mark the task done, and can come back: when
  the task gets a new date, when the backend starts, or after an error.
- **Do not turn an event of Kronos into an appointment** by changing its title
  or time: Kronos deletes it when the task is done. Make a new event instead.

## Problems

`shared_calendar_failed` in the log says why. Kronos tries again by itself, at
most an hour later; `docker compose restart backend` tries at once.

- **`notFound`:** the calendar is not shared with the service account, or the ID
  is wrong: steps 5 and 6.
- **`forbidden`** or **`requiredAccessLevel`:** the permission is only to see
  the events: step 5.
- **`accessNotConfigured`:** step 2 is missing; it can take a few minutes.
- **`Google login: ... invalid_grant`:** the key was deleted at Google, or the
  computer's clock is wrong.
- **The backend does not start** and names `KRONOS_GOOGLE_KEY_FILE`: the file of
  step 4 is not in the folder or has another name.

To stop, delete the line of step 7 and repeat step 8. Then remove the service
account from the calendar and delete its project. The events already written
stay: delete them by hand.
