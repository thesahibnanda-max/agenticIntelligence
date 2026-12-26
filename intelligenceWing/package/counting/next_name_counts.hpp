#pragma once

#include <cstdint>
#include <unordered_map>
#include <vector>

namespace intelligence::counting {

struct Transition {
  int beforePrevious = 0;
  int previous = 0;
  int next = 0;
};

class NextNameCounts {
 public:
  explicit NextNameCounts(int names);

  void add(const Transition& transition, double times = 1);
  std::vector<double> probabilities(int beforePrevious, int previous) const;
  const std::vector<double>& overall() const { return overall_; }

 private:
  struct Row {
    double total = 0;
    std::unordered_map<int, double> next;
  };

  static void blend(std::vector<double>& probabilities, const Row& row, double trust);

  std::vector<double> overall_;
  double overallTotal_ = 0;
  std::unordered_map<int, Row> afterOne_;
  std::unordered_map<std::uint64_t, Row> afterTwo_;
};

}
