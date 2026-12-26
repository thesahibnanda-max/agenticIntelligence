#pragma once

#include <atomic>
#include <filesystem>
#include <random>
#include <string>

#include "repository/models.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::tests {

class TemporaryFolder {
 public:
  TemporaryFolder() {
    std::random_device random;
    path_ = std::filesystem::temp_directory_path() / ("intelligence-test-" + utils::toHex((static_cast<std::uint64_t>(random()) << 32) | random()));
    std::filesystem::create_directories(path_);
  }
  ~TemporaryFolder() {
    std::error_code ignored;
    std::filesystem::remove_all(path_, ignored);
  }
  const std::filesystem::path& path() const { return path_; }

 private:
  std::filesystem::path path_;
};

inline repository::Step callStep(const std::string& name, const std::string& session, std::int64_t at) {
  static std::atomic<std::int64_t> nextID = 0;
  repository::Step step;
  step.eventID = "event-" + std::to_string(++nextID);
  step.sessionID = session;
  step.turnID = session + "-turn";
  step.projectID = "project";
  step.type = "TOOL_CALL";
  step.name = name;
  step.inputHash = static_cast<std::uint64_t>(nextID);
  step.startedAtUs = 1'700'000'000'000'000 + at * 1'000'000;
  step.timeTakenMs = 100;
  step.outcome = 1;
  step.usefulness = 80;
  step.model = "claude-opus";
  return step;
}

}
