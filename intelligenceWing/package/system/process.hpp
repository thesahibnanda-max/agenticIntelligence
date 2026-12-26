#pragma once

#include <chrono>
#include <filesystem>
#include <optional>
#include <string>
#include <vector>

namespace intelligence::system {

class ChildProcess {
 public:
  ChildProcess(const std::filesystem::path& program, const std::vector<std::string>& arguments);
  ~ChildProcess();
  ChildProcess(const ChildProcess&) = delete;
  ChildProcess& operator=(const ChildProcess&) = delete;

  std::optional<int> exitCode();
  void askToStop();
  void stop(std::chrono::milliseconds patience);

 private:
#ifdef _WIN32
  void* process_ = nullptr;
  void* input_ = nullptr;
#else
  int process_ = -1;
  int input_ = -1;
#endif
  std::optional<int> exitCode_;
};

std::filesystem::path programPath();
void waitUntilParentStops();

}
