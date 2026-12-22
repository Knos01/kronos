#include "panel.h"

#include <utility>

namespace panel {

namespace {

constexpr char kTaskPrefix[] = "home/task/";

// ColorOfState returns kOff for anything that is not a known state: a colour
// is never a guess.
Color ColorOfState(const std::string& payload) {
  if (payload == "up_to_date") return kGreen;
  if (payload == "due_soon") return kYellow;
  if (payload == "overdue") return kRed;
  return kOff;
}

}  // namespace

Panel::Panel(std::vector<Mapping> mappings, uint8_t status_led)
    : mappings_(std::move(mappings)), status_led_(status_led), colors_(mappings_.size(), kOff) {}

void Panel::Connected() {
  connected_ = true;
  backend_online_ = false;
  colors_.assign(mappings_.size(), kOff);
}

void Panel::Disconnected() { connected_ = false; }

void Panel::Receive(const std::string& topic, const std::string& payload) {
  if (topic == kBackendStatusTopic) {
    backend_online_ = payload == "online";
    return;
  }
  for (size_t i = 0; i < mappings_.size(); i++) {
    if (topic == std::string(kTaskPrefix) + mappings_[i].task_id + "/state") {
      colors_[i] = ColorOfState(payload);
    }
  }
}

Color Panel::ColorOf(uint8_t led) const {
  if (led == status_led_) {
    if (!connected_) return kDimBlue;
    return backend_online_ ? kOff : kDimWhite;
  }
  for (size_t i = 0; i < mappings_.size(); i++) {
    if (mappings_[i].led == led) return connected_ ? colors_[i] : kDimBlue;
  }
  return kOff;
}

std::string Panel::TopicFor(size_t index, Press press) const {
  if (!connected_ || press == Press::kNone) return "";
  const char* event = press == Press::kLong ? "/undo" : "/done";
  return std::string(kTaskPrefix) + mappings_.at(index).task_id + event;
}

}  // namespace panel
