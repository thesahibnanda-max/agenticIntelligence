#include "system/stop.hpp"

namespace intelligence::system {

void Stop::request() {
  {
    const std::lock_guard lock(mutex_);
    requested_ = true;
  }
  changed_.notify_all();
}

bool Stop::isRequested() const {
  const std::lock_guard lock(mutex_);
  return requested_;
}

bool Stop::waitFor(std::chrono::milliseconds duration) const {
  std::unique_lock lock(mutex_);
  return changed_.wait_for(lock, duration, [this] { return requested_; });
}

}
