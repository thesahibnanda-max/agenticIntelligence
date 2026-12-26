#pragma once

#include <memory>
#include <string>
#include <vector>

namespace intelligence::trees {

struct Table {
  int columns = 0;
  std::vector<float> values;
  std::vector<float> labels;

  int rows() const { return static_cast<int>(labels.size()); }
  void add(const std::vector<float>& row, bool label);
};

class BoostedTrees {
 public:
  static BoostedTrees train(const Table& table, const std::string& categoryColumns, unsigned threads);
  static BoostedTrees load(const std::string& content);

  std::string save() const;
  double chanceOf(const std::vector<float>& row) const;

 private:
  struct Close {
    void operator()(void* booster) const;
  };

  explicit BoostedTrees(void* booster) : booster_(booster) {}

  std::unique_ptr<void, Close> booster_;
};

}
