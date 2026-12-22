#include <unity.h>

#include "panel.h"

using namespace panel;

namespace {

constexpr uint8_t kFountainLed = 0;
constexpr uint8_t kPaperLed = 5;
constexpr uint8_t kStatusLed = 9;
constexpr uint8_t kUnusedLed = 3;

Panel NewPanel() {
  return Panel({{4, "fountain", kFountainLed}, {17, "collect-paper", kPaperLed}}, kStatusLed);
}

void ExpectColor(Color want, Color got) {
  TEST_ASSERT_EQUAL_UINT8(want.red, got.red);
  TEST_ASSERT_EQUAL_UINT8(want.green, got.green);
  TEST_ASSERT_EQUAL_UINT8(want.blue, got.blue);
}

}  // namespace

void setUp() {}
void tearDown() {}

void test_each_state_has_its_color_on_the_tasks_led_only() {
  Panel p = NewPanel();
  p.Connected();
  p.Receive("home/task/collect-paper/state", "up_to_date");
  ExpectColor(kGreen, p.ColorOf(kPaperLed));
  p.Receive("home/task/collect-paper/state", "due_soon");
  ExpectColor(kYellow, p.ColorOf(kPaperLed));
  p.Receive("home/task/collect-paper/state", "overdue");
  ExpectColor(kRed, p.ColorOf(kPaperLed));
  ExpectColor(kOff, p.ColorOf(kFountainLed));
}

void test_every_color_is_different() {
  const Color colors[] = {kOff, kGreen, kYellow, kRed, kDimBlue, kDimWhite};
  for (size_t i = 0; i < 6; i++) {
    for (size_t j = 0; j < i; j++) TEST_ASSERT_FALSE(colors[i] == colors[j]);
  }
}

// OD-010: a pattern that no task colour uses, on every LED of the panel.
void test_without_the_broker_every_led_is_dim_blue() {
  Panel p = NewPanel();
  for (int round = 0; round < 2; round++) {
    ExpectColor(kDimBlue, p.ColorOf(kFountainLed));
    ExpectColor(kDimBlue, p.ColorOf(kPaperLed));
    ExpectColor(kDimBlue, p.ColorOf(kStatusLed));
    ExpectColor(kOff, p.ColorOf(kUnusedLed));
    p.Connected();
    p.Receive("home/task/fountain/state", "overdue");
    p.Disconnected();
  }
}

// OD-033: a colour is never a guess.
void test_a_task_without_a_known_state_is_off() {
  Panel p = NewPanel();
  p.Connected();
  ExpectColor(kOff, p.ColorOf(kFountainLed));
  for (const char* payload : {"", "purple", "Overdue", "overdue "}) {
    p.Receive("home/task/fountain/state", "overdue");
    p.Receive("home/task/fountain/state", payload);
    ExpectColor(kOff, p.ColorOf(kFountainLed));
  }
}

// The state can have been cleared while the panel was away, and then the
// broker sends nothing.
void test_a_reconnect_forgets_the_old_colors_and_status() {
  Panel p = NewPanel();
  p.Connected();
  p.Receive("home/task/fountain/state", "overdue");
  p.Receive(kBackendStatusTopic, "online");
  p.Disconnected();
  p.Connected();
  ExpectColor(kOff, p.ColorOf(kFountainLed));
  ExpectColor(kDimWhite, p.ColorOf(kStatusLed));
}

// OD-029: the colours stay, and anything but online lights the white LED.
void test_the_white_led_is_on_unless_the_backend_is_online() {
  Panel p = NewPanel();
  p.Connected();
  p.Receive("home/task/fountain/state", "overdue");
  ExpectColor(kDimWhite, p.ColorOf(kStatusLed));
  for (const char* payload : {"offline", "", "Online"}) {
    p.Receive(kBackendStatusTopic, "online");
    ExpectColor(kOff, p.ColorOf(kStatusLed));
    p.Receive(kBackendStatusTopic, payload);
    ExpectColor(kDimWhite, p.ColorOf(kStatusLed));
    ExpectColor(kRed, p.ColorOf(kFountainLed));
  }
}

void test_messages_for_others_change_nothing() {
  Panel p = NewPanel();
  p.Connected();
  p.Receive("home/task/fountain/state", "up_to_date");
  for (const char* topic : {"home/task/litter/state", "home/task/fountain/done", "home/task/fountain/state/x",
                            "home/task/fountain", "home/device/panel/status", ""}) {
    p.Receive(topic, "overdue");
  }
  ExpectColor(kGreen, p.ColorOf(kFountainLed));
  ExpectColor(kOff, p.ColorOf(kPaperLed));
}

void test_a_press_publishes_the_event_of_its_task() {
  Panel p = NewPanel();
  p.Connected();
  TEST_ASSERT_EQUAL_STRING("home/task/fountain/done", p.TopicFor(0, Press::kShort).c_str());
  TEST_ASSERT_EQUAL_STRING("home/task/collect-paper/undo", p.TopicFor(1, Press::kLong).c_str());
  TEST_ASSERT_EQUAL_STRING("", p.TopicFor(0, Press::kNone).c_str());
}

// OD-010: no offline queue. A stopped backend is different: the broker keeps
// the event for it.
void test_presses_count_without_the_backend_but_not_without_the_broker() {
  Panel p = NewPanel();
  TEST_ASSERT_EQUAL_STRING("", p.TopicFor(0, Press::kShort).c_str());
  p.Connected();
  p.Receive(kBackendStatusTopic, "offline");
  TEST_ASSERT_EQUAL_STRING("home/task/fountain/done", p.TopicFor(0, Press::kShort).c_str());
  p.Disconnected();
  TEST_ASSERT_EQUAL_STRING("", p.TopicFor(0, Press::kShort).c_str());
}

int main() {
  UNITY_BEGIN();
  RUN_TEST(test_each_state_has_its_color_on_the_tasks_led_only);
  RUN_TEST(test_every_color_is_different);
  RUN_TEST(test_without_the_broker_every_led_is_dim_blue);
  RUN_TEST(test_a_task_without_a_known_state_is_off);
  RUN_TEST(test_a_reconnect_forgets_the_old_colors_and_status);
  RUN_TEST(test_the_white_led_is_on_unless_the_backend_is_online);
  RUN_TEST(test_messages_for_others_change_nothing);
  RUN_TEST(test_a_press_publishes_the_event_of_its_task);
  RUN_TEST(test_presses_count_without_the_backend_but_not_without_the_broker);
  return UNITY_END();
}
