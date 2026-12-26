#pragma once

#include <vector>

#include "dataset/dataset.hpp"
#include "enums/enums.hpp"
#include "rwkv/trainer.hpp"

namespace intelligence::readiness {

inline constexpr int checkCount = 3;
inline constexpr int minCallsToCheck = 200;
inline constexpr double minRightWarnings = 0.7;
inline constexpr int minWarnings = 10;

std::vector<rwkv::StepRange> lastWindows(const dataset::Dataset& data);
enums::State stateAfterChecks(enums::State previous, int wins);
enums::State stateAfter(enums::State previous, bool isReady);

}
