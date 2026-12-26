#pragma once

#include <cstdint>
#include <vector>

namespace intelligence::trees {

class IsolationForest {
 public:
  IsolationForest(const std::vector<std::vector<double>>& rows, std::uint32_t seed);

  double strangenessOf(const std::vector<double>& row) const;

 private:
  struct Node {
    int column = -1;
    double limit = 0;
    int left = 0;
    int right = 0;
    int size = 0;
  };

  std::vector<std::vector<Node>> trees_;
  double averageDepth_ = 1;
};

}
