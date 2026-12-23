#pragma once

#include <cstdint>

// Copy this file to secrets.h, which is never committed, and fill it in.
namespace secrets {

constexpr char kWifiName[] = "your-wifi-name";  // 2.4 GHz: the ESP32 has no 5 GHz
constexpr char kWifiPassword[] = "your-wifi-password";

constexpr char kBrokerHost[] = "192.0.2.10";  // the computer that runs Mosquitto
constexpr uint16_t kBrokerPort = 1883;
constexpr char kBrokerUser[] = "panel";
constexpr char kBrokerPassword[] = "your-panel-password";  // MQTT_PANEL_PASSWORD in infra/.env

}  // namespace secrets
