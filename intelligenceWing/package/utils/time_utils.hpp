#pragma once

#include <cstdint>
#include <optional>
#include <string>
#include <string_view>

namespace intelligence::utils {

std::int64_t nowMicroseconds();
std::optional<std::int64_t> timestampToMicroseconds(std::string_view timestamp);
std::string microsecondsToTimestamp(std::int64_t microseconds);

}
