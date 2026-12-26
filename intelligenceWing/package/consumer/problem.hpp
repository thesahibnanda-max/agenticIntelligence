#pragma once

#include <stdexcept>

namespace intelligence::consumer {

class TemporaryProblem : public std::runtime_error {
 public:
  using std::runtime_error::runtime_error;
};

}
