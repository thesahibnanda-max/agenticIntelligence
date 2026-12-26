#pragma once

#include <cstdint>
#include <filesystem>
#include <string>
#include <string_view>

namespace intelligence::utils {

std::string readFile(const std::filesystem::path& path);
void writeFileSafely(const std::filesystem::path& path, std::string_view content);
void removeTemporaryFiles(const std::filesystem::path& folder);

}
