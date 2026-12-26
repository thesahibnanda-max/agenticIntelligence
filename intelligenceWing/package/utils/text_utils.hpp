#pragma once

#include <cstdint>
#include <string>
#include <string_view>
#include <vector>

namespace intelligence::utils {

std::string trim(std::string_view text);
std::string lower(std::string_view text);
std::string shorten(std::string_view text, std::size_t maxBytes);
std::vector<std::string> split(std::string_view text, char separator);
std::uint64_t hashOf(std::string_view text, std::uint64_t seed = 14695981039346656037ULL);
std::string toHex(std::uint64_t value);
std::string percent(double share);

}
