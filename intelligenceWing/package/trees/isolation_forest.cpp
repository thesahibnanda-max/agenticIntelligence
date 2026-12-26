#include "trees/isolation_forest.hpp"

#include <algorithm>
#include <cmath>
#include <functional>
#include <numeric>
#include <random>
#include <stdexcept>

namespace intelligence::trees {

namespace {

constexpr int treeCount = 100;
constexpr std::size_t rowsPerTree = 256;
constexpr double eulerGamma = 0.5772156649015329;

double expectedDepth(double rows) {
  if (rows <= 1) {
    return 0;
  }
  if (rows <= 2) {
    return 1;
  }
  return 2 * (std::log(rows - 1) + eulerGamma) - 2 * (rows - 1) / rows;
}

}

IsolationForest::IsolationForest(const std::vector<std::vector<double>>& rows, std::uint32_t seed) {
  if (rows.empty()) {
    throw std::invalid_argument("forest needs rows");
  }
  std::mt19937 random(seed);
  const std::size_t used = std::min(rowsPerTree, rows.size());
  const int maxDepth = static_cast<int>(std::ceil(std::log2(std::max<double>(2, static_cast<double>(used)))));
  averageDepth_ = std::max(expectedDepth(static_cast<double>(used)), 1.0);
  const std::size_t columns = rows.front().size();

  std::vector<int> order(rows.size());
  std::iota(order.begin(), order.end(), 0);
  for (int tree = 0; tree < treeCount; ++tree) {
    for (std::size_t i = 0; i < used; ++i) {
      std::swap(order[i], order[i + random() % (order.size() - i)]);
    }
    std::vector<Node> nodes;
    const std::function<int(std::vector<int>, int)> grow = [&](std::vector<int> members, int depth) {
      const int index = static_cast<int>(nodes.size());
      nodes.push_back({});
      nodes[static_cast<std::size_t>(index)].size = static_cast<int>(members.size());
      if (depth >= maxDepth || members.size() < 2) {
        return index;
      }
      std::vector<int> usable;
      for (std::size_t column = 0; column < columns; ++column) {
        const double first = rows[static_cast<std::size_t>(members.front())][column];
        if (std::any_of(members.begin(), members.end(), [&](int member) { return rows[static_cast<std::size_t>(member)][column] != first; })) {
          usable.push_back(static_cast<int>(column));
        }
      }
      if (usable.empty()) {
        return index;
      }
      const int column = usable[random() % usable.size()];
      const auto valueOf = [&](int member) { return rows[static_cast<std::size_t>(member)][static_cast<std::size_t>(column)]; };
      const auto [low, high] = std::minmax_element(members.begin(), members.end(), [&](int a, int b) { return valueOf(a) < valueOf(b); });
      const double lowest = valueOf(*low);
      const double limit = lowest + (valueOf(*high) - lowest) * std::uniform_real_distribution<double>(0, 1)(random);
      std::vector<int> left, right;
      for (const int member : members) {
        (valueOf(member) <= limit ? left : right).push_back(member);
      }
      if (right.empty()) {
        return index;
      }
      members.clear();
      const int leftIndex = grow(std::move(left), depth + 1);
      const int rightIndex = grow(std::move(right), depth + 1);
      Node& node = nodes[static_cast<std::size_t>(index)];
      node.column = column;
      node.limit = limit;
      node.left = leftIndex;
      node.right = rightIndex;
      return index;
    };
    grow(std::vector<int>(order.begin(), order.begin() + static_cast<std::ptrdiff_t>(used)), 0);
    trees_.push_back(std::move(nodes));
  }
}

double IsolationForest::strangenessOf(const std::vector<double>& row) const {
  double depth = 0;
  for (const auto& nodes : trees_) {
    int index = 0;
    while (nodes[static_cast<std::size_t>(index)].column >= 0) {
      const Node& node = nodes[static_cast<std::size_t>(index)];
      index = row[static_cast<std::size_t>(node.column)] <= node.limit ? node.left : node.right;
      ++depth;
    }
    depth += expectedDepth(nodes[static_cast<std::size_t>(index)].size);
  }
  return std::pow(2.0, -depth / static_cast<double>(trees_.size()) / averageDepth_);
}

}
