#pragma once

#include <cstdint>
#include <vector>

#include "panel.h"

// The panel's configuration (AD-005). A new task is a new line in kMappings,
// with the ID from the backend's task file. The tests in test/test_config
// check it.
namespace config {

// Buttons connect their pin to ground. LEDs count from the start of the strip.
// Dark LEDs separate the groups (FR-022).
const std::vector<panel::Mapping> kMappings = {
    // Bring out for collection
    {4, "collect-plastica", 0},
    {17, "collect-carta", 1},
    {18, "collect-secco", 2},
    {19, "collect-umido", 3},
    {21, "collect-vetro", 4},
    // Empty the kitchen bin
    {22, "kitchen-umido", 7},
    {23, "kitchen-plastica", 8},
    {25, "kitchen-secco", 9},
    // Cats
    {26, "fountain", 12},
};

constexpr uint8_t kStatusLed = 15;  // white while the backend is not running (OD-029)
constexpr uint8_t kStripPin = 16;
constexpr uint16_t kLedCount = 16;

}  // namespace config
