#include "rwkv/tape.hpp"

#include <algorithm>
#include <cmath>
#include <stdexcept>

namespace intelligence::rwkv {

namespace {

constexpr float fadeScale = 0.60653066F;

float sigmoid(float input) {
  return 1 / (1 + std::exp(-input));
}

}

Tape::Tape(std::size_t capacity) : memory_(capacity) {}

void Tape::restart(bool isRecording) {
  used_ = 0;
  steps_.clear();
  isRecording_ = isRecording;
}

void Tape::backward() {
  for (std::size_t i = steps_.size(); i-- > 0;) {
    steps_[i]();
  }
}

void Tape::onBackward(std::function<void()> step) {
  if (isRecording_) {
    steps_.push_back(std::move(step));
  }
}

Values Tape::make(int size) {
  const std::size_t needed = static_cast<std::size_t>(size) * 2;
  if (needed > memory_.size() - used_) {
    throw std::length_error("network needs more memory than planned");
  }
  float* start = memory_.data() + used_;
  used_ += needed;
  std::fill_n(start, needed, 0.0F);
  return {start, start + size, size};
}

Values Tape::multiply(Values matrix, Values input, int rows) {
  const int columns = input.size;
  const Values output = make(rows);
  for (int row = 0; row < rows; ++row) {
    const float* weights = matrix.value + static_cast<std::ptrdiff_t>(row) * columns;
    float sum = 0;
    for (int column = 0; column < columns; ++column) {
      sum += weights[column] * input.value[column];
    }
    output.value[row] = sum;
  }
  onBackward([=] {
    for (int row = 0; row < rows; ++row) {
      const float gradient = output.gradient[row];
      const float* weights = matrix.value + static_cast<std::ptrdiff_t>(row) * columns;
      float* weightGradients = matrix.gradient + static_cast<std::ptrdiff_t>(row) * columns;
      for (int column = 0; column < columns; ++column) {
        input.gradient[column] += weights[column] * gradient;
        weightGradients[column] += gradient * input.value[column];
      }
    }
  });
  return output;
}

Values Tape::add(Values left, Values right) {
  const Values output = make(left.size);
  for (int i = 0; i < left.size; ++i) {
    output.value[i] = left.value[i] + right.value[i];
  }
  onBackward([=] {
    for (int i = 0; i < left.size; ++i) {
      left.gradient[i] += output.gradient[i];
      right.gradient[i] += output.gradient[i];
    }
  });
  return output;
}

Values Tape::times(Values left, Values right) {
  const Values output = make(left.size);
  for (int i = 0; i < left.size; ++i) {
    output.value[i] = left.value[i] * right.value[i];
  }
  onBackward([=] {
    for (int i = 0; i < left.size; ++i) {
      left.gradient[i] += output.gradient[i] * right.value[i];
      right.gradient[i] += output.gradient[i] * left.value[i];
    }
  });
  return output;
}

Values Tape::mix(Values current, Values previous, Values share) {
  const Values output = make(current.size);
  for (int i = 0; i < current.size; ++i) {
    output.value[i] = current.value[i] + share.value[i] * (previous.value[i] - current.value[i]);
  }
  onBackward([=] {
    for (int i = 0; i < current.size; ++i) {
      const float gradient = output.gradient[i];
      current.gradient[i] += gradient * (1 - share.value[i]);
      previous.gradient[i] += gradient * share.value[i];
      share.gradient[i] += gradient * (previous.value[i] - current.value[i]);
    }
  });
  return output;
}

Values Tape::curve(Values input, Curve kind) {
  const Values output = make(input.size);
  for (int i = 0; i < input.size; ++i) {
    const float x = input.value[i];
    switch (kind) {
      case Curve::sigmoid:
        output.value[i] = sigmoid(x);
        break;
      case Curve::tanh:
        output.value[i] = std::tanh(x);
        break;
      case Curve::squaredPositive:
        output.value[i] = x > 0 ? x * x : 0;
        break;
      case Curve::fade:
        output.value[i] = std::exp(-fadeScale * sigmoid(x));
        break;
    }
  }
  onBackward([=] {
    for (int i = 0; i < input.size; ++i) {
      const float x = input.value[i];
      const float y = output.value[i];
      float slope = 0;
      switch (kind) {
        case Curve::sigmoid:
          slope = y * (1 - y);
          break;
        case Curve::tanh:
          slope = 1 - y * y;
          break;
        case Curve::squaredPositive:
          slope = x > 0 ? 2 * x : 0;
          break;
        case Curve::fade:
          slope = -y * fadeScale * sigmoid(x) * (1 - sigmoid(x));
          break;
      }
      input.gradient[i] += output.gradient[i] * slope;
    }
  });
  return output;
}

Values Tape::normalize(Values input, Values gain, Values shift, int groups, float smallest) {
  const int width = input.size / groups;
  const Values normal = make(input.size);
  const Values scale = make(groups);
  const Values output = make(input.size);
  for (int group = 0; group < groups; ++group) {
    const float* x = input.value + group * width;
    float mean = 0;
    for (int i = 0; i < width; ++i) {
      mean += x[i];
    }
    mean /= static_cast<float>(width);
    float variance = 0;
    for (int i = 0; i < width; ++i) {
      variance += (x[i] - mean) * (x[i] - mean);
    }
    scale.value[group] = 1 / std::sqrt(variance / static_cast<float>(width) + smallest);
    for (int i = 0; i < width; ++i) {
      const int at = group * width + i;
      normal.value[at] = (x[i] - mean) * scale.value[group];
      output.value[at] = normal.value[at] * gain.value[at] + shift.value[at];
    }
  }
  onBackward([=] {
    for (int group = 0; group < groups; ++group) {
      float mean = 0;
      float slope = 0;
      for (int i = 0; i < width; ++i) {
        const int at = group * width + i;
        const float gradient = output.gradient[at];
        gain.gradient[at] += gradient * normal.value[at];
        shift.gradient[at] += gradient;
        normal.gradient[at] = gradient * gain.value[at];
        mean += normal.gradient[at];
        slope += normal.gradient[at] * normal.value[at];
      }
      mean /= static_cast<float>(width);
      slope /= static_cast<float>(width);
      for (int i = 0; i < width; ++i) {
        const int at = group * width + i;
        input.gradient[at] += (normal.gradient[at] - mean - normal.value[at] * slope) * scale.value[group];
      }
    }
  });
  return output;
}

Values Tape::unit(Values input, int groups) {
  const int width = input.size / groups;
  const Values output = make(input.size);
  const Values scale = make(groups);
  for (int group = 0; group < groups; ++group) {
    float sum = 0;
    for (int i = 0; i < width; ++i) {
      sum += input.value[group * width + i] * input.value[group * width + i];
    }
    scale.value[group] = 1 / std::sqrt(sum + 1e-8F);
    for (int i = 0; i < width; ++i) {
      output.value[group * width + i] = input.value[group * width + i] * scale.value[group];
    }
  }
  onBackward([=] {
    for (int group = 0; group < groups; ++group) {
      float along = 0;
      for (int i = 0; i < width; ++i) {
        along += output.gradient[group * width + i] * output.value[group * width + i];
      }
      for (int i = 0; i < width; ++i) {
        const int at = group * width + i;
        input.gradient[at] += (output.gradient[at] - along * output.value[at]) * scale.value[group];
      }
    }
  });
  return output;
}

Values Tape::updateMemory(const MemoryUpdate& u, MemoryShape shape) {
  const int width = shape.width;
  const int rows = shape.heads * width;
  const Values output = make(rows * width);
  const Values stored = make(rows);
  for (int row = 0; row < rows; ++row) {
    const int head = row / width * width;
    const float* memory = u.memory.value + static_cast<std::ptrdiff_t>(row) * width;
    float* next = output.value + static_cast<std::ptrdiff_t>(row) * width;
    float already = 0;
    for (int i = 0; i < width; ++i) {
      already += memory[i] * u.unitKey.value[head + i];
    }
    stored.value[row] = already;
    const float value = u.value.value[row];
    for (int i = 0; i < width; ++i) {
      next[i] = memory[i] * u.fade.value[head + i] - already * u.correction.value[head + i] + value * u.key.value[head + i];
    }
  }
  onBackward([=] {
    for (int row = 0; row < rows; ++row) {
      const int head = row / width * width;
      const float* memory = u.memory.value + static_cast<std::ptrdiff_t>(row) * width;
      float* memoryGradient = u.memory.gradient + static_cast<std::ptrdiff_t>(row) * width;
      const float* gradient = output.gradient + static_cast<std::ptrdiff_t>(row) * width;
      const float already = stored.value[row];
      const float value = u.value.value[row];
      float storedGradient = 0;
      float valueGradient = 0;
      for (int i = 0; i < width; ++i) {
        storedGradient -= gradient[i] * u.correction.value[head + i];
        valueGradient += gradient[i] * u.key.value[head + i];
      }
      u.value.gradient[row] += valueGradient;
      for (int i = 0; i < width; ++i) {
        const int column = head + i;
        u.fade.gradient[column] += gradient[i] * memory[i];
        u.correction.gradient[column] -= gradient[i] * already;
        u.key.gradient[column] += gradient[i] * value;
        u.unitKey.gradient[column] += storedGradient * memory[i];
        memoryGradient[i] += gradient[i] * u.fade.value[column] + storedGradient * u.unitKey.value[column];
      }
    }
  });
  return output;
}

Values Tape::readMemory(Values memory, Values question, MemoryShape shape) {
  const int width = shape.width;
  const int rows = shape.heads * width;
  const Values output = make(rows);
  for (int row = 0; row < rows; ++row) {
    const int head = row / width * width;
    float sum = 0;
    for (int i = 0; i < width; ++i) {
      sum += memory.value[row * width + i] * question.value[head + i];
    }
    output.value[row] = sum;
  }
  onBackward([=] {
    for (int row = 0; row < rows; ++row) {
      const int head = row / width * width;
      const float gradient = output.gradient[row];
      for (int i = 0; i < width; ++i) {
        memory.gradient[row * width + i] += gradient * question.value[head + i];
        question.gradient[head + i] += gradient * memory.value[row * width + i];
      }
    }
  });
  return output;
}

Values Tape::forgetSome(Values input, float share, std::mt19937& random) {
  if (share <= 0) {
    return input;
  }
  const Values output = make(input.size);
  const Values kept = make(input.size);
  std::uniform_real_distribution<float> chance(0, 1);
  for (int i = 0; i < input.size; ++i) {
    kept.value[i] = chance(random) < share ? 0 : 1 / (1 - share);
    output.value[i] = input.value[i] * kept.value[i];
  }
  onBackward([=] {
    for (int i = 0; i < input.size; ++i) {
      input.gradient[i] += output.gradient[i] * kept.value[i];
    }
  });
  return output;
}

}
