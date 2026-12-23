#include "wifi_watch.h"

namespace panel {

bool WifiWatch::ShouldRestart(bool connected, uint32_t now_ms) {
  if (connected) {
    waiting_since_ms_ = now_ms;
    return false;
  }
  // Unsigned subtraction gives the right duration also when the clock wraps.
  if (now_ms - waiting_since_ms_ < kWifiRestartMs) return false;
  waiting_since_ms_ = now_ms;
  return true;
}

}  // namespace panel
