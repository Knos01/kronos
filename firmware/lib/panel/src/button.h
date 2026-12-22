#pragma once

#include <cstdint>

namespace panel {

// What a button has just reported.
enum class Press {
  kNone,
  kShort,  // released before kLongPressMs: the task is done
  kLong,   // held for kLongPressMs: undo (FR-021)
};

constexpr uint32_t kDebounceMs = 30;
constexpr uint32_t kLongPressMs = 2000;

// Button turns the raw level of one button into presses. A long press is
// reported once, while the button is still held, and its release reports
// nothing, so it never also counts as a completion.
class Button {
 public:
  // Update takes the level read at now_ms, a clock in milliseconds that may
  // wrap around. Call it often, at least every few milliseconds.
  Press Update(bool pressed, uint32_t now_ms);

  // Cancel forgets the press in progress: nothing is reported until the
  // button has been released and pressed again.
  void Cancel();

 private:
  enum class State {
    kIgnored,  // held, but nothing more to report until it is released
    kReleased,
    kHeld,
  };

  // A button held at power-on, or stuck, must not report anything.
  State state_ = State::kIgnored;
  bool level_ = true;           // the debounced level
  bool changing_ = false;       // the raw level differs from level_
  uint32_t changed_at_ms_ = 0;  // since when it differs
  uint32_t held_since_ms_ = 0;
};

}  // namespace panel
