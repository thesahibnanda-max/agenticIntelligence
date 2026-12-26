#include "files/files.hpp"

#include <system_error>

#include "utils/file_utils.hpp"

#ifdef _WIN32
#include <windows.h>

#include <stdexcept>
#endif

namespace intelligence::files {

#ifdef _WIN32

namespace {

std::string_view resource(int id) {
  const HRSRC found = FindResourceW(nullptr, MAKEINTRESOURCEW(id), MAKEINTRESOURCEW(10));
  const HGLOBAL loaded = found == nullptr ? nullptr : LoadResource(nullptr, found);
  const void* data = loaded == nullptr ? nullptr : LockResource(loaded);
  if (data == nullptr) {
    throw std::runtime_error("read built-in file " + std::to_string(id));
  }
  return {static_cast<const char*>(data), SizeofResource(nullptr, found)};
}

}

std::string_view honkerExtension() {
  return resource(101);
}

std::string_view languageModel() {
  return resource(102);
}

std::string_view licences() {
  return resource(103);
}

#else

extern "C" {
extern const char intelligence_honker_start[];
extern const char intelligence_honker_end[];
extern const char intelligence_language_model_start[];
extern const char intelligence_language_model_end[];
extern const char intelligence_licences_start[];
extern const char intelligence_licences_end[];
}

std::string_view honkerExtension() {
  return {intelligence_honker_start, static_cast<std::size_t>(intelligence_honker_end - intelligence_honker_start)};
}

std::string_view languageModel() {
  return {intelligence_language_model_start, static_cast<std::size_t>(intelligence_language_model_end - intelligence_language_model_start)};
}

std::string_view licences() {
  return {intelligence_licences_start, static_cast<std::size_t>(intelligence_licences_end - intelligence_licences_start)};
}

#endif

std::filesystem::path unpack(const std::filesystem::path& folder, std::string_view name, std::string_view content) {
  std::filesystem::create_directories(folder);
  const std::filesystem::path path = folder / std::filesystem::path(name);
  std::error_code error;
  if (std::filesystem::file_size(path, error) == content.size() && !error && utils::readFile(path) == content) {
    return path;
  }
  utils::writeFileSafely(path, content);
  return path;
}

}
