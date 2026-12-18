# Step 1 bench log

- Record type: dated work record. Add new entries at the end; do not rewrite earlier ones.
- Step: [Step 1](../../step-1-mvp-trash-and-fountain.md). Step 1 has **not** been
  formally started: its start decisions are still open. These entries are
  pre-start exploration by the owner and are not Step 1 exit evidence.
- Related: [EXP-001](../../../experiments/EXP-001-esp32-mqtt-ws2812.md),
  [AD-004](../../../arc42/decisions/AD-004-ws2812-leds.md),
  [AD-006](../../../arc42/decisions/AD-006-firmware-toolkit.md)

## 2026-11-13: first bench session (owner-reported)

Source: owner progress summary in OB-2026-11-13.
Agent-recorded from the owner's report; the agent did not observe the bench.

**Hardware received (increment 1.1):** ESP32-WROOM-32 DevKitC (AYWHP, USB-C,
CP2102 USB-serial), ZHITING kit (830-point breadboard, breadboard power supply
module, jumper wires, push buttons, LEDs, resistors, capacitors), BTF-LIGHTING
WS2812B 1 m 60 LEDs with a 3-pin input connector. Total about €49 (C-001 records
€48.97). An Arduino Uno found at home is not used (no Wi-Fi).

**Toolchain:** Arduino IDE, the ESP32 board package, and the Adafruit NeoPixel
library on the Mac. Versions not recorded. The first USB cables were
charge-only; a data-capable cable worked.

**Observations:**

| Check | Result |
| --- | --- |
| Upload a test sketch; a button cycles one LED through green, yellow, red; each press logged to serial | Works (hand-written test firmware, not committed) |
| Button input | Works with jumper wires, then with a breadboard push button |
| Strip ground missing | Strip did not work until ground was connected |
| Strip power and ground swapped at the connector | Board overheated; no lasting damage reported |
| Strip powered at 5 V, data from the ESP32 at 3.3 V | Strip did not respond reliably to the data signal |
| Strip powered at 3.3 V | Strip responds; yellow looks reddish |

**Interpretation (agent):** the 5 V failure matches the risk in AD-004: at 5 V
supply the WS2812B needs a data high of about 0.7 × VDD (≈3.5 V), above the
ESP32's 3.3 V. At 3.3 V supply the logic level works, but 3.3 V is below the
WS2812B's rated supply (about 3.5–5.3 V), so the green and blue dies are
underdriven. That explains reddish yellow and limits brightness; colour tuning
in software can only partly compensate. Running at 5 V needs a level shift
(for example a 74AHCT125, not in the kit) or a first-pixel trick (one LED
powered through a diode drop so its data threshold falls).

**Open items (owner):** second button; re-add the 330 Ω data-line resistor
(in series, close to the strip's DIN); run the strip at 5 V; Wi-Fi connection
to the backend (increment 1.2, EXP-001 part A).

**Limits:** no repetitions counted, no versions or source revision recorded, no
MQTT involved. This does not count as an EXP-001 run.

## 2026-11-24: power supply decision for the strip (owner decision)

Source: owner answers in the agent conversation; agent-recorded. The agent did
not observe the bench.

**Finding:** the ZHITING breadboard power module takes its input only on the
DC-in barrel jack (labelled 7–10 V). Its USB-A socket is an output, so it cannot
be powered from a computer. The kit does not include a DC adapter, and the owner
has none to hand.

**Decision (zero cost, for the walking skeleton):** the strip is powered from
the ESP32's 3V3 pin with the power module removed from the breadboard. The
DevKit regulator supplies roughly 500 mA, so the firmware must light only a few
LEDs at low brightness. At 3.3 V the strip's data level works (see the
2026-11-13 entry) and the colours look reddish.

**Open purchase (C-001):** a 9 V DC adapter with a 5.5 × 2.1 mm barrel plug and
centre-positive polarity is needed for the prototype, with the module set to
3.3 V or, once a level shifter exists, 5 V. Cost to be flagged against C-001
before buying; it is the owner's purchase.

**Pins chosen for increment 1.2 firmware:** button 1 on GPIO 4, button 2 on
GPIO 17, strip data on GPIO 16 through a 330 Ω resistor. Not yet checked on the
bench.
