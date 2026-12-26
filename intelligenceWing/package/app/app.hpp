#pragma once

#include <filesystem>
#include <string>

namespace intelligence::app {

inline constexpr int doNotRestart = 2;

class App {
 public:
  App();

  int run(const std::string& role);

 private:
  int watch();
  int serve();
  int learn();
  int train();

  std::filesystem::path folder_;
  std::filesystem::path queue_;
};

}
