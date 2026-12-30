# Domain glossary

Terms are defined once and reused in requirements, code, MQTT topics, and logs.
Code identifiers are suggestions until the owner approves them in a code review.

| Term | Meaning | Authority / related requirement |
| --- | --- | --- |
| Task | A recurring household chore tracked by Kronos, for example `collect-umido` or `fountain`. Stored as a data record. | Owner configures; FR-001 |
| Task ID | A stable lowercase identifier used in MQTT topics and the database (`fountain`). It never changes after creation (**proposal**). | FR-001, FR-015 |
| Schedule type | How a task's due time is computed: `interval` or `calendar`. | FR-001, FR-007, FR-008 |
| Interval | For an interval task, the elapsed duration from the latest completion to the next due time. | FR-007, AD-009 |
| Collection calendar | Owner-entered configuration of the municipality's waste collection days per waste type, including holiday moves. | FR-008, FR-010, OD-006 |
| Collection day | A date on which a waste type is collected. | FR-008 |
| Waste type | A collection category: umido, carta, vetro, secco, plastica. | OD-006, calendar |
| Collection task | A calendar task for bringing one waste type out the evening before its collection day (`collect-…`). | FR-008, FR-009 |
| Kitchen-bin task | An interval task for emptying one indoor kitchen bin into the outside bins (`kitchen-…`). | FR-020, FR-022 |
| Undo | A long press (at least 2 s) that cancels a task's latest completion if it is less than 10 minutes old. | FR-021, OD-019 |
| Due time | The instant at which a task becomes overdue. For collection tasks, 19:00 the evening before the collection day (OD-005). | FR-004, FR-009 |
| Yellow threshold | The duration before the due time at which a task becomes due soon. | FR-001, FR-004 |
| Task state | Exactly one of: **up to date** (green), **due soon** (yellow), **overdue** (red). Derived, never stored as truth (proposal AD-009). | FR-003 |
| Completion | A record that a task was done: task ID, when, who, and source. Created only from a valid `done` event or a press of a "Fatto" button in Telegram. | FR-005, FR-006, FR-061 |
| Effective completion | A completion that resets the task's timer, as opposed to a duplicate within the deduplication window. | FR-014 |
| Completer ("who") | The person or device credited with a completion. Identification method is OD-009. | FR-006 |
| Source | Whether a task is completed by a `button` or a `sensor`. | FR-001, FR-019 |
| Done event | An MQTT message on `home/task/{id}/done` meaning "this task was just done". | FR-015 |
| State message | A retained MQTT message on `home/task/{id}/state`, published by the backend. | FR-016 |
| Retained message | An MQTT message the broker keeps and sends immediately to each new subscriber of that topic. | FR-016 |
| Notification | A Telegram message to the household's group, sent when a task turns overdue (and for escalations per OD-008), or as the early notice of a collection. | FR-011, FR-012, FR-066 |
| Escalation | A repeated or stronger notification for a task that stays overdue, bounded to avoid a flood. | FR-012, OD-008 |
| Household member | A person of the household who does chores. Whoever is in the Telegram group also receives the notifications. | Specification, users |
| Panel | The ESP32 device (an ESP32-WROOM-32 dev board in Step 1) with buttons and WS2812B LEDs. It is a breadboard in Step 1 and an enclosure from Step 3. | FR-017, FR-018 |
| Mapping | Firmware configuration that binds a button input and an LED index to a task ID. | FR-018 |
| Sensor node | An ESP32 with a sensor that publishes done events or other measurements (Steps 4, 5, 7, 8). | FR-019 |
| Backend | The service that owns tasks, completions, schedules, states, and notifications. | FR-017 |
| Broker | The Mosquitto MQTT server that relays messages between devices and the backend. | AD-003 |
| Mac agent | A small program on the owner's Mac that receives an MQTT message and runs `pmset displaysleepnow` (Step 7). | FR-036 |
| Step / expansion | A roadmap stage. Steps 2–8 are expansions after the Step 1 MVP. | [Roadmap](../roadmap.md) |
