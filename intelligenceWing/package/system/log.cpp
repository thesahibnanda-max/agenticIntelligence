#include "system/log.hpp"

#include <cstdio>
#include <fstream>
#include <mutex>
#include <string>
#include <system_error>

#include "utils/text_utils.hpp"
#include "utils/time_utils.hpp"

namespace intelligence::system {

namespace {

constexpr std::uintmax_t maxLogBytes = 2 << 20;
constexpr std::size_t maxMessageBytes = 4000;

std::mutex logMutex;
std::filesystem::path logPath;

}

void openLog(const std::filesystem::path& path) {
  const std::lock_guard lock(logMutex);
  logPath = path;
}

void log(std::string_view message) {
  const std::string line = utils::microsecondsToTimestamp(utils::nowMicroseconds()) + " " + utils::shorten(message, maxMessageBytes) + "\n";
  const std::lock_guard lock(logMutex);
  std::fputs(line.c_str(), stderr);
  if (logPath.empty()) {
    return;
  }
  std::error_code error;
  if (const auto size = std::filesystem::file_size(logPath, error); !error && size > maxLogBytes) {
    std::filesystem::path previous = logPath;
    previous += ".previous";
    std::filesystem::rename(logPath, previous, error);
  }
  std::ofstream file(logPath, std::ios::app | std::ios::binary);
  file << line;
}

}
