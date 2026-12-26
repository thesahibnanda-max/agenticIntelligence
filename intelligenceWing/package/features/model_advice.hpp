#pragma once

#include <vector>

namespace intelligence::features {

struct TaskValue {
  int kind = 0;
  int model = 0;
  double value = 0;
};

struct Estimate {
  int kind = 0;
  int model = 0;
  int tasks = 0;
  double value = 0;
  double error = 0;
};

std::vector<Estimate> estimateModels(const std::vector<TaskValue>& values);
double chanceThatLower(const Estimate& left, const Estimate& right);

}
