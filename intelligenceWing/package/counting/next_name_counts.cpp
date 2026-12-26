#include "counting/next_name_counts.hpp"

namespace intelligence::counting {

namespace {

constexpr double startCount = 0.01;
constexpr double trustInOne = 3;
constexpr double trustInTwo = 8;

std::uint64_t keyOf(int beforePrevious, int previous) {
  return (static_cast<std::uint64_t>(static_cast<std::uint32_t>(beforePrevious)) << 32) | static_cast<std::uint32_t>(previous);
}

}

NextNameCounts::NextNameCounts(int names) : overall_(static_cast<std::size_t>(names), startCount), overallTotal_(startCount * names) {}

void NextNameCounts::add(const Transition& transition, double times) {
  overall_[static_cast<std::size_t>(transition.next)] += times;
  overallTotal_ += times;
  Row& one = afterOne_[transition.previous];
  one.total += times;
  one.next[transition.next] += times;
  Row& two = afterTwo_[keyOf(transition.beforePrevious, transition.previous)];
  two.total += times;
  two.next[transition.next] += times;
}

void NextNameCounts::blend(std::vector<double>& probabilities, const Row& row, double trust) {
  const double scale = 1 / (row.total + trust);
  for (double& probability : probabilities) {
    probability *= trust * scale;
  }
  for (const auto& [name, count] : row.next) {
    probabilities[static_cast<std::size_t>(name)] += count * scale;
  }
}

std::vector<double> NextNameCounts::probabilities(int beforePrevious, int previous) const {
  std::vector<double> result = overall_;
  for (double& probability : result) {
    probability /= overallTotal_;
  }
  if (const auto row = afterOne_.find(previous); row != afterOne_.end()) {
    blend(result, row->second, trustInOne);
  }
  if (const auto row = afterTwo_.find(keyOf(beforePrevious, previous)); row != afterTwo_.end()) {
    blend(result, row->second, trustInTwo);
  }
  return result;
}

}
