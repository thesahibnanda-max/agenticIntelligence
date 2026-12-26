#include <doctest.h>

#include <cmath>
#include <random>

#include "clustering/hdbscan.hpp"
#include "embedding/text_embedder.hpp"
#include "files/files.hpp"
#include "helpers.hpp"
#include "rwkv/trainer.hpp"
#include "trees/boosted_trees.hpp"
#include "trees/isolation_forest.hpp"

using namespace intelligence;

namespace {

rwkv::Vocabulary smallVocabulary(int names) {
  rwkv::Vocabulary vocabulary;
  for (int i = 0; i < names; ++i) {
    vocabulary.names.push_back("name" + std::to_string(i));
  }
  vocabulary.models = {"", "one", "two"};
  return vocabulary;
}

}

TEST_CASE("network gradients agree with a slow calculation") {
  rwkv::Network network({64, 2}, smallVocabulary(20), true, 5);
  std::mt19937 random(1);
  std::normal_distribution<float> normal;
  for (float& weight : network.weights()) {
    weight += normal(random) * 0.05F;
  }
  std::vector<rwkv::Input> inputs;
  std::vector<int> targets;
  std::vector<std::vector<float>> starts;
  for (int i = 0; i < 12; ++i) {
    inputs.push_back({static_cast<int>(random() % 20), static_cast<int>(random() % 3), static_cast<int>(random() % 7), static_cast<int>(random() % 3)});
    targets.push_back(i % 5 == 4 ? -1 : static_cast<int>(random() % 20));
    starts.emplace_back();
    for (int k = 0; k < 20; ++k) {
      starts.back().push_back(normal(random));
    }
  }
  rwkv::Tape tape(network.tapeSize(12));
  rwkv::Run run;
  run.inputs = inputs.data();
  run.targets = targets.data();
  run.starts = starts.data();
  run.length = 12;
  std::vector<float> gradients(network.parameterCount());
  std::vector<float> unused(network.parameterCount());
  auto memory = network.emptyMemory();
  tape.restart(true);
  network.run(tape, gradients, run, memory);
  tape.backward();
  const auto lossAt = [&](std::size_t index, float value) {
    const float before = network.weights()[index];
    network.weights()[index] = value;
    auto fresh = network.emptyMemory();
    tape.restart(false);
    const double loss = network.run(tape, unused, run, fresh);
    network.weights()[index] = before;
    return loss;
  };
  double both = 0, slow = 0, fast = 0;
  for (int i = 0; i < 300; ++i) {
    const std::size_t index = random() % network.parameterCount();
    const float weight = network.weights()[index];
    const double expected = (lossAt(index, weight + 3e-3F) - lossAt(index, weight - 3e-3F)) / 6e-3;
    CHECK(gradients[index] == doctest::Approx(expected).epsilon(0.05).scale(0.02));
    both += expected * gradients[index];
    slow += expected * expected;
    fast += static_cast<double>(gradients[index]) * gradients[index];
  }
  CHECK(both / std::sqrt(slow * fast) > 0.9999);
}

TEST_CASE("network is saved, loaded and refused when damaged") {
  const rwkv::Network network({32, 1}, smallVocabulary(8), false, 3);
  const std::string content = network.save();
  auto loaded = rwkv::Network::load(content);
  CHECK(loaded.save() == content);
  CHECK(loaded.vocabulary().names[3] == "name3");
  for (const std::size_t size : {std::size_t{0}, std::size_t{3}, std::size_t{20}, content.size() / 2, content.size() - 1}) {
    CHECK_THROWS(rwkv::Network::load(std::string_view(content).substr(0, size)));
  }
  std::mt19937 random(7);
  for (int i = 0; i < 300; ++i) {
    std::string damaged = content;
    damaged[random() % 200] = static_cast<char>(random());
    try {
      rwkv::Network::load(damaged);
    } catch (const std::exception&) {
    }
  }
}

TEST_CASE("network learns a pattern that counting cannot see") {
  std::mt19937 random(3);
  std::vector<repository::Step> steps;
  std::int64_t time = 0;
  for (int session = 0; session < 60; ++session) {
    int mode = static_cast<int>(random() % 2);
    const std::string id = "session" + std::to_string(session);
    steps.push_back(tests::callStep(mode == 0 ? "start a" : "start b", id, ++time));
    bool wasEdit = false;
    for (int i = 0; i < 60; ++i) {
      const std::string name = wasEdit ? (mode == 0 ? "test a" : "test b") : random() % 4 == 0 ? "edit" : "other" + std::to_string(random() % 5);
      wasEdit = name == "edit";
      steps.push_back(tests::callStep(name, id, ++time));
    }
  }
  const auto data = dataset::build(steps);
  const int count = static_cast<int>(data.steps.size());
  const int cut = count * 8 / 10;
  const auto prepared = rwkv::prepare(data, {{0, cut}, count, nullptr});
  rwkv::TrainParams params;
  params.startsFromCounts = true;
  params.learned = {0, cut * 85 / 100};
  params.checked = {cut * 85 / 100, cut};
  params.threads = 2;
  params.budget = std::chrono::seconds(60);
  const auto network = rwkv::train(prepared, params);
  const auto score = rwkv::scoreOf(network, prepared, {cut, count});
  const auto counting = rwkv::scoreOfCounting(prepared, {cut, count});
  CHECK(score.calls == counting.calls);
  CHECK(score.surprise < counting.surprise * 0.97);
  CHECK(score.firstRight > counting.firstRight);
}

