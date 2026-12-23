// The Kronos panel: buttons and LEDs for the household's tasks. It publishes
// presses and shows what the broker says; every decision about a task is the
// backend's (FR-017). The logic is in lib/panel; this file connects it to the
// hardware, Wi-Fi and MQTT.

#include <Adafruit_NeoPixel.h>
#include <Arduino.h>
#include <MQTT.h>
#include <WiFi.h>

#include <vector>

#include "button.h"
#include "config.h"
#include "panel.h"
#include "wifi_watch.h"

#if __has_include("secrets.h")
#include "secrets.h"
#else
#error "Copy include/secrets.example.h to include/secrets.h and fill it in"
#endif

namespace {

constexpr char kClientId[] = "kronos-panel";
constexpr int kAtLeastOnce = 1;  // QoS 1, the level of every Kronos topic
constexpr uint32_t kReconnectIntervalMs = 5000;
constexpr uint32_t kShowIntervalMs = 50;

panel::Panel dashboard(config::kMappings, config::kStatusLed);
std::vector<panel::Button> buttons(config::kMappings.size());
Adafruit_NeoPixel strip(config::kLedCount, config::kStripPin, NEO_GRB + NEO_KHZ800);
WiFiClient network;
MQTTClient mqtt(256);

void ShowColors() {
  for (uint16_t led = 0; led < config::kLedCount; led++) {
    const panel::Color color = dashboard.ColorOf(led);
    strip.setPixelColor(led, color.red, color.green, color.blue);
  }
  strip.show();
}

void ReceiveMessage(String& topic, String& payload) { dashboard.Receive(topic.c_str(), payload.c_str()); }

void StartWifi() { WiFi.begin(secrets::kWifiName, secrets::kWifiPassword); }

// Connect tries once and can block for some seconds.
bool Connect() {
  if (!mqtt.connect(kClientId, secrets::kBrokerUser, secrets::kBrokerPassword)) {
    Serial.printf("mqtt_connect_failed error=%d return_code=%d\n", mqtt.lastError(), mqtt.returnCode());
    return false;
  }
  // Before the subscriptions: the retained messages can arrive during them.
  dashboard.Connected();
  if (!mqtt.subscribe(panel::kStateFilter, kAtLeastOnce) ||
      !mqtt.subscribe(panel::kBackendStatusTopic, kAtLeastOnce)) {
    Serial.printf("mqtt_subscribe_failed error=%d\n", mqtt.lastError());
    mqtt.disconnect();
    return false;
  }
  // A press begun without the broker does not count (OD-010).
  for (panel::Button& button : buttons) button.Cancel();
  Serial.println("mqtt_connected");
  return true;
}

// KeepConnected serves the connection, or tries to restore it now and then.
void KeepConnected() {
  static bool was_connected = false;
  static uint32_t last_attempt_ms = 0;
  static panel::WifiWatch wifi_watch;

  // Without Wi-Fi the library would notice only after its keep-alive time.
  // WiFi.status() can still say connected after some disconnections.
  const bool wifi = WiFi.isConnected();
  if (wifi_watch.ShouldRestart(wifi, millis())) {
    Serial.println("wifi_restarted");
    WiFi.disconnect();
    StartWifi();
  }
  if (was_connected && wifi && mqtt.loop()) return;
  if (was_connected) {
    was_connected = false;
    Serial.println("mqtt_connection_lost");
  }
  dashboard.Disconnected();
  if (!wifi || millis() - last_attempt_ms < kReconnectIntervalMs) return;
  ShowColors();  // an attempt can block: show the disconnected pattern first
  was_connected = Connect();
  if (!was_connected) dashboard.Disconnected();
  last_attempt_ms = millis();
}

void ReadButtons() {
  for (size_t i = 0; i < buttons.size(); i++) {
    const bool pressed = digitalRead(config::kMappings[i].button_pin) == LOW;
    const std::string topic = dashboard.TopicFor(i, buttons[i].Update(pressed, millis()));
    if (topic.empty()) continue;
    // Waits for the broker's answer. On a failure the library closes the
    // connection, so the LEDs turn blue and the person presses again.
    // The event may still have arrived: wait for the colours before repeating
    // an undo.
    const bool sent = mqtt.publish(topic.c_str(), "", false, kAtLeastOnce);
    Serial.printf("%s topic=%s\n", sent ? "event_published" : "event_not_confirmed", topic.c_str());
  }
}

}  // namespace

void setup() {
  Serial.begin(115200);
  for (const panel::Mapping& mapping : config::kMappings) pinMode(mapping.button_pin, INPUT_PULLUP);
  strip.begin();
  ShowColors();

  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(true);
  StartWifi();

  mqtt.begin(secrets::kBrokerHost, secrets::kBrokerPort, network);
  mqtt.dropOverflow(true);  // a message too long to be ours must not end the connection
  mqtt.onMessage(ReceiveMessage);
}

void loop() {
  static uint32_t shown_at_ms = 0;

  KeepConnected();
  ReadButtons();
  // Often enough for the eye; repeating it also repairs a disturbed LED.
  if (millis() - shown_at_ms >= kShowIntervalMs) {
    shown_at_ms = millis();
    ShowColors();
  }
  delay(1);  // lets the Wi-Fi task run
}
