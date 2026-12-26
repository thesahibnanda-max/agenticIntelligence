#include "rwkv/network.hpp"

#include <algorithm>
#include <cmath>
#include <stdexcept>

#include "utils/binary_utils.hpp"

namespace intelligence::rwkv {

namespace {

constexpr int headWidth = 32;
constexpr int smallWidth = 8;
constexpr int widening = 2;
constexpr float smallest = 1e-5F;
constexpr float smallestRead = 64e-5F;
constexpr std::uint32_t fileVersion = 1;
constexpr int maxWidth = 1024;
constexpr int maxBlocks = 16;
constexpr std::size_t maxNames = 100000;

}

template <typename Start>
int Network::addWeights(int count, bool isDecayed, Start start) {
  const int offset = static_cast<int>(weights_.size());
  for (int i = 0; i < count; ++i) {
    weights_.push_back(start(i));
  }
  isDecayed_.resize(weights_.size(), isDecayed ? 1.0F : 0.0F);
  return offset;
}

Network::Network(Size size, Vocabulary vocabulary, bool startsFromCounts, std::uint32_t seed) : size_(size), vocabulary_(std::move(vocabulary)), startsFromCounts_(startsFromCounts) {
  if (size.width < headWidth || size.width > maxWidth || size.width % headWidth != 0 || size.blocks < 1 || size.blocks > maxBlocks || vocabulary_.names.size() < 2 || vocabulary_.names.size() > maxNames || vocabulary_.models.empty() || vocabulary_.models.size() > maxNames) {
    throw std::invalid_argument("network size is not supported");
  }
  std::mt19937 random(seed);
  std::normal_distribution<float> normal;
  const auto around = [&](float spread) { return [&, spread](int) { return normal(random) * spread; }; };
  const auto constant = [](float value) { return [value](int) { return value; }; };
  const int width = size.width;
  const float unit = 1 / std::sqrt(static_cast<float>(width));

  names_ = addWeights(static_cast<int>(vocabulary_.names.size()) * width, true, around(0.3F * unit));
  results_ = addWeights(resultCodes * width, false, around(0.1F * unit));
  times_ = addWeights(timeCodes * width, false, around(0.1F * unit));
  models_ = addWeights(static_cast<int>(vocabulary_.models.size()) * width, false, around(0.1F * unit));
  inputGain_ = addWeights(width, false, constant(1));
  inputShift_ = addWeights(width, false, constant(0));
  for (int index = 0; index < size.blocks; ++index) {
    const float depth = 1 - static_cast<float>(index) / static_cast<float>(size.blocks);
    const auto share = [=](int i) { return 1 - std::pow((static_cast<float>(i) + 0.5F) / static_cast<float>(width), 0.5F * depth); };
    const auto slowToFast = [](int i) { return -5 + 6 * std::pow(static_cast<float>(i % headWidth) / static_cast<float>(headWidth - 1), 1.2F); };
    Block block{};
    block.firstGain = addWeights(width, false, constant(1));
    block.firstShift = addWeights(width, false, constant(0));
    block.secondGain = addWeights(width, false, constant(1));
    block.secondShift = addWeights(width, false, constant(0));
    block.questionMix = addWeights(width, false, share);
    block.keyMix = addWeights(width, false, share);
    block.valueMix = addWeights(width, false, share);
    block.fadeMix = addWeights(width, false, share);
    block.correctionMix = addWeights(width, false, share);
    block.question = addWeights(width * width, true, around(0.5F * unit));
    block.key = addWeights(width * width, true, around(0.5F * unit));
    block.value = addWeights(width * width, true, around(unit));
    block.output = addWeights(width * width, true, around(0.1F * unit));
    block.fadeBase = addWeights(width, false, slowToFast);
    block.fadeIn = addWeights(smallWidth * width, false, constant(0));
    block.fadeOut = addWeights(width * smallWidth, false, around(0.1F * unit));
    block.correctionBase = addWeights(width, false, constant(0));
    block.correctionIn = addWeights(smallWidth * width, false, constant(0));
    block.correctionOut = addWeights(width * smallWidth, false, around(0.1F * unit));
    block.readGain = addWeights(width, false, constant(1));
    block.readShift = addWeights(width, false, constant(0));
    block.channelMix = addWeights(width, false, share);
    block.widen = addWeights(widening * width * width, true, around(unit));
    block.narrow = addWeights(width * widening * width, true, around(0.1F * unit));
    blocks_.push_back(block);
  }
  outputGain_ = addWeights(width, false, constant(1));
  outputShift_ = addWeights(width, false, constant(0));
  nameShift_ = addWeights(static_cast<int>(vocabulary_.names.size()), false, constant(0));
}

std::string Network::save() const {
  utils::BinaryWriter writer;
  writer.write(fileVersion);
  writer.write(static_cast<std::int32_t>(size_.width));
  writer.write(static_cast<std::int32_t>(size_.blocks));
  writer.write(static_cast<std::uint8_t>(startsFromCounts_));
  for (const auto* names : {&vocabulary_.names, &vocabulary_.models}) {
    writer.write(static_cast<std::uint64_t>(names->size()));
    for (const auto& name : *names) {
      writer.write(std::string_view(name));
    }
  }
  writer.write(weights_);
  return writer.take();
}

Network Network::load(std::string_view content) {
  utils::BinaryReader reader(content);
  if (reader.read<std::uint32_t>() != fileVersion) {
    throw std::runtime_error("network file has an unknown version");
  }
  Size size;
  size.width = reader.read<std::int32_t>();
  size.blocks = reader.read<std::int32_t>();
  const bool startsFromCounts = reader.read<std::uint8_t>() != 0;
  Vocabulary vocabulary;
  for (auto* names : {&vocabulary.names, &vocabulary.models}) {
    const auto count = reader.read<std::uint64_t>();
    if (count > maxNames) {
      throw std::runtime_error("network file is damaged");
    }
    for (std::uint64_t i = 0; i < count; ++i) {
      names->push_back(reader.readText());
    }
  }
  Network network(size, std::move(vocabulary), startsFromCounts, 0);
  auto weights = reader.readValues<float>();
  if (weights.size() != network.weights_.size() || !std::all_of(weights.begin(), weights.end(), [](float weight) { return std::isfinite(weight); })) {
    throw std::runtime_error("network file is damaged");
  }
  network.weights_ = std::move(weights);
  return network;
}

Memory Network::emptyMemory() const {
  const auto count = static_cast<std::size_t>(size_.width * size_.blocks);
  return {std::vector<float>(count), std::vector<float>(count), std::vector<float>(count * headWidth)};
}

std::size_t Network::tapeSize(int length) const {
  const auto width = static_cast<std::size_t>(size_.width);
  const std::size_t perBlock = width * (headWidth + 60) + 200;
  const std::size_t perStep = static_cast<std::size_t>(size_.blocks) * perBlock + width * 20 + vocabulary_.names.size() * 4 + 200;
  return 2 * perStep * static_cast<std::size_t>(length + 1);
}

double Network::run(Tape& tape, std::vector<float>& gradients, const Run& run, Memory& memory) const {
  const int width = size_.width;
  const int nameCount = static_cast<int>(vocabulary_.names.size());
  const MemoryShape shape{width / headWidth, headWidth};
  const auto weights = [&](int offset, int count) { return Values{const_cast<float*>(weights_.data()) + offset, gradients.data() + offset, count}; };
  const auto forget = [&](Values values) { return run.random == nullptr ? values : tape.forgetSome(values, run.forgetShare, *run.random); };

  std::vector<Values> first, second, tables;
  for (std::size_t index = 0; index < blocks_.size(); ++index) {
    first.push_back(tape.make(width));
    second.push_back(tape.make(width));
    tables.push_back(tape.make(width * headWidth));
    std::copy_n(memory.previousFirst.data() + index * width, width, first.back().value);
    std::copy_n(memory.previousSecond.data() + index * width, width, second.back().value);
    std::copy_n(memory.table.data() + index * width * headWidth, width * headWidth, tables.back().value);
  }

  const int known = run.targets == nullptr ? 0 : static_cast<int>(std::count_if(run.targets, run.targets + run.length, [](int target) { return target >= 0; }));
  double loss = 0;
  for (int at = 0; at < run.length; ++at) {
    const Input& input = run.inputs[at];
    Values x = tape.add(weights(names_ + input.name * width, width), weights(results_ + input.result * width, width));
    x = tape.add(x, weights(times_ + input.time * width, width));
    x = tape.add(x, weights(models_ + input.model * width, width));
    x = forget(tape.normalize(x, weights(inputGain_, width), weights(inputShift_, width), 1, smallest));

    for (std::size_t index = 0; index < blocks_.size(); ++index) {
      const Block& block = blocks_[index];
      const Values now = tape.normalize(x, weights(block.firstGain, width), weights(block.firstShift, width), 1, smallest);
      const Values before = first[index];
      first[index] = now;
      const Values question = tape.multiply(weights(block.question, width * width), tape.mix(now, before, weights(block.questionMix, width)), width);
      const Values key = tape.multiply(weights(block.key, width * width), tape.mix(now, before, weights(block.keyMix, width)), width);
      const Values value = tape.multiply(weights(block.value, width * width), tape.mix(now, before, weights(block.valueMix, width)), width);
      const Values fadeSmall = tape.curve(tape.multiply(weights(block.fadeIn, smallWidth * width), tape.mix(now, before, weights(block.fadeMix, width)), smallWidth), Curve::tanh);
      const Values fade = tape.curve(tape.add(tape.multiply(weights(block.fadeOut, width * smallWidth), fadeSmall, width), weights(block.fadeBase, width)), Curve::fade);
      const Values correctionSmall = tape.multiply(weights(block.correctionIn, smallWidth * width), tape.mix(now, before, weights(block.correctionMix, width)), smallWidth);
      const Values strength = tape.curve(tape.add(tape.multiply(weights(block.correctionOut, width * smallWidth), correctionSmall, width), weights(block.correctionBase, width)), Curve::sigmoid);
      const Values unitKey = tape.unit(key, shape.heads);
      tables[index] = tape.updateMemory({tables[index], fade, tape.times(strength, unitKey), unitKey, value, key}, shape);
      const Values answer = tape.normalize(tape.readMemory(tables[index], question, shape), weights(block.readGain, width), weights(block.readShift, width), shape.heads, smallestRead);
      x = tape.add(x, forget(tape.multiply(weights(block.output, width * width), answer, width)));

      const Values thought = tape.normalize(x, weights(block.secondGain, width), weights(block.secondShift, width), 1, smallest);
      const Values thoughtBefore = second[index];
      second[index] = thought;
      const Values wide = tape.curve(tape.multiply(weights(block.widen, widening * width * width), tape.mix(thought, thoughtBefore, weights(block.channelMix, width)), widening * width), Curve::squaredPositive);
      x = tape.add(x, forget(tape.multiply(weights(block.narrow, width * widening * width), wide, width)));
    }

    const int target = run.targets == nullptr ? -1 : run.targets[at];
    if (target < 0 && run.probabilities == nullptr) {
      continue;
    }
    x = tape.normalize(x, weights(outputGain_, width), weights(outputShift_, width), 1, smallest);
    const Values scores = tape.add(tape.multiply(weights(names_, nameCount * width), x, nameCount), weights(nameShift_, nameCount));
    if (startsFromCounts_ && run.starts != nullptr && !run.starts[at].empty()) {
      for (int name = 0; name < nameCount; ++name) {
        scores.value[name] += run.starts[at][static_cast<std::size_t>(name)];
      }
    }
    const Values chances = tape.make(nameCount);
    const float highest = *std::max_element(scores.value, scores.value + nameCount);
    float total = 0;
    for (int name = 0; name < nameCount; ++name) {
      chances.value[name] = std::exp(scores.value[name] - highest);
      total += chances.value[name];
    }
    for (int name = 0; name < nameCount; ++name) {
      chances.value[name] /= total;
    }
    if (run.probabilities != nullptr) {
      run.probabilities->emplace_back(chances.value, chances.value + nameCount);
    }
    if (target >= 0) {
      loss -= std::log(std::max(static_cast<double>(chances.value[target]), 1e-12)) / known;
      const float scale = 1 / static_cast<float>(known);
      tape.onBackward([=] {
        for (int name = 0; name < nameCount; ++name) {
          scores.gradient[name] += scale * (chances.value[name] - (name == target ? 1.0F : 0.0F));
        }
      });
    }
  }

  for (std::size_t index = 0; index < blocks_.size(); ++index) {
    std::copy_n(first[index].value, width, memory.previousFirst.data() + index * width);
    std::copy_n(second[index].value, width, memory.previousSecond.data() + index * width);
    std::copy_n(tables[index].value, width * headWidth, memory.table.data() + index * width * headWidth);
  }
  return loss;
}

}
