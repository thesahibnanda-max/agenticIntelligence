#include "utils/file_utils.hpp"

#include <chrono>
#include <cstdio>
#include <memory>
#include <random>
#include <stdexcept>
#include <system_error>
#include <thread>

#include "utils/text_utils.hpp"

#ifdef _WIN32
#include <io.h>
#else
#include <unistd.h>
#endif

namespace intelligence::utils {

namespace {

constexpr int maxReplaceAttempts = 50;
constexpr auto replaceInterval = std::chrono::milliseconds(20);
constexpr std::string_view temporaryEnding = ".tmp";

struct CloseFile {
  void operator()(std::FILE* file) const { std::fclose(file); }
};

using File = std::unique_ptr<std::FILE, CloseFile>;

File openFile(const std::filesystem::path& path, bool forWriting) {
#ifdef _WIN32
  File file(_wfopen(path.c_str(), forWriting ? L"wb" : L"rb"));
#else
  File file(std::fopen(path.c_str(), forWriting ? "wb" : "rb"));
#endif
  if (!file) {
    throw std::system_error(errno, std::generic_category(), "open " + path.string());
  }
  return file;
}

void saveToDisk(std::FILE* file) {
#ifdef _WIN32
  const bool isSaved = _commit(_fileno(file)) == 0;
#else
  const bool isSaved = fsync(fileno(file)) == 0;
#endif
  if (!isSaved) {
    throw std::system_error(errno, std::generic_category(), "save file");
  }
}

}

std::string readFile(const std::filesystem::path& path) {
  const File file = openFile(path, false);
  std::string content;
  char block[1 << 16];
  while (const std::size_t size = std::fread(block, 1, sizeof(block), file.get())) {
    content.append(block, size);
  }
  if (std::ferror(file.get())) {
    throw std::runtime_error("read " + path.string());
  }
  return content;
}

void writeFileSafely(const std::filesystem::path& path, std::string_view content) {
  std::filesystem::path temporary = path;
  std::random_device random;
  temporary += "." + toHex((static_cast<std::uint64_t>(random()) << 32) | random()) + std::string(temporaryEnding);
  try {
    const File file = openFile(temporary, true);
    if (std::fwrite(content.data(), 1, content.size(), file.get()) != content.size() || std::fflush(file.get()) != 0) {
      throw std::system_error(errno, std::generic_category(), "write " + temporary.string());
    }
    saveToDisk(file.get());
  } catch (...) {
    std::error_code ignored;
    std::filesystem::remove(temporary, ignored);
    throw;
  }
  std::error_code error;
  for (int attempt = 0; attempt < maxReplaceAttempts; ++attempt) {
    std::filesystem::rename(temporary, path, error);
    if (error != std::errc::permission_denied) {
      break;
    }
    std::this_thread::sleep_for(replaceInterval);
  }
  if (error) {
    std::error_code ignored;
    std::filesystem::remove(temporary, ignored);
    throw std::system_error(error, "replace " + path.string());
  }
}

void removeTemporaryFiles(const std::filesystem::path& folder) {
  std::error_code error;
  for (auto entry = std::filesystem::directory_iterator(folder, error); !error && entry != std::filesystem::directory_iterator(); entry.increment(error)) {
    if (entry->path().extension() == temporaryEnding) {
      std::error_code ignored;
      std::filesystem::remove(entry->path(), ignored);
    }
  }
}

}
