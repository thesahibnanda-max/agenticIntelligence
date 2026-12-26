#pragma once

#include <cstddef>
#include <functional>
#include <random>
#include <vector>

namespace intelligence::rwkv {

struct Values {
  float* value = nullptr;
  float* gradient = nullptr;
  int size = 0;
};

enum class Curve { sigmoid, tanh, squaredPositive, fade };

struct MemoryShape {
  int heads = 0;
  int width = 0;
};

struct MemoryUpdate {
  Values memory;
  Values fade;
  Values correction;
  Values unitKey;
  Values value;
  Values key;
};

class Tape {
 public:
  explicit Tape(std::size_t capacity);

  void restart(bool isRecording);
  void backward();
  Values make(int size);

  Values multiply(Values matrix, Values input, int rows);
  Values add(Values left, Values right);
  Values times(Values left, Values right);
  Values mix(Values current, Values previous, Values share);
  Values curve(Values input, Curve kind);
  Values normalize(Values input, Values gain, Values shift, int groups, float smallest);
  Values unit(Values input, int groups);
  Values updateMemory(const MemoryUpdate& update, MemoryShape shape);
  Values readMemory(Values memory, Values question, MemoryShape shape);
  Values forgetSome(Values input, float share, std::mt19937& random);
  void onBackward(std::function<void()> step);

 private:
  std::vector<float> memory_;
  std::size_t used_ = 0;
  std::vector<std::function<void()>> steps_;
  bool isRecording_ = true;
};

}
