#pragma once

#include <memory>
#include <random>
#include <string>
#include <string_view>
#include <vector>

#include "rwkv/tape.hpp"

namespace intelligence::rwkv {

inline constexpr int resultCodes = 3;
inline constexpr int timeCodes = 7;

struct Size {
  int width = 32;
  int blocks = 1;
};

struct Vocabulary {
  std::vector<std::string> names;
  std::vector<std::string> models;
};

struct Input {
  int name = 0;
  int result = 0;
  int time = 0;
  int model = 0;
};

struct Memory {
  std::vector<float> previousFirst;
  std::vector<float> previousSecond;
  std::vector<float> table;
};

struct Run {
  const Input* inputs = nullptr;
  const int* targets = nullptr;
  const std::vector<float>* starts = nullptr;
  int length = 0;
  float forgetShare = 0;
  std::mt19937* random = nullptr;
  std::vector<std::vector<float>>* probabilities = nullptr;
};

class Network {
 public:
  Network(Size size, Vocabulary vocabulary, bool startsFromCounts, std::uint32_t seed);

  static Network load(std::string_view content);
  std::string save() const;

  std::size_t parameterCount() const { return weights_.size(); }
  const std::vector<float>& decayed() const { return isDecayed_; }
  std::vector<float>& weights() { return weights_; }
  const Vocabulary& vocabulary() const { return vocabulary_; }
  bool startsFromCounts() const { return startsFromCounts_; }
  Size size() const { return size_; }

  Memory emptyMemory() const;
  std::size_t tapeSize(int length) const;
  double run(Tape& tape, std::vector<float>& gradients, const Run& run, Memory& memory) const;

 private:
  struct Block {
    int firstGain, firstShift, secondGain, secondShift;
    int questionMix, keyMix, valueMix, fadeMix, correctionMix;
    int question, key, value, output;
    int fadeBase, fadeIn, fadeOut, correctionBase, correctionIn, correctionOut;
    int readGain, readShift, channelMix, widen, narrow;
  };

  template <typename Start>
  int addWeights(int count, bool isDecayed, Start start);

  Size size_;
  Vocabulary vocabulary_;
  bool startsFromCounts_;
  std::vector<float> weights_;
  std::vector<float> isDecayed_;
  std::vector<Block> blocks_;
  int names_ = 0, results_ = 0, times_ = 0, models_ = 0;
  int inputGain_ = 0, inputShift_ = 0, outputGain_ = 0, outputShift_ = 0, nameShift_ = 0;
};

}
