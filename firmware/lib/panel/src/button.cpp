#include "button.h"

namespace panel {

Press Button::Update(bool pressed, uint32_t now_ms) {
  // Unsigned subtraction gives the right duration also when the clock wraps.
  if (now_ms - updated_at_ms_ > kMaxGapMs) Cancel();
  updated_at_ms_ = now_ms;

  if (pressed == level_) {
    changing_ = false;
    if (counts_ && now_ms - held_since_ms_ >= kLongPressMs) {
      counts_ = false;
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
    counts_ = true;
    held_since_ms_ = changed_at_ms_;
    return Press::kNone;
  }
  if (!counts_) return Press::kNone;
  counts_ = false;
  return Press::kShort;
}

void Button::Cancel() { *this = Button(); }

}  // namespace panel