TEST_CASE("training stops when asked") {
  std::vector<repository::Step> steps;
  for (int i = 0; i < 100; ++i) {
    steps.push_back(tests::callStep(i % 2 == 0 ? "a" : "b", "s", i));
  }
  const auto data = dataset::build(steps);
  const auto prepared = rwkv::prepare(data, {{0, 100}, 100, nullptr});
  rwkv::TrainParams params;
  params.learned = {0, 80};
  params.checked = {80, 100};
  int asked = 0;
  params.keepGoing = [&] { return ++asked < 3; };
  rwkv::train(prepared, params);
  CHECK(asked == 3);
}

TEST_CASE("boosted trees learn and survive saving") {
  std::mt19937 random(1);
  trees::Table table;
  for (int i = 0; i < 2000; ++i) {
    const auto name = static_cast<float>(random() % 12);
    const auto streak = static_cast<float>(random() % 6);
    table.add({name, streak, static_cast<float>(random() % 100)}, name == 3 && streak > 2);
  }
  const auto model = trees::BoostedTrees::train(table, "0", 1);
  const auto loaded = trees::BoostedTrees::load(model.save());
  CHECK(model.chanceOf({3, 5, 10}) > 0.7);
  CHECK(model.chanceOf({4, 5, 10}) < 0.1);
  CHECK(loaded.chanceOf({3, 5, 10}) == doctest::Approx(model.chanceOf({3, 5, 10})));
  CHECK_THROWS(trees::BoostedTrees::load("nonsense"));
}

TEST_CASE("isolation forest finds the strange row") {
  std::mt19937 random(1);
  std::normal_distribution<double> normal;
  std::vector<std::vector<double>> rows;
  for (int i = 0; i < 500; ++i) {
    rows.push_back({normal(random), normal(random), 1});
  }
  const trees::IsolationForest forest(rows, 1);
  CHECK(forest.strangenessOf({8, 8, 1}) > 0.7);
  CHECK(forest.strangenessOf({0, 0, 1}) < 0.5);
  CHECK_NOTHROW(trees::IsolationForest({{1, 1}, {1, 1}}, 1).strangenessOf({1, 1}));
}

TEST_CASE("groups are found and noise is left out") {
  std::mt19937 random(2);
  std::normal_distribution<float> normal;
  std::vector<std::vector<float>> points;
  std::vector<int> truth;
  for (int group = 0; group < 3; ++group) {
    for (int i = 0; i < 40; ++i) {
      points.push_back({static_cast<float>(group * 10) + normal(random) * 0.5F, normal(random) * 0.5F});
      truth.push_back(group);
    }
  }
  points.push_back({100, 100});
  truth.push_back(-1);
  const auto labels = clustering::hdbscan(points, {10, 5});
  CHECK(labels.back() == clustering::noGroup);
  CHECK(clustering::agreement(labels, truth) > 0.95);
  CHECK(clustering::hdbscan({}, {5, 5}).empty());
  const auto same = clustering::hdbscan(std::vector<std::vector<float>>(30, {1, 1}), {5, 5});
  CHECK(same.size() == 30);
  CHECK(clustering::agreement({0, 0, 1, 1}, {1, 1, 0, 0}) == doctest::Approx(1));
}

TEST_CASE("dimensions are reduced without losing the shape") {
  std::mt19937 random(2);
  std::normal_distribution<float> normal;
  std::vector<std::vector<float>> points;
  for (int i = 0; i < 100; ++i) {
    std::vector<float> point(50);
    for (float& value : point) {
      value = normal(random) * 0.01F;
    }
    point[7] += static_cast<float>(i);
    points.push_back(point);
  }
  const auto reduced = clustering::reduceDimensions(points, 3);
  CHECK(reduced.front().size() == 3);
  CHECK(std::abs(reduced.front()[0] - reduced.back()[0]) == doctest::Approx(99).epsilon(0.01));
}

TEST_CASE("language model puts similar texts close together") {
  const tests::TemporaryFolder folder;
  embedding::TextEmbedder embedder(files::unpack(folder.path(), "model.gguf", files::languageModel()), 1);
  const auto closeness = [](const std::vector<float>& a, const std::vector<float>& b) {
    double sum = 0;
    for (std::size_t i = 0; i < a.size(); ++i) {
      sum += static_cast<double>(a[i]) * b[i];
    }
    return sum;
  };
  const auto login = embedder.embed("fix the failing login test");
  CHECK(login.size() == 384);
  CHECK(closeness(login, embedder.embed("repair broken sign-in unit test")) > closeness(login, embedder.embed("write a poem about the sea")) + 0.2);
  CHECK(closeness(login, embedder.embed("fix the failing login test")) == doctest::Approx(1));
  std::string longText;
  for (int i = 0; i < 3000; ++i) {
    longText += "word ";
  }
  CHECK_NOTHROW(embedder.embed(longText));
  CHECK_NOTHROW(embedder.embed(""));
  CHECK_NOTHROW(embedder.embed("\xFF\xFE broken"));
}
