#include <unity.h>

#include <set>
#include <string>

#include "config.h"

// The real configuration of the panel (FR-018): a wrong line fails here, not
// on the bench.

void setUp() {}
void tearDown() {}

void test_nine_tasks_have_their_own_button_and_led() {
  std::set<int> pins, leds;
  std::set<std::string> tasks;
  for (const panel::Mapping& mapping : config::kMappings) {
    pins.insert(mapping.button_pin);
    leds.insert(mapping.led);
    tasks.insert(mapping.task_id);
  }
  TEST_ASSERT_EQUAL_UINT(9, pins.size());
  TEST_ASSERT_EQUAL_UINT(9, leds.size());
  TEST_ASSERT_EQUAL_UINT(9, tasks.size());
  TEST_ASSERT_EQUAL_UINT(0, leds.count(config::kStatusLed));
  TEST_ASSERT_EQUAL_UINT(0, pins.count(config::kStripPin));
}

void test_every_led_is_on_the_strip() {
  for (const panel::Mapping& mapping : config::kMappings) {
    TEST_ASSERT_LESS_THAN(config::kLedCount, mapping.led);
  }
  TEST_ASSERT_LESS_THAN(config::kLedCount, config::kStatusLed);
}

// Pins that the ESP32-WROOM-32 needs for itself, that change how it starts,
// or that have no internal pull-up.
void test_every_pin_is_safe_to_use() {
  const std::set<int> safe = {4, 13, 14, 16, 17, 18, 19, 21, 22, 23, 25, 26, 27, 32, 33};
  for (const panel::Mapping& mapping : config::kMappings) {
    TEST_ASSERT_EQUAL_UINT(1, safe.count(mapping.button_pin));
  }
  TEST_ASSERT_EQUAL_UINT(1, safe.count(config::kStripPin));
}

// FR-022: at least one dark LED between the groups.
void test_the_groups_are_separate() {
  const auto group = [](const std::string& task) { return task.substr(0, task.find('-')); };
  for (const panel::Mapping& a : config::kMappings) {
    for (const panel::Mapping& b : config::kMappings) {
      if (group(a.task_id) != group(b.task_id)) TEST_ASSERT_GREATER_THAN(1, abs(a.led - b.led));
    }
    TEST_ASSERT_GREATER_THAN(1, abs(a.led - config::kStatusLed));
  }
}

int main() {
  UNITY_BEGIN();
  RUN_TEST(test_nine_tasks_have_their_own_button_and_led);
  RUN_TEST(test_every_led_is_on_the_strip);
  RUN_TEST(test_every_pin_is_safe_to_use);
  RUN_TEST(test_the_groups_are_separate);
  return UNITY_END();
}
