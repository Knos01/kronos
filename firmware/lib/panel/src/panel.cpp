#include "panel.h"

namespace panel {

Panel::Panel(std::vector<Mapping> mappings, uint8_t status_led)
    : mappings_(mappings), status_led_(status_led) {}

void Panel::Connected() {}
void Panel::Disconnected() {}
void Panel::Receive(const std::string&, const std::string&) {}
Color Panel::ColorOf(uint8_t) const { return kOff; }
std::string Panel::TopicFor(size_t, Press) const { return ""; }

}  // namespace panel
