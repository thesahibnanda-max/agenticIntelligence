#pragma once

#include <chrono>
#include <condition_variable>
#include <mutex>

namespace intelligence::system {

class Stop {
 public:
  void request();
  bool isRequested() const;
  bool waitFor(std::chrono::milliseconds duration) const;

 private:
  mutable std::mutex mutex_;
  mutable std::condition_variable changed_;
  bool requested_ = false;
};

}
