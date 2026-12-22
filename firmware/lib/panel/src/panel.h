#pragma once

#include <cstddef>
#include <cstdint>
#include <string>
#include <vector>

#include "button.h"

namespace panel {

// One line of the panel's configuration (AD-005): which button and which LED
// belong to a task.
struct Mapping {
  uint8_t button_pin;
  const char* task_id;
  uint8_t led;
};

struct Color {
  uint8_t red, green, blue;
};

inline bool operator==(Color a, Color b) {
  return a.red == b.red && a.green == b.green && a.blue == b.blue;
}

// The colours are dim, because the board's regulator feeds the strip.
constexpr Color kOff{0, 0, 0};
constexpr Color kGreen{0, 24, 0};
constexpr Color kYellow{24, 14, 0};
constexpr Color kRed{32, 0, 0};
constexpr Color kDimBlue{0, 0, 6};
constexpr Color kDimWhite{4, 4, 4};

constexpr char kStateFilter[] = "home/task/+/state";
constexpr char kBackendStatusTopic[] = "home/device/backend/status";

// Panel decides what the LEDs show and what a press publishes. It holds only
// what the broker said since the last connect, and no task logic (FR-017).
class Panel {
 public:
  // status_led shows that the backend is not running (OD-029).
  Panel(std::vector<Mapping> mappings, uint8_t status_led);

  // Connected and Disconnected follow the MQTT connection. Everything the
  // panel knew is forgotten: the broker sends the retained messages again,
  // and a task without one is unknown (OD-033).
  void Connected();
  void Disconnected();

  // Receive takes one message from the broker.
  void Receive(const std::string& topic, const std::string& payload);

  // ColorOf returns what the LED shows now.
  Color ColorOf(uint8_t led) const;

  // TopicFor returns the topic to publish, with an empty payload, for a press
  // of the button of mapping index; empty when there is nothing to publish.
  std::string TopicFor(size_t index, Press press) const;

 private:
  std::vector<Mapping> mappings_;
  uint8_t status_led_;
  bool connected_ = false;
  bool backend_online_ = false;
  std::vector<Color> colors_;  // one for each mapping
};

}  // namespace panel
