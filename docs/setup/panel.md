# Panel setup: wiring, first flash and bench check

Owner steps to put the firmware on the ESP32 and check it on the bench
(increments 1.2 and 1.6). Agents never flash a device or handle its passwords.

**Status: not run yet.** The firmware compiles; it has never run on a board.
If a step shows something else, note the command and what you saw, without
passwords.

You need the board with a **data** USB-C cable, the services and the backend
running on this computer (setup steps 4 and 5), and PlatformIO (step 6 of the
[Windows](windows.md) or [macOS](macos.md) setup). Commands run from
`firmware/` and are the same on both.

## 1. Wire it, with the USB cable unplugged

The panel works with only some buttons wired; start with two.

| Part | Connect |
| --- | --- |
| Each button | one side to its pin, the other to GND. No resistor: the board has its own |
| Strip, data (DIN) | GPIO 16, through the 330 Ω resistor |
| Strip, ground | GND |
| Strip, power | the board's **3V3** pin, with the breadboard power module removed (bench log, 2026-11-24) |

Check power and ground on the strip's connector twice: swapped, they overheat
the board (bench log, 2026-11-13).

LEDs count from the start of the strip. The dark ones separate the groups
(FR-022). [`firmware/include/config.h`](../../firmware/include/config.h) holds
this table:

| Group | Task | Button pin | LED |
| --- | --- | --- | --- |
| Bring out for collection | `collect-plastica` | 4 | 0 |
| | `collect-carta` | 17 | 1 |
| | `collect-secco` | 18 | 2 |
| | `collect-umido` | 19 | 3 |
| | `collect-vetro` | 21 | 4 |
| Empty the kitchen bin | `kitchen-umido` | 22 | 7 |
| | `kitchen-plastica` | 23 | 8 |
| | `kitchen-secco` | 25 | 9 |
| Cats | `fountain` | 26 | 12 |
| Backend not running (white) | none | none | 15 |

The IDs must be the same as in your private task file. If yours differ, change
`config.h`, or the LED stays off and the press is refused by the backend.

## 2. Give it the passwords

1. Copy `include/secrets.example.h` to `include/secrets.h`. Git ignores the
   copy; never commit it or paste it anywhere.
2. Fill in the Wi-Fi name and password (2.4 GHz), the address of this computer
   on the home network, and the broker's `panel` password from `infra/.env`.
   On Windows `ipconfig` shows the address as "IPv4 Address"; on the Mac it is
   `ipconfig getifaddr en0`.

The address can change when the computer reconnects. If the panel stays blue
one day, check it first.

## 3. Flash and watch

```sh
pio run -t upload
pio device monitor
```

The first build downloads the ESP32 tools and takes several minutes. In the
monitor expect `mqtt_connected`; leave it with Ctrl+C.

| You see | Likely reason |
| --- | --- |
| Nothing but blue LEDs, and no line | no Wi-Fi: name, password, or a 5 GHz network |
| `mqtt_connect_failed ... return_code=0` | the broker cannot be reached: address, Docker not running, or the firewall blocks port 1883 |
| `mqtt_connect_failed` with another return code | wrong `panel` password |
| `mqtt_connected`, then the white LED stays on | the backend is not running, or the broker has not been restarted since the access list changed |

## 4. Bench check

Write the result of each line in the [bench log](../roadmap/records/step-1/bench-log.md),
or tell the agent. Use a made-up task file if you do not want test presses in
the real database.

| # | Do | Expect |
| --- | --- | --- |
| 1 | Start everything | each wired task's LED has a colour; the white LED is off |
| 2 | Press a button briefly, 10 times over some minutes, on different tasks | green within a second each time; one `event_published ... /done` in the monitor |
| 3 | Hold the same button for 2 seconds, within 10 minutes | the earlier colour comes back while you still hold it; `.../undo`, and no second `/done` on release |
| 4 | Press reset on the board, 10 times | blue, then the same colours again without a press |
| 5 | Stop the backend with Ctrl+C | the colours stay and the white LED comes on; starting it again turns it off |
| 6 | Stop the broker: `docker compose stop mosquitto` in `infra/` | all blue; a press does nothing. After `docker compose start mosquitto` the colours come back |
| 7 | Look at the panel from where you will use it | you can tell the two groups apart, and yellow from red |
