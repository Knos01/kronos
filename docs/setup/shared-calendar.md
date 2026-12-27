# Shared phone calendar

Kronos can write the tasks in an iCloud calendar (FR-065,
[AD-020](../arc42/decisions/AD-020-shared-phone-calendar.md)). The phones that
share it remind at the right time and can show a widget, without another app.
Without the settings below, nothing is sent to Apple.

The password of step 2 opens the mail, contacts and calendars of the account.
Never put it in a file of the repository, a pull request or a chat.

1. **Create the calendar.** On the iPhone, open Calendar > Calendars > Add
   Calendar, choose the iCloud account and a name no other calendar has. Use it
   only for Kronos. With the "i" next to it, share it with the household; they
   accept the invitation. View only is enough for them.
2. **Create the password.** Sign in at <https://account.apple.com>, open
   Sign-In and Security > App-Specific Passwords, and create one named
   `Kronos`. The account needs two-factor authentication. Copy the password: it
   is shown only once.
3. **Settings.** In PowerShell, from the `infra` folder, open `notepad .env`,
   add these lines, save and close:

   | Line | Value |
   | --- | --- |
   | `KRONOS_ICLOUD_USERNAME=` | the e-mail address of the Apple Account |
   | `KRONOS_ICLOUD_PASSWORD=` | the password of step 2, with its hyphens |
   | `KRONOS_ICLOUD_CALENDAR=` | the name of the calendar, written exactly the same |

4. **Start with the new settings:**

   ```powershell
   docker compose --profile backend up -d
   docker compose logs --tail 30 backend
   ```

   Expect `shared_calendar_updated` with the number of events added.
5. **Look at the phones.** The events are there within a few minutes. Add the
   Calendar widget to the Home Screen: touch and hold an empty area > Edit >
   Add Widget > Calendar.

If a phone also announces every changed event, turn off "Shared Calendar
Changes" in Settings > Apps > Calendar > Notifications > Customize
Notifications. Whoever already gets the Telegram messages can turn off "Event
Alerts" with the "i" next to the calendar. Names of menus differ a little
between versions of iOS.

## What appears

- **Collections:** the next 14 days, at the due time on the evening before.
- **Interval tasks:** one event, when the task is due; between 22:00 and 08:00
  it moves to 08:00. While the task is not done, it moves to 19:00 of each day.
- A task marked done disappears or moves within a minute, while the backend
  runs. A deleted event does not mark the task done.

## Problems

- **`shared_calendar_stopped`:** Apple refused the address or the password.
  Correct them and repeat step 4. Kronos does not try again by itself.
- **`shared_calendar_failed`** with "0 calendars with the name": the name in
  `.env` is not the calendar's. With 2, two calendars have it: rename one.
- **Other `shared_calendar_failed`:** iCloud or the internet does not answer. It
  tries again by itself, at most an hour later.

To stop, empty the three lines and repeat step 4. Then delete the calendar on
the phone and revoke the password at the address of step 2.
