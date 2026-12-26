#pragma once

#include <filesystem>
#include <string_view>

namespace intelligence::system {

void openLog(const std::filesystem::path& path);
void log(std::string_view message);

}
