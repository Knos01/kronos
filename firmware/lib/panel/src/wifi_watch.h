#pragma once

#include <cstdint>

namespace panel {

constexpr uint32_t kWifiRestartMs = 30000;

// WifiWatch says when to start the Wi-Fi again. The ESP32 core reconnects by
// itself after most failures, but gives up after some, for example a failed
// authentication while the router restarts.
class WifiWatch {
 public:
  // ShouldRestart takes the Wi-Fi state at now_ms, a clock in milliseconds that
  // may wrap around. It returns true once for every kWifiRestartMs without
  // Wi-Fi.
  bool ShouldRestart(bool connected, uint32_t now_ms);

 private:
  uint32_t waiting_since_ms_ = 0;
};

}  // namespace panel
