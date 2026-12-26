#pragma once

#include <cstdint>
#include <string>
#include <string_view>

#include "utils/json_utils.hpp"

namespace intelligence::normalization {

std::string text(std::string_view value);
std::string modelName(std::string_view name);
std::string commandName(std::string_view command);
std::string callName(std::string_view type, std::string_view tool, const utils::Json& input);
std::string goal(std::string_view value);
std::uint64_t inputHash(std::string_view tool, const utils::Json& input, std::string_view workingDirectory);
std::uint64_t changedFileHash(std::string_view type, const utils::Json& input);

}
