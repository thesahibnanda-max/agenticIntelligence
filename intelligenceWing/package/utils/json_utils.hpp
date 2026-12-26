#pragma once

#include <nlohmann/json.hpp>
#include <string>
#include <string_view>

namespace intelligence::utils {

using Json = nlohmann::json;

std::string toText(const Json& value);
Json fromText(std::string_view text);

std::string textField(const Json& object, const char* name);
Json objectField(const Json& object, const char* name);

}
