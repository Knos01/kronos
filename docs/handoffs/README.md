# Handoff index

This index supplies navigation; it does not select an application step or
contain session acceptance.

## Current handoffs

| Workstream / branch | Current handoff | Canonical scope / step link |
| --- | --- | --- |
| Backend rebuild in Go / `main`; the next work gets a new branch | [2026-12-30-go-rebuild-25](2026-12-30-go-rebuild-25.md) | [Step 1](../roadmap/step-1-mvp-trash-and-fountain.md) |

Keep one current pointer per authorized workstream. Multiple rows do not
authorize parallel writers or additional active steps. Use the
[handoff template](../templates/handoff-template.md) and
[write/resume protocol](../guides/agent-workflow.md#durable-handoff).

Create a uniquely named dated record here, such as `YYYY-MM-DD-topic-01.md`,
when work will continue or transfer. Advance the matching pointer after the new
record is ready; retain the previous record under history. Match scope and branch
before choosing a handoff; the newest filename alone does not make it applicable.

## Previous handoffs

The handoffs written before 2026-12-18 belong to the earlier private repository
and stay in the owner's archive: they reference its history and branches.

- [2026-12-18-go-rebuild-01](2026-12-18-go-rebuild-01.md): the guideline pull request; superseded by 2026-12-19-go-rebuild-02.
- [2026-12-19-go-rebuild-02](2026-12-19-go-rebuild-02.md): the Go skeleton; superseded by 2026-12-19-go-rebuild-03.
- [2026-12-19-go-rebuild-03](2026-12-19-go-rebuild-03.md): the domain and store stack; superseded by 2026-12-20-go-rebuild-04.
- [2026-12-20-go-rebuild-04](2026-12-20-go-rebuild-04.md): the MQTT subscriber; superseded by 2026-12-20-go-rebuild-05.
- [2026-12-20-go-rebuild-05](2026-12-20-go-rebuild-05.md): configuration and wiring; superseded by 2026-12-20-go-rebuild-06.
- [2026-12-20-go-rebuild-06](2026-12-20-go-rebuild-06.md): retained state publishing; superseded by 2026-12-20-go-rebuild-07.
- [2026-12-20-go-rebuild-07](2026-12-20-go-rebuild-07.md): the collection calendar file; superseded by 2026-12-20-go-rebuild-08.
- [2026-12-20-go-rebuild-08](2026-12-20-go-rebuild-08.md): the notification policy and log; superseded by 2026-12-22-go-rebuild-09.
- [2026-12-22-go-rebuild-09](2026-12-22-go-rebuild-09.md): the notifier and the Telegram bot; superseded by 2026-12-22-go-rebuild-10.
- [2026-12-22-go-rebuild-10](2026-12-22-go-rebuild-10.md): the calendar renewal warnings; superseded by 2026-12-22-go-rebuild-11.
- [2026-12-22-go-rebuild-11](2026-12-22-go-rebuild-11.md): the time limit on the state reads; superseded by 2026-12-22-go-rebuild-12.
- [2026-12-22-go-rebuild-12](2026-12-22-go-rebuild-12.md): the undo in the backend; superseded by 2026-12-22-go-rebuild-13.
- [2026-12-22-go-rebuild-13](2026-12-22-go-rebuild-13.md): the backend status; superseded by 2026-12-23-go-rebuild-14.
- [2026-12-23-go-rebuild-14](2026-12-23-go-rebuild-14.md): the ESP32 program; superseded by 2026-12-24-go-rebuild-15.
- [2026-12-24-go-rebuild-15](2026-12-24-go-rebuild-15.md): the panel's Wi-Fi recovery; superseded by 2026-12-25-go-rebuild-16.
- [2026-12-25-go-rebuild-16](2026-12-25-go-rebuild-16.md): Telegram messages before the panel; superseded by 2026-12-26-go-rebuild-17.
- [2026-12-26-go-rebuild-17](2026-12-26-go-rebuild-17.md): firmware checks in CI; superseded by 2026-12-26-go-rebuild-18.
- [2026-12-26-go-rebuild-18](2026-12-26-go-rebuild-18.md): health check and backup; superseded by 2026-12-26-go-rebuild-19.
- [2026-12-26-go-rebuild-19](2026-12-26-go-rebuild-19.md): backup tests in CI; superseded by 2026-12-26-go-rebuild-20.
- [2026-12-26-go-rebuild-20](2026-12-26-go-rebuild-20.md): the local stack with the real settings; superseded by 2026-12-27-go-rebuild-21.
- [2026-12-27-go-rebuild-21](2026-12-27-go-rebuild-21.md): the local stack after the computer was switched off; superseded by 2026-12-27-go-rebuild-22.
- [2026-12-27-go-rebuild-22](2026-12-27-go-rebuild-22.md): the chat commands and the cat tasks; superseded by 2026-12-27-go-rebuild-23.
- [2026-12-27-go-rebuild-23](2026-12-27-go-rebuild-23.md): the list of the commands and collections by evening; superseded by 2026-12-30-go-rebuild-25.

When continuation ends, move its pointer here with the relevant completion,
acceptance or stopping record. Keep the record paths stable. Do not rewrite an
old checkpoint to make its checks appear current; explicit corrections can link
both records. Canonical documents remain authoritative for current facts, scope,
decisions and roadmap status.
