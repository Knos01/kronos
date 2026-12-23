#include <unity.h>

#include <vector>

#include "button.h"

using panel::Button;
using panel::Press;

namespace {

// Hold reads the same level every millisecond for duration_ms and returns the
// presses reported, moving now_ms forward.
std::vector<Press> Hold(Button& button, bool pressed, uint32_t duration_ms, uint32_t& now_ms) {
  std::vector<Press> reported;
  for (uint32_t i = 0; i < duration_ms; i++) {
    Press press = button.Update(pressed, now_ms++);
    if (press != Press::kNone) reported.push_back(press);
  }
  return reported;
}

void ExpectOnly(Press want, const std::vector<Press>& got) {
  TEST_ASSERT_EQUAL_UINT(1, got.size());
  TEST_ASSERT_TRUE(got[0] == want);
}

void ExpectNothing(const std::vector<Press>& got) { TEST_ASSERT_EQUAL_UINT(0, got.size()); }

}  // namespace

void setUp() {}
void tearDown() {}

void test_short_press_is_reported_once_on_release() {
  Button button;
  uint32_t now = 0;
  ExpectNothing(Hold(button, false, 100, now));
  ExpectNothing(Hold(button, true, 200, now));
  ExpectOnly(Press::kShort, Hold(button, false, 500, now));
}

void test_long_press_is_reported_at_two_seconds_and_not_on_release() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  ExpectNothing(Hold(button, true, 2000, now));  // the last read is 1999 ms after the first
  ExpectOnly(Press::kLong, Hold(button, true, 1, now));
  ExpectNothing(Hold(button, true, 5000, now));
  ExpectNothing(Hold(button, false, 500, now));
}

void test_press_just_under_two_seconds_is_short() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  ExpectNothing(Hold(button, true, 2000, now));
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

void test_bouncing_contacts_are_one_press() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  for (int i = 0; i < 20; i++) {
    ExpectNothing(Hold(button, true, 3, now));
    ExpectNothing(Hold(button, false, 3, now));
  }
  ExpectNothing(Hold(button, true, 200, now));
  for (int i = 0; i < 20; i++) {
    ExpectNothing(Hold(button, false, 3, now));
    ExpectNothing(Hold(button, true, 3, now));
  }
  ExpectOnly(Press::kShort, Hold(button, false, 200, now));
}

void test_a_spike_shorter_than_the_debounce_time_is_ignored() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  ExpectNothing(Hold(button, true, 20, now));
  ExpectNothing(Hold(button, false, 500, now));
}

void test_a_button_held_at_power_on_reports_nothing_until_released() {
  Button button;
  uint32_t now = 0;
  ExpectNothing(Hold(button, true, 5000, now));
  ExpectNothing(Hold(button, false, 100, now));
  Hold(button, true, 100, now);
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

void test_a_cancelled_press_reports_nothing() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  Hold(button, true, 500, now);
  button.Cancel();
  ExpectNothing(Hold(button, true, 5000, now));
  ExpectNothing(Hold(button, false, 100, now));
  Hold(button, true, 100, now);
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

void test_a_cancel_while_released_does_not_lose_the_next_press() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  button.Cancel();
  Hold(button, false, 31, now);
  Hold(button, true, 100, now);
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

// The main loop can stop for seconds, for example to reconnect, right after
// the first read of a press.
void test_a_press_cancelled_while_it_still_bounces_reports_nothing() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  Hold(button, true, 1, now);
  now += 5000;
  button.Cancel();
  ExpectNothing(Hold(button, true, 100, now));
  ExpectNothing(Hold(button, false, 100, now));
  Hold(button, true, 100, now);
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

// While the main loop is blocked nobody sees the button. Two taps around the
// block must not look like one long press, which would undo a completion.
void test_a_press_does_not_continue_over_a_gap_in_the_updates() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  Hold(button, true, 50, now);
  now += panel::kMaxGapMs + 1;
  ExpectNothing(Hold(button, true, 100, now));
  ExpectNothing(Hold(button, false, 100, now));
  Hold(button, true, 100, now);
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

void test_a_short_gap_does_not_lose_the_press() {
  Button button;
  uint32_t now = 0;
  Hold(button, false, 100, now);
  Hold(button, true, 50, now);
  now += panel::kMaxGapMs - 1;
  ExpectNothing(Hold(button, true, 50, now));
  ExpectOnly(Press::kShort, Hold(button, false, 100, now));
}

void test_a_press_counts_from_exactly_the_debounce_time() {
  for (uint32_t held : {panel::kDebounceMs, panel::kDebounceMs + 1}) {
    Button button;
    uint32_t now = 0;
    Hold(button, false, 100, now);
    Hold(button, true, held, now);  // the last read is held - 1 ms after the first
    TEST_ASSERT_EQUAL_UINT(held > panel::kDebounceMs ? 1 : 0, Hold(button, false, 100, now).size());
  }
}

// millis() wraps around after 49 days.
void test_a_long_press_works_while_the_clock_wraps_around() {
  Button button;
  uint32_t now = UINT32_MAX - 1000;
  Hold(button, false, 100, now);
  ExpectNothing(Hold(button, true, 1990, now));
  ExpectOnly(Press::kLong, Hold(button, true, 100, now));
}

void test_the_debounce_works_while_the_clock_wraps_around() {
  Button button;
  uint32_t now = UINT32_MAX - 110;
  Hold(button, false, 100, now);
  ExpectNothing(Hold(button, true, 20, now));  // wraps during this spike
  ExpectNothing(Hold(button, false, 100, now));
}

int main() {
  UNITY_BEGIN();
  RUN_TEST(test_short_press_is_reported_once_on_release);
  RUN_TEST(test_long_press_is_reported_at_two_seconds_and_not_on_release);
  RUN_TEST(test_press_just_under_two_seconds_is_short);
  RUN_TEST(test_bouncing_contacts_are_one_press);
  RUN_TEST(test_a_spike_shorter_than_the_debounce_time_is_ignored);
  RUN_TEST(test_a_button_held_at_power_on_reports_nothing_until_released);
  RUN_TEST(test_a_cancelled_press_reports_nothing);
  RUN_TEST(test_a_cancel_while_released_does_not_lose_the_next_press);
  RUN_TEST(test_a_press_cancelled_while_it_still_bounces_reports_nothing);
  RUN_TEST(test_a_press_does_not_continue_over_a_gap_in_the_updates);
  RUN_TEST(test_a_short_gap_does_not_lose_the_press);
  RUN_TEST(test_a_press_counts_from_exactly_the_debounce_time);
  RUN_TEST(test_a_long_press_works_while_the_clock_wraps_around);
  RUN_TEST(test_the_debounce_works_while_the_clock_wraps_around);
  return UNITY_END();
}
