#pragma once

#include <filesystem>
#include <string_view>

namespace intelligence::files {

#ifdef _WIN32
inline constexpr std::string_view honkerExtensionName = "honker_extension.dll";
#elif defined(__APPLE__)
inline constexpr std::string_view honkerExtensionName = "honker_extension.dylib";
#else
inline constexpr std::string_view honkerExtensionName = "honker_extension.so";
#endif

std::string_view honkerExtension();
std::string_view languageModel();
std::string_view licences();

std::filesystem::path unpack(const std::filesystem::path& folder, std::string_view name, std::string_view content);

}
