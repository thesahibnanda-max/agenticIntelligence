#pragma once

#include <vector>

namespace intelligence::clustering {

struct HdbscanParams {
  int minGroupSize = 5;
  int minNeighbours = 5;
};

inline constexpr int noGroup = -1;

std::vector<int> hdbscan(const std::vector<std::vector<float>>& points, const HdbscanParams& params);
std::vector<std::vector<float>> reduceDimensions(const std::vector<std::vector<float>>& points, int dimensions);
double agreement(const std::vector<int>& left, const std::vector<int>& right);

}
