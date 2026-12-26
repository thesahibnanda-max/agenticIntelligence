#pragma once

#include <chrono>
#include <filesystem>
#include <functional>
#include <memory>
#include <string>

#include "repository/repository.hpp"
#include "system/process.hpp"
#include "system/stop.hpp"

namespace intelligence::app {

inline constexpr int temporaryProblem = 3;

struct Timing {
  std::chrono::milliseconds poll{1000};
  std::chrono::milliseconds betweenLearning{10000};
  int restFactor = 20;
  int minNewStepsToTrain = 200;
};

class Scheduler {
 public:
  Scheduler(repository::Repository& repository, const system::Stop& stop, Timing timing = {});

  void run();

 private:
  using Clock = std::chrono::steady_clock;

  struct Helper {
    std::string role;
    std::unique_ptr<system::ChildProcess> process;
    Clock::time_point startedAt;
    Clock::time_point nextStart;
    int crashes = 0;
  };

  void check(Helper& helper);
  void start(Helper& helper);
  bool needsLearning();
  bool needsTraining();

  repository::Repository& repository_;
  const system::Stop& stop_;
  Timing timing_;
  Helper learner_;
  Helper trainer_;
};

}
