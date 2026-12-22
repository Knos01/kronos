#pragma once

#include <cstdint>
#include <vector>

#include "panel.h"

namespace config {

const std::vector<panel::Mapping> kMappings = {};

constexpr uint8_t kStripPin = 0;
constexpr uint16_t kLedCount = 0;
constexpr uint8_t kStatusLed = 0;

}  // namespace config
