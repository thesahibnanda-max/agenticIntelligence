#include "rwkv/trainer.hpp"

#include <algorithm>
#include <cmath>
#include <exception>
#include <limits>
#include <map>
#include <memory>
#include <thread>

#include "counting/next_name_counts.hpp"

namespace intelligence::rwkv {

namespace {

constexpr int chunkLength = 64;
constexpr int batchSize = 16;
constexpr int stepsPerCheck = 10;
constexpr int maxChecks = 400;
constexpr int patience = 12;
constexpr float learningRate = 1e-3F;
constexpr float forgetShare = 0.3F;
constexpr float decay = 0.1F;
constexpr float warmupSteps = 20;
constexpr int maxNames = 300;
constexpr int minTimesSeen = 2;
constexpr double smallestChance = 1e-6;

bool isInside(StepRange range, int step) {
  return step >= range.start && step < range.end;
}

class Optimizer {
 public:
  explicit Optimizer(std::size_t size) : average_(size), square_(size) {}

  void update(Network& network, const std::vector<float>& gradients) {
    ++step_;
    double norm = 0;
    for (const float gradient : gradients) {
      norm += static_cast<double>(gradient) * gradient;
    }
    if (!std::isfinite(norm)) {
      return;
    }
    const float clip = norm > 1 ? static_cast<float>(1 / std::sqrt(norm)) : 1;
    const float rate = learningRate * std::min(1.0F, static_cast<float>(step_) / warmupSteps);
    const float averageScale = 1 - std::pow(0.9F, static_cast<float>(step_));
    const float squareScale = 1 - std::pow(0.99F, static_cast<float>(step_));
    auto& weights = network.weights();
    for (std::size_t i = 0; i < weights.size(); ++i) {
      const float gradient = gradients[i] * clip;
      average_[i] = 0.9F * average_[i] + 0.1F * gradient;
      square_[i] = 0.99F * square_[i] + 0.01F * gradient * gradient;
      weights[i] -= rate * (average_[i] / averageScale / (std::sqrt(square_[i] / squareScale) + 1e-8F) + decay * network.decayed()[i] * weights[i]);
    }
  }

