#include "button.h"

namespace panel {

Press Button::Update(bool pressed, uint32_t now_ms) {
  // Unsigned subtraction gives the right duration also when the clock wraps.
  if (pressed == level_) {
    changing_ = false;
    if (state_ == State::kHeld && now_ms - held_since_ms_ >= kLongPressMs) {
      state_ = State::kIgnored;
      return Press::kLong;
    }
    return Press::kNone;
  }

  if (!changing_) {
    changing_ = true;
    changed_at_ms_ = now_ms;
  }
  if (now_ms - changed_at_ms_ < kDebounceMs) return Press::kNone;

  level_ = pressed;
  changing_ = false;
  if (pressed) {
    state_ = State::kHeld;
    held_since_ms_ = changed_at_ms_;
    return Press::kNone;
  }
  const bool counts = state_ == State::kHeld;
  state_ = State::kReleased;
  return counts ? Press::kShort : Press::kNone;
}

void Button::Cancel() {
  if (state_ == State::kHeld) state_ = State::kIgnored;
}

}  // namespace panel
