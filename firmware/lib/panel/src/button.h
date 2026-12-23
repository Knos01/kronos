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
constexpr uint32_t kMaxGapMs = 200;  // the longest pause between two updates of one press

// Button turns the raw level of one button into presses. A long press is
// reported once, while the button is still held, and its release reports
// nothing, so it never also counts as a completion.
class Button {
 public:
  // Update takes the level read at now_ms, a clock in milliseconds that may
  // wrap around. Call it every few milliseconds. After a pause of more than
  // kMaxGapMs it cancels the press in progress, because the button may have
  // been released and pressed again meanwhile.
  Press Update(bool pressed, uint32_t now_ms);

  // Cancel forgets the press in progress: nothing is reported until the
  // button has been released for kDebounceMs and pressed again. The main loop
  // calls it on every button after each connect, so that a press begun without
  // the broker does not count (OD-010).
  void Cancel();

 private:
  // A new Button assumes that it is held by a press that does not count, so
  // one held at power-on, or stuck, reports nothing.
  bool level_ = true;           // the debounced level
  bool counts_ = false;         // the press in progress will be reported
  bool changing_ = false;       // the raw level differs from level_
  uint32_t changed_at_ms_ = 0;  // since when it differs
  uint32_t held_since_ms_ = 0;
  uint32_t updated_at_ms_ = 0;
};

}  // namespace panel
