#include <unity.h>

#include "wifi_watch.h"

using panel::kWifiRestartMs;
using panel::WifiWatch;

void setUp() {}
void tearDown() {}

void test_restarts_once_for_every_period_without_wifi() {
  WifiWatch watch;
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, kWifiRestartMs - 1));
  TEST_ASSERT_TRUE(watch.ShouldRestart(false, kWifiRestartMs));
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, kWifiRestartMs + 1));
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, 2 * kWifiRestartMs - 1));
  TEST_ASSERT_TRUE(watch.ShouldRestart(false, 2 * kWifiRestartMs));
}

void test_the_period_starts_when_the_wifi_is_lost() {
  WifiWatch watch;
  const uint32_t lost_at = 10 * kWifiRestartMs;
  TEST_ASSERT_FALSE(watch.ShouldRestart(true, lost_at));
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, lost_at + kWifiRestartMs - 1));
  TEST_ASSERT_TRUE(watch.ShouldRestart(false, lost_at + kWifiRestartMs));
}

// millis() wraps around after 49 days.
void test_works_while_the_clock_wraps_around() {
  WifiWatch watch;
  const uint32_t lost_at = UINT32_MAX - 1000;
  TEST_ASSERT_FALSE(watch.ShouldRestart(true, lost_at));
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, lost_at + 500));
  TEST_ASSERT_FALSE(watch.ShouldRestart(false, lost_at + kWifiRestartMs - 1));
  TEST_ASSERT_TRUE(watch.ShouldRestart(false, lost_at + kWifiRestartMs));
}

int main() {
  UNITY_BEGIN();
  RUN_TEST(test_restarts_once_for_every_period_without_wifi);
  RUN_TEST(test_the_period_starts_when_the_wifi_is_lost);
  RUN_TEST(test_works_while_the_clock_wraps_around);
  return UNITY_END();
}
