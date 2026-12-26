#pragma once

#include <chrono>
#include <cstdint>
#include <functional>
#include <vector>

#include "dataset/dataset.hpp"
#include "rwkv/network.hpp"

namespace intelligence::rwkv {

struct Sequence {
  std::vector<Input> inputs;
  std::vector<int> targets;
  std::vector<int> nextSteps;
  std::vector<std::vector<float>> starts;
};

struct TrainingData {
  Vocabulary vocabulary;
  std::vector<Sequence> sequences;
  std::vector<int> sequenceOf;
  int userMessage = 0;
};

struct StepRange {
  int start = 0;
  int end = 0;
};

struct PrepareParams {
  StepRange known;
  int end = 0;
  const Vocabulary* vocabulary = nullptr;
};

struct TrainParams {
  Size size;
  bool startsFromCounts = true;
  StepRange learned;
  StepRange checked;
  std::uint32_t seed = 1;
  unsigned threads = 1;
  std::chrono::seconds budget{120};
  std::function<bool()> keepGoing;
};

struct Score {
  int calls = 0;
  int firstRight = 0;
  int firstThreeRight = 0;
  double surprise = 0;
  std::vector<std::pair<int, double>> surprises;
};

TrainingData prepare(const dataset::Dataset& data, const PrepareParams& params);
Network train(const TrainingData& data, const TrainParams& params);
Score scoreOf(const Network& network, const TrainingData& data, StepRange range);
Score scoreOfCounting(const TrainingData& data, StepRange range);
Score scoreOfMostCommon(const TrainingData& data, StepRange range);
std::vector<double> nextProbabilities(const Network& network, const TrainingData& data, int sequence);
std::vector<double> nextProbabilitiesByCounting(const TrainingData& data, int sequence);

int resultCode(const dataset::Step& step);
int timeCode(const dataset::Step& step);

}
