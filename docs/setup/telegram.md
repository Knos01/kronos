# Telegram bot setup

Owner steps to let Kronos write to the household's Telegram group (FR-011,
OD-008). Agents never create the bot or handle its token.

**Status:** run once by the owner on 2026-12-22, on Windows; step 8 ran with
throwaway services and a test task. The press of step 9 worked in the log on
2026-12-26 with the [local stack](../operations/local-stack.md); what the phone
showed was not recorded. If a step shows something else, note the
command and what you saw, without the token.

You need Telegram on a phone or computer, and PowerShell on Windows. The bot token works
like a password: whoever has it can write as the bot. It goes only into
environment variables or `infra\.env`, which Git ignores, never into another
file in the repository, a pull request or a chat.

1. **Create the bot.** In Telegram, open the chat with `@BotFather` (the one
   with the blue check mark), send `/newbot`, and choose a name and a username
   ending in `bot`. BotFather answers with a token such as `123456:ABC...`.
2. **Create the group.** Make a Telegram group with the household members
   who want the messages, and add the bot by its username.
3. **Send a first message.** In the group, write `/start@` followed by the
   bot's username. Bots do not see ordinary group messages, but they see
   commands, and step 5 needs one. The bot does not answer: Kronos reacts only to
   the buttons under its messages, and to its commands (step 10).
4. **Load the token without showing it.** In PowerShell, run this, then paste
   the token (right-click if Ctrl+V does nothing) and press Enter. You see
   only asterisks:

   ```powershell
   $env:KRONOS_TELEGRAM_TOKEN = [Net.NetworkCredential]::new('', (Read-Host 'Token' -AsSecureString)).Password
   $env:KRONOS_TELEGRAM_TOKEN.Length
   ```

   The second line prints the number of characters, the same as in the token
   from BotFather (usually about 46). If it prints 0 or 1, the paste did not
   work: run both lines again.

5. **Find the group's ID.** Stop the backend first if it runs with this bot:
   only one program at a time can ask Telegram for events.

   ```powershell
   $r = @()
   $r = (Invoke-RestMethod "https://api.telegram.org/bot$env:KRONOS_TELEGRAM_TOKEN/getUpdates?allowed_updates=[]").result
   "Events: $(@($r).Count)"
   @($r.message.chat) + @($r.my_chat_member.chat) | Where-Object { $_ } | Select-Object id, title, type -Unique
   ```

   Expect your group's title with a negative number. If there are two rows
   with that title, use the one of type `supergroup`. If the group later
   becomes a supergroup, its ID changes, and this step must be repeated.

   An error `401` or `404` means a wrong token: repeat step 4. If the group is
   missing, check that this prints the username of the bot in the group:

   ```powershell
   (Invoke-RestMethod "https://api.telegram.org/bot$env:KRONOS_TELEGRAM_TOKEN/getMe").result.username
   ```

   If it prints another username, the token belongs to another bot: repeat
   step 4 with the right token. If it is the same, remove the bot from the
   group, add it again, repeat step 3, and run the first commands of this step
   again. Telegram keeps these events for
   at most 24 hours.
6. **Set the ID** in the same window, with your number:

   ```powershell
   $env:KRONOS_TELEGRAM_CHAT_ID = '-1000000000001'
   ```

7. **Send a test message:**

   ```powershell
   Invoke-RestMethod "https://api.telegram.org/bot$env:KRONOS_TELEGRAM_TOKEN/sendMessage" -Method Post -Body @{ chat_id = $env:KRONOS_TELEGRAM_CHAT_ID; text = 'Kronos test' }
   ```

   Expect `ok : True`, and the message in the group. This one has no buttons.
8. **Run the backend** in a container ([runbook](../operations/local-stack.md)), or from the same window with its other settings
   ([backend commands](../development.md#backend-commands)). The log must not
   show `notifications_disabled`. When a task is red it shows
   `notification_sent`, or `notification_send_failed` with Telegram's reason.
9. **Press a button.** Under the message, press "Fatto" for a task you really
   did. Expect "Segnato come fatto" on the phone and `done_button_applied` in
   the log. Telegram shows that answer only for a moment; a second press says
   "Già segnato come fatto" with the day and time. `telegram_poll_failed` with
   status 409 means that another program listens for the same bot.
10. **Ask for the state.** In the group, write `/stato`. Expect every task with
    its due time and latest completion, the "Fatto" buttons, and
    `telegram_command_answered` in the log. If nothing comes, write `/stato@`
    followed by the bot's username. `/raccolta` lists what
    to bring out on the next 7 evenings: compare it with the municipal
    calendar. Type `/` to see the list of the commands, or write `/aiuto`. If
    the list does not appear, look for `telegram_menu_failed` in the log, and
    close and open the chat again. Run with the real
    bot on 2026-12-27.

The variables of this window last until it is closed. Keep the token in a password
manager. If it leaks, send `/revoke` to BotFather and use the new one.
