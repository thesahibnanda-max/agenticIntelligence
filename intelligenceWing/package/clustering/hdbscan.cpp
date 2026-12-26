#include "clustering/hdbscan.hpp"

#include <algorithm>
#include <cmath>
#include <functional>
#include <limits>
#include <map>
#include <numeric>
#include <random>

namespace intelligence::clustering {

namespace {

constexpr int powerRounds = 60;

struct Edge {
  int left = 0;
  int right = 0;
  double distance = 0;
};

struct Merge {
  int left = 0;
  int right = 0;
  double distance = 0;
  int size = 0;
};

struct Group {
  int parent = -1;
  double birth = 0;
  double stability = 0;
  std::vector<int> children;
};

double distanceBetween(const std::vector<float>& left, const std::vector<float>& right) {
  double sum = 0;
  for (std::size_t i = 0; i < left.size(); ++i) {
    const double gap = static_cast<double>(left[i]) - right[i];
    sum += gap * gap;
  }
  return std::sqrt(sum);
}

std::vector<double> coreDistances(const std::vector<std::vector<float>>& points, int neighbours) {
  std::vector<double> cores(points.size());
  std::vector<double> distances(points.size());
  const std::size_t rank = std::min(static_cast<std::size_t>(std::max(neighbours, 1)), points.size()) - 1;
  for (std::size_t i = 0; i < points.size(); ++i) {
    for (std::size_t j = 0; j < points.size(); ++j) {
      distances[j] = distanceBetween(points[i], points[j]);
    }
    std::nth_element(distances.begin(), distances.begin() + static_cast<std::ptrdiff_t>(rank), distances.end());
    cores[i] = distances[rank];
  }
  return cores;
}

std::vector<Edge> shortestTree(const std::vector<std::vector<float>>& points, const std::vector<double>& cores) {
  const std::size_t count = points.size();
  std::vector<double> nearest(count, std::numeric_limits<double>::infinity());
  std::vector<int> from(count, 0);
  std::vector<bool> isDone(count);
  std::vector<Edge> edges;
  std::size_t current = 0;
  for (std::size_t added = 1; added < count; ++added) {
    isDone[current] = true;
    std::size_t next = 0;
    double lowest = std::numeric_limits<double>::infinity();
    for (std::size_t i = 0; i < count; ++i) {
      if (isDone[i]) {
        continue;
      }
      const double distance = std::max({distanceBetween(points[current], points[i]), cores[current], cores[i]});
      if (distance < nearest[i]) {
        nearest[i] = distance;
        from[i] = static_cast<int>(current);
      }
      if (nearest[i] < lowest) {
        lowest = nearest[i];
        next = i;
      }
    }
    edges.push_back({from[next], static_cast<int>(next), lowest});
    current = next;
  }
  std::stable_sort(edges.begin(), edges.end(), [](const Edge& a, const Edge& b) { return a.distance < b.distance; });
  return edges;
}

std::vector<Merge> mergeOrder(const std::vector<Edge>& edges, int count) {
  std::vector<int> parent(static_cast<std::size_t>(count) * 2);
  std::iota(parent.begin(), parent.end(), 0);
  std::vector<int> size(parent.size(), 1);
  const auto rootOf = [&](int node) {
    while (parent[static_cast<std::size_t>(node)] != node) {
      parent[static_cast<std::size_t>(node)] = parent[static_cast<std::size_t>(parent[static_cast<std::size_t>(node)])];
      node = parent[static_cast<std::size_t>(node)];
    }
    return node;
  };
  std::vector<Merge> merges;
  for (const auto& edge : edges) {
    const int left = rootOf(edge.left);
    const int right = rootOf(edge.right);
    const int joined = count + static_cast<int>(merges.size());
    parent[static_cast<std::size_t>(left)] = joined;
    parent[static_cast<std::size_t>(right)] = joined;
    size[static_cast<std::size_t>(joined)] = size[static_cast<std::size_t>(left)] + size[static_cast<std::size_t>(right)];
    merges.push_back({left, right, edge.distance, size[static_cast<std::size_t>(joined)]});
  }
  return merges;
}

double densityAt(double distance) {
  return distance > 0 ? 1 / distance : 1e12;
}

}

std::vector<int> hdbscan(const std::vector<std::vector<float>>& points, const HdbscanParams& params) {
  const int count = static_cast<int>(points.size());
  std::vector<int> labels(points.size(), noGroup);
  if (count < 2 * params.minGroupSize) {
    return labels;
  }
  const auto merges = mergeOrder(shortestTree(points, coreDistances(points, params.minNeighbours)), count);
  const auto sizeOf = [&](int node) { return node < count ? 1 : merges[static_cast<std::size_t>(node - count)].size; };

  std::vector<Group> groups(1);
  std::vector<int> leftGroup(points.size(), 0);
  const auto leave = [&](int node, int group, double density) {
    std::vector<int> open{node};
    while (!open.empty()) {
      const int next = open.back();
      open.pop_back();
      if (next < count) {
        leftGroup[static_cast<std::size_t>(next)] = group;
        groups[static_cast<std::size_t>(group)].stability += density - groups[static_cast<std::size_t>(group)].birth;
      } else {
        open.push_back(merges[static_cast<std::size_t>(next - count)].left);
        open.push_back(merges[static_cast<std::size_t>(next - count)].right);
      }
    }
  };

  std::vector<std::pair<int, int>> open{{count + static_cast<int>(merges.size()) - 1, 0}};
  while (!open.empty()) {
    const auto [node, group] = open.back();
    open.pop_back();
    if (node < count) {
      leave(node, group, groups[static_cast<std::size_t>(group)].birth);
      continue;
    }
    const Merge& merge = merges[static_cast<std::size_t>(node - count)];
    const double density = densityAt(merge.distance);
    const bool isLeftBig = sizeOf(merge.left) >= params.minGroupSize;
    const bool isRightBig = sizeOf(merge.right) >= params.minGroupSize;
    if (isLeftBig && isRightBig) {
      groups[static_cast<std::size_t>(group)].stability += (density - groups[static_cast<std::size_t>(group)].birth) * merge.size;
      for (const int child : {merge.left, merge.right}) {
        const int created = static_cast<int>(groups.size());
        groups.push_back({group, density, 0, {}});
        groups[static_cast<std::size_t>(group)].children.push_back(created);
        open.emplace_back(child, created);
      }
      continue;
    }
    for (const auto& [child, isBig] : {std::pair{merge.left, isLeftBig}, std::pair{merge.right, isRightBig}}) {
      if (isBig) {
        open.emplace_back(child, group);
      } else {
        leave(child, group, density);
      }
    }
  }

  std::vector<bool> isChosen(groups.size(), true);
  std::vector<double> best(groups.size());
  isChosen[0] = false;
  for (std::size_t group = groups.size(); group-- > 1;) {
    double ofChildren = 0;
    for (const int child : groups[group].children) {
      ofChildren += best[static_cast<std::size_t>(child)];
    }
    if (!groups[group].children.empty() && ofChildren > groups[group].stability) {
      isChosen[group] = false;
      best[group] = ofChildren;
    } else {
      best[group] = groups[group].stability;
    }
  }
  std::vector<int> labelOf(groups.size(), noGroup);
  int nextLabel = 0;
  for (std::size_t group = 1; group < groups.size(); ++group) {
    const int inherited = labelOf[static_cast<std::size_t>(groups[group].parent)];
    labelOf[group] = inherited != noGroup ? inherited : isChosen[group] ? nextLabel++ : noGroup;
  }
  for (std::size_t i = 0; i < points.size(); ++i) {
    labels[i] = labelOf[static_cast<std::size_t>(leftGroup[i])];
  }
  return labels;
}

std::vector<std::vector<float>> reduceDimensions(const std::vector<std::vector<float>>& points, int dimensions) {
  if (points.empty() || points.front().size() <= static_cast<std::size_t>(dimensions)) {
    return points;
  }
  const std::size_t width = points.front().size();
  std::vector<double> mean(width);
  for (const auto& point : points) {
    for (std::size_t i = 0; i < width; ++i) {
      mean[i] += point[i] / static_cast<double>(points.size());
    }
  }
  std::vector<std::vector<double>> centred(points.size(), std::vector<double>(width));
  for (std::size_t row = 0; row < points.size(); ++row) {
    for (std::size_t i = 0; i < width; ++i) {
      centred[row][i] = points[row][i] - mean[i];
    }
  }
  std::vector<std::vector<float>> reduced(points.size());
  std::mt19937 random(1);
  std::normal_distribution<double> normal;
  for (int dimension = 0; dimension < dimensions; ++dimension) {
    std::vector<double> direction(width);
    for (double& value : direction) {
      value = normal(random);
    }
    std::vector<double> along(points.size());
    for (int round = 0; round < powerRounds; ++round) {
      double length = std::sqrt(std::inner_product(direction.begin(), direction.end(), direction.begin(), 0.0));
      if (length < 1e-12) {
        length = 1;
      }
      for (double& value : direction) {
        value /= length;
      }
      for (std::size_t row = 0; row < points.size(); ++row) {
        along[row] = std::inner_product(direction.begin(), direction.end(), centred[row].begin(), 0.0);
      }
      if (round + 1 == powerRounds) {
        break;
      }
      std::fill(direction.begin(), direction.end(), 0.0);
      for (std::size_t row = 0; row < points.size(); ++row) {
        for (std::size_t i = 0; i < width; ++i) {
          direction[i] += along[row] * centred[row][i];
        }
      }
    }
    for (std::size_t row = 0; row < points.size(); ++row) {
      reduced[row].push_back(static_cast<float>(along[row]));
      for (std::size_t i = 0; i < width; ++i) {
        centred[row][i] -= along[row] * direction[i];
      }
    }
  }
  return reduced;
}

double agreement(const std::vector<int>& left, const std::vector<int>& right) {
  const auto pairs = [](double count) { return count * (count - 1) / 2; };
  std::map<std::pair<int, int>, double> both;
  std::map<int, double> lefts, rights;
  for (std::size_t i = 0; i < left.size(); ++i) {
    ++both[{left[i], right[i]}];
    ++lefts[left[i]];
    ++rights[right[i]];
  }
  double together = 0, inLeft = 0, inRight = 0;
  for (const auto& [key, count] : both) {
    together += pairs(count);
  }
  for (const auto& [key, count] : lefts) {
    inLeft += pairs(count);
  }
  for (const auto& [key, count] : rights) {
    inRight += pairs(count);
  }
  const double all = pairs(static_cast<double>(left.size()));
  if (all == 0) {
    return 1;
  }
  const double expected = inLeft * inRight / all;
  const double highest = (inLeft + inRight) / 2;
  return highest - expected < 1e-12 ? 1 : (together - expected) / (highest - expected);
}

}
