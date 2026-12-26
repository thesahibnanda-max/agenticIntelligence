#include "readiness/readiness.hpp"

#include <algorithm>

namespace intelligence::readiness {

std::vector<rwkv::StepRange> lastWindows(const dataset::Dataset& data) {
  const int calls = data.countCalls();
  if (calls < minCallsToCheck) {
    return {};
  }
  const int perWindow = std::clamp(calls / 10, 50, 500);
  std::vector<rwkv::StepRange> windows;
  int end = static_cast<int>(data.steps.size());
  for (int window = 0; window < checkCount; ++window) {
    int start = end;
    for (int found = 0; start > 0 && found < perWindow;) {
      --start;
      found += data.steps[static_cast<std::size_t>(start)].isCall;
    }
    windows.push_back({start, end});
    end = start;
  }
  std::reverse(windows.begin(), windows.end());
  return windows;
}

enums::State stateAfterChecks(enums::State previous, int wins) {
  if (wins == checkCount || (previous == enums::State::ready && wins == checkCount - 1)) {
    return enums::State::ready;
  }
  return stateAfter(previous, false);
}

enums::State stateAfter(enums::State previous, bool isReady) {
  if (isReady) {
    return enums::State::ready;
  }
  return previous == enums::State::learning ? enums::State::learning : enums::State::paused;
}

}