 private:
  std::vector<float> average_;
  std::vector<float> square_;
  int step_ = 0;
};

struct Position {
  int sequence = 0;
  int step = 0;
};

void addScore(Score& score, const std::vector<double>& chances, int target, int userMessage, int step) {
  double total = 0;
  for (int name = 0; name < static_cast<int>(chances.size()); ++name) {
    total += name == userMessage ? 0 : chances[static_cast<std::size_t>(name)];
  }
  int better = 0;
  for (int name = 1; name < static_cast<int>(chances.size()); ++name) {
    better += name != userMessage && name != target && chances[static_cast<std::size_t>(name)] >= chances[static_cast<std::size_t>(target)];
  }
  const double surprise = -std::log(std::max(chances[static_cast<std::size_t>(target)] / std::max(total, smallestChance), smallestChance));
  ++score.calls;
  score.firstRight += target != 0 && better == 0;
  score.firstThreeRight += target != 0 && better < 3;
  score.surprise += surprise;
  score.surprises.emplace_back(step, surprise);
}

}

int resultCode(const dataset::Step& step) {
  return step.isCall ? step.outcome + 1 : 0;
}

int timeCode(const dataset::Step& step) {
  if (step.timeTakenMs < 0) {
    return 0;
  }
  int code = 1;
  for (const std::int64_t limit : {100, 1000, 5000, 30000, 120000}) {
    code += step.timeTakenMs >= limit;
  }
  return code;
}

TrainingData prepare(const dataset::Dataset& data, const PrepareParams& params) {
  TrainingData result;
  if (params.vocabulary != nullptr) {
    result.vocabulary = *params.vocabulary;
  } else {
    std::map<int, int> times;
    std::map<int, int> models;
    for (int i = params.known.start; i < params.known.end; ++i) {
      const auto& step = data.steps[static_cast<std::size_t>(i)];
      ++times[step.name];
      ++models[step.model];
    }
    std::vector<std::pair<int, int>> common;
    for (const auto& [name, count] : times) {
      if (count >= minTimesSeen && name != dataset::unknown) {
        common.emplace_back(-count, name);
      }
    }
    std::sort(common.begin(), common.end());
    common.resize(std::min<std::size_t>(common.size(), maxNames));
    result.vocabulary.names.push_back("");
    for (const auto& [count, name] : common) {
      result.vocabulary.names.push_back(data.names.at(name));
    }
    if (result.vocabulary.names.size() < 2) {
      result.vocabulary.names.push_back("unnamed");
    }
    result.vocabulary.models.push_back("");
    for (const auto& [model, count] : models) {
      if (model != dataset::unknown) {
        result.vocabulary.models.push_back(data.models.at(model));
      }
    }
  }

  std::vector<int> names(static_cast<std::size_t>(data.names.size()));
  for (std::size_t i = 1; i < result.vocabulary.names.size(); ++i) {
    names[static_cast<std::size_t>(data.names.find(result.vocabulary.names[i]))] = static_cast<int>(i);
  }
  names[dataset::unknown] = 0;
  std::vector<int> models(static_cast<std::size_t>(data.models.size()));
  for (std::size_t i = 1; i < result.vocabulary.models.size(); ++i) {
    models[static_cast<std::size_t>(data.models.find(result.vocabulary.models[i]))] = static_cast<int>(i);
  }
  models[dataset::unknown] = 0;

  counting::NextNameCounts counts(static_cast<int>(result.vocabulary.names.size()));
  for (const auto& transition : data.oldTransitions) {
    if (const int next = names[static_cast<std::size_t>(data.names.find(transition.next))]; next != 0) {
      counts.add({names[static_cast<std::size_t>(data.names.find(transition.beforePrevious))], names[static_cast<std::size_t>(data.names.find(transition.previous))], next}, static_cast<double>(transition.count));
    }
  }
  struct Before {
    int beforePrevious = 0;
    int previous = 0;
    bool hasStarted = false;
  };
  std::vector<Before> before(data.sequences.size());
  result.sequenceOf.assign(data.sequences.size(), -1);
  for (int i = 0; i < params.end; ++i) {
    const auto& step = data.steps[static_cast<std::size_t>(i)];
    const int name = names[static_cast<std::size_t>(step.name)];
    if (!step.isCall) {
      result.userMessage = name;
    }
    Before& past = before[static_cast<std::size_t>(step.sequence)];
    if (past.hasStarted && name != 0) {
      counts.add({past.beforePrevious, past.previous, name});
    }
    past = {past.previous, name, true};
    if (i < params.known.start) {
      continue;
    }
    int& place = result.sequenceOf[static_cast<std::size_t>(step.sequence)];
    if (place < 0) {
      place = static_cast<int>(result.sequences.size());
      result.sequences.emplace_back();
    }
    Sequence& sequence = result.sequences[static_cast<std::size_t>(place)];
    if (!sequence.inputs.empty()) {
      sequence.targets.back() = name;
      sequence.nextSteps.back() = i;
    }
    sequence.inputs.push_back({name, resultCode(step), timeCode(step), models[static_cast<std::size_t>(step.model)]});
    sequence.targets.push_back(-1);
    sequence.nextSteps.push_back(-1);
    const auto chances = counts.probabilities(past.beforePrevious, name);
    std::vector<float> start(chances.size());
    for (std::size_t k = 0; k < chances.size(); ++k) {
      start[k] = static_cast<float>(std::log(std::max(chances[k], smallestChance)));
    }
    sequence.starts.push_back(std::move(start));
  }
  return result;
}

Score scoreOf(const Network& network, const TrainingData& data, StepRange range) {
  Score score;
  Tape tape(network.tapeSize(chunkLength));
  std::vector<float> unused(network.parameterCount());
  for (const auto& sequence : data.sequences) {
    if (!std::any_of(sequence.nextSteps.begin(), sequence.nextSteps.end(), [&](int step) { return isInside(range, step); })) {
      continue;
    }
    Memory memory = network.emptyMemory();
    for (std::size_t start = 0; start < sequence.inputs.size(); start += chunkLength) {
      const int length = static_cast<int>(std::min<std::size_t>(chunkLength, sequence.inputs.size() - start));
      std::vector<std::vector<float>> chances;
      tape.restart(false);
      Run run;
      run.inputs = sequence.inputs.data() + start;
      run.starts = sequence.starts.data() + start;
      run.length = length;
      run.probabilities = &chances;
      network.run(tape, unused, run, memory);
      for (int i = 0; i < length; ++i) {
        const std::size_t at = start + static_cast<std::size_t>(i);
        if (isInside(range, sequence.nextSteps[at]) && (sequence.targets[at] != data.userMessage || data.userMessage == 0)) {
          addScore(score, std::vector<double>(chances[static_cast<std::size_t>(i)].begin(), chances[static_cast<std::size_t>(i)].end()), sequence.targets[at], data.userMessage, sequence.nextSteps[at]);
        }
      }
    }
  }
  return score;
}

Score scoreOfCounting(const TrainingData& data, StepRange range) {
  Score score;
  for (const auto& sequence : data.sequences) {
    for (std::size_t at = 0; at < sequence.inputs.size(); ++at) {
      if (isInside(range, sequence.nextSteps[at]) && (sequence.targets[at] != data.userMessage || data.userMessage == 0)) {
        std::vector<double> chances;
        for (const float start : sequence.starts[at]) {
          chances.push_back(std::exp(static_cast<double>(start)));
        }
        addScore(score, chances, sequence.targets[at], data.userMessage, sequence.nextSteps[at]);
      }
    }
  }
  return score;
}

Score scoreOfMostCommon(const TrainingData& data, StepRange range) {
  std::vector<std::pair<int, int>> targets;
  for (const auto& sequence : data.sequences) {
    for (std::size_t at = 0; at < sequence.inputs.size(); ++at) {
      if (sequence.nextSteps[at] >= 0) {
        targets.emplace_back(sequence.nextSteps[at], sequence.targets[at]);
      }
    }
  }
  std::sort(targets.begin(), targets.end());
  Score score;
  std::vector<double> counts(data.vocabulary.names.size(), 1e-3);
  for (const auto& [step, target] : targets) {
    if (isInside(range, step) && (target != data.userMessage || data.userMessage == 0)) {
      addScore(score, counts, target, data.userMessage, step);
    }
    counts[static_cast<std::size_t>(target)] += target == 0 ? 0 : 1;
  }
  return score;
}

std::vector<double> nextProbabilitiesByCounting(const TrainingData& data, int sequence) {
  std::vector<double> chances;
  for (const float start : data.sequences[static_cast<std::size_t>(sequence)].starts.back()) {
    chances.push_back(std::exp(static_cast<double>(start)));
  }
  return chances;
}

std::vector<double> nextProbabilities(const Network& network, const TrainingData& data, int sequence) {
  const Sequence& steps = data.sequences[static_cast<std::size_t>(sequence)];
  Tape tape(network.tapeSize(chunkLength));
  std::vector<float> unused(network.parameterCount());
  Memory memory = network.emptyMemory();
  std::vector<std::vector<float>> chances;
  for (std::size_t start = 0; start < steps.inputs.size(); start += chunkLength) {
    chances.clear();
    tape.restart(false);
    Run run;
    run.inputs = steps.inputs.data() + start;
    run.starts = steps.starts.data() + start;
    run.length = static_cast<int>(std::min<std::size_t>(chunkLength, steps.inputs.size() - start));
    run.probabilities = &chances;
    network.run(tape, unused, run, memory);
  }
  return {chances.back().begin(), chances.back().end()};
}

Network train(const TrainingData& data, const TrainParams& params) {
  Network network(params.size, data.vocabulary, params.startsFromCounts, params.seed);
  std::vector<Position> positions;
  std::vector<std::vector<int>> targets;
  for (std::size_t sequence = 0; sequence < data.sequences.size(); ++sequence) {
    targets.push_back(data.sequences[sequence].targets);
    for (std::size_t step = 0; step < targets.back().size(); ++step) {
      if (targets.back()[step] > 0 && isInside(params.learned, data.sequences[sequence].nextSteps[step])) {
        positions.push_back({static_cast<int>(sequence), static_cast<int>(step)});
      } else {
        targets.back()[step] = -1;
      }
    }
  }
  if (positions.empty()) {
    return network;
  }

  std::vector<std::unique_ptr<Tape>> tapes;
  std::vector<std::vector<float>> gradients(batchSize, std::vector<float>(network.parameterCount()));
  std::vector<std::mt19937> randoms;
  for (int i = 0; i < batchSize; ++i) {
    tapes.push_back(std::make_unique<Tape>(network.tapeSize(chunkLength)));
    randoms.emplace_back(params.seed * 1000 + static_cast<std::uint32_t>(i));
  }
  const unsigned threads = std::clamp(params.threads, 1U, static_cast<unsigned>(batchSize));
  std::mt19937 random(params.seed);
  Optimizer optimizer(network.parameterCount());
  std::vector<float> best = network.weights();
  double lowest = std::numeric_limits<double>::infinity();
  int checksWithoutProgress = 0;
  const auto start = std::chrono::steady_clock::now();

  for (int check = 0; check < maxChecks && checksWithoutProgress < patience; ++check) {
    for (int step = 0; step < stepsPerCheck; ++step) {
      if (std::chrono::steady_clock::now() - start > params.budget || (params.keepGoing && !params.keepGoing())) {
        network.weights() = best;
        return network;
      }
      std::vector<Position> batch;
      for (int i = 0; i < batchSize; ++i) {
        batch.push_back(positions[random() % positions.size()]);
      }
      std::vector<std::exception_ptr> problems(threads);
      std::vector<std::thread> workers;
      const auto work = [&](unsigned worker) {
        try {
          for (std::size_t i = worker; i < batch.size(); i += threads) {
            const Sequence& sequence = data.sequences[static_cast<std::size_t>(batch[i].sequence)];
            const int first = std::max(0, batch[i].step - static_cast<int>(randoms[i]() % chunkLength));
            std::fill(gradients[i].begin(), gradients[i].end(), 0.0F);
            tapes[i]->restart(true);
            Memory memory = network.emptyMemory();
            Run run;
            run.inputs = sequence.inputs.data() + first;
            run.targets = targets[static_cast<std::size_t>(batch[i].sequence)].data() + first;
            run.starts = sequence.starts.data() + first;
            run.length = std::min(chunkLength, static_cast<int>(sequence.inputs.size()) - first);
            run.forgetShare = forgetShare;
            run.random = &randoms[i];
            network.run(*tapes[i], gradients[i], run, memory);
            tapes[i]->backward();
          }
        } catch (...) {
          problems[worker] = std::current_exception();
        }
      };
      for (unsigned worker = 1; worker < threads; ++worker) {
        workers.emplace_back(work, worker);
      }
      work(0);
      for (auto& worker : workers) {
        worker.join();
      }
      for (const auto& problem : problems) {
        if (problem) {
          std::rethrow_exception(problem);
        }
      }
      auto& total = gradients.front();
      for (std::size_t i = 1; i < gradients.size(); ++i) {
        for (std::size_t k = 0; k < total.size(); ++k) {
          total[k] += gradients[i][k];
        }
      }
      for (float& gradient : total) {
        gradient /= batchSize;
      }
      optimizer.update(network, total);
    }

    const Score score = scoreOf(network, data, params.checked);
    const double surprise = score.calls == 0 ? 0 : score.surprise / score.calls;
    if (std::isfinite(surprise) && surprise < lowest - 1e-3) {
      lowest = surprise;
      best = network.weights();
      checksWithoutProgress = 0;
    } else {
      ++checksWithoutProgress;
    }
  }
  network.weights() = best;
  return network;
}

}
