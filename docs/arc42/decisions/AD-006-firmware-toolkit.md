# AD-006: Firmware toolkit for Step 1

- Decision status: accepted
- Implementation status: partial
- Date: 2026-11-15
- Owner / decision authority: project owner
- Decide by: not applicable (accepted 2026-11-15)
- Related requirements / quality scenarios: FR-015–FR-018; QA-001, QA-002
- Related ODs / experiments / step: OD-004, OD-010; EXP-001; Step 1
- Supersedes / superseded by: none

## Context and forces

The owner accepts "ESPHome or Arduino C++ to start fast; Rust with esp-rs
possibly later" (C-006). The firmware must publish `done` on custom topics,
subscribe to retained `state`, drive WS2812B, debounce buttons, and read a
mapping from configuration (AD-005). Code is hand-written (C-003), but the brief
names the Kotlin backend as the practice target. Firmware is not named as one.

## Options

1. **ESPHome (YAML plus small lambdas).** MQTT with custom topics
   (`on_message`, `mqtt.publish`), WS2812 through `esp32_rmt_led_strip`,
   debounce, OTA, and Wi-Fi reconnect are built in. The mapping is naturally
   configuration. It is the fastest start, but logic in YAML lambdas is clumsy,
   and it is configuration rather than code practice.
2. **Arduino C++ with PlatformIO** (PubSubClient or AsyncMqttClient, plus
   Adafruit NeoPixel or FastLED). Full control and real code practice. More code
   to write for reconnects, OTA, and TLS.
3. **Rust with esp-rs.** The owner marked it "possibly later". The toolchain is
   heavier and slower to start.

## Proposed decision and rationale

Recommend **ESPHome** for Step 1. It matches "to start fast". The mapping is
configuration by design (AD-005), and it handles Wi-Fi and MQTT reconnects and
OTA, which the panel needs for reboot recovery (FR-016). Keep Arduino C++ or
esp-rs as a later rewrite if the owner wants firmware coding practice. The
MQTT contract keeps that rewrite local to the device. This stays proposed until
the owner decides.

## Consequences

- With ESPHome, TLS to a remote broker depends on ESPHome's support on the
  ESP32-WROOM-32 panel. EXP-001 must check this before production (AD-011).
- Choosing Arduino means more hand-written firmware before the first end-to-end test.

## Acceptance or resolution

Accepted on 2026-11-15 by the project owner at Step 1 start (owner answers in
the agent conversation): **Arduino C++ with PlatformIO**, continuing the
Arduino and Adafruit NeoPixel bench sketch, with library versions pinned in the
repository. This differs from the agent's ESPHome recommendation; the owner
chose code practice. Wi-Fi and MQTT reconnect, long-press detection, and TLS
(if the Oracle stopgap happens) are written as code, not configuration. Since
2026-11-15 an agent writes that code and the owner reviews it (C-003).

## Implementation and evidence

The firmware exists: its logic is tested on the computer, and the program for
the ESP32 compiles (Arduino core 4.0 through `espressif32` 9.0.0, Adafruit
NeoPixel 1.16.0, 256dpi MQTT 2.6.0)
([increment 1.6 record](../../roadmap/records/step-1/increment-1.6-firmware.md)).
It has not run on a board yet.
