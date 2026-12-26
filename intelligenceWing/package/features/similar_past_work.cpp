#include <algorithm>
#include <cmath>
#include <map>
#include <set>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "utils/binary_utils.hpp"
#include "utils/text_utils.hpp"
#include "utils/time_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int minTasks = 5;
constexpr std::size_t maxTasks = 5000;
constexpr std::size_t shownTasks = 5;
constexpr double minCloseness = 0.6;
constexpr int minPairs = 50;
constexpr std::size_t maxPairsPerFile = 20;
constexpr double trustInEqualWeights = 30;
constexpr int minNewTasks = 50;
constexpr const char* layerName = "closeness";

struct Known {
  const dataset::Task* task = nullptr;
  std::string goal;
  std::vector<float> vector;
};

using Layer = std::vector<float>;

double closeness(const std::vector<float>& a, const std::vector<float>& b, const Layer& layer) {
  double both = 0, left = 0, right = 0;
  for (std::size_t i = 0; i < a.size(); ++i) {
    const double weight = layer.empty() ? 1 : layer[i];
    both += weight * a[i] * b[i];
    left += weight * a[i] * a[i];
    right += weight * b[i] * b[i];
  }
  return both / std::sqrt(std::max(left * right, 1e-12));
}

std::string goalOf(const dataset::Dataset& data, const dataset::Task& task) {
  std::string text;
  std::set<int> seen;
  for (const int index : task.calls) {
    const int goal = data.steps[static_cast<std::size_t>(index)].goal;
    if (goal != dataset::unknown && seen.size() < 3 && seen.insert(goal).second) {
      text += (text.empty() ? "" : ". ") + data.goals.at(goal);
    }
  }
  return text;
}

std::vector<std::pair<int, int>> relatedPairs(const dataset::Dataset& data, const std::vector<Known>& known) {
  std::map<std::uint64_t, std::vector<int>> byFile;
  for (int i = 0; i < static_cast<int>(known.size()); ++i) {
    std::set<std::uint64_t> files;
    for (const int index : known[static_cast<std::size_t>(i)].task->calls) {
      if (const auto file = data.steps[static_cast<std::size_t>(index)].changedFileHash; file != 0) {
        files.insert(file);
      }
    }
    for (const auto file : files) {
      byFile[file].push_back(i);
    }
  }
  std::set<std::pair<int, int>> pairs;
  for (const auto& [file, tasks] : byFile) {
    std::size_t added = 0;
    for (std::size_t later = tasks.size(); later-- > 1 && added < maxPairsPerFile; ++added) {
      if (known[static_cast<std::size_t>(tasks[later])].task->session != known[static_cast<std::size_t>(tasks[later - 1])].task->session) {
        pairs.insert({tasks[later - 1], tasks[later]});
      }
    }
  }
  return {pairs.begin(), pairs.end()};
}

Layer learnLayer(const std::vector<Known>& known, const std::vector<std::pair<int, int>>& pairs, std::size_t count) {
  const std::size_t width = known.front().vector.size();
  std::vector<double> inside(width), overall(width), mean(width);
  for (const auto& item : known) {
    for (std::size_t i = 0; i < width; ++i) {
      mean[i] += item.vector[i] / static_cast<double>(known.size());
    }
  }
  for (const auto& item : known) {
    for (std::size_t i = 0; i < width; ++i) {
      overall[i] += 2 * (item.vector[i] - mean[i]) * (item.vector[i] - mean[i]) / static_cast<double>(known.size());
    }
  }
  for (std::size_t pair = 0; pair < count; ++pair) {
    const auto& a = known[static_cast<std::size_t>(pairs[pair].first)].vector;
    const auto& b = known[static_cast<std::size_t>(pairs[pair].second)].vector;
    for (std::size_t i = 0; i < width; ++i) {
      inside[i] += (static_cast<double>(a[i]) - b[i]) * (static_cast<double>(a[i]) - b[i]);
    }
  }
  Layer layer;
  for (std::size_t i = 0; i < width; ++i) {
    const double related = (inside[i] + trustInEqualWeights * overall[i]) / (static_cast<double>(count) + trustInEqualWeights);
    layer.push_back(static_cast<float>(std::clamp(overall[i] / std::max(related, 1e-9), 0.25, 4.0)));
  }
  return layer;
}

double foundShare(const std::vector<Known>& known, const std::vector<std::pair<int, int>>& pairs, std::size_t start, std::size_t end, const Layer& layer) {
  int found = 0;
  for (std::size_t pair = start; pair < end; ++pair) {
    const auto [earlier, later] = pairs[pair];
    const double wanted = closeness(known[static_cast<std::size_t>(earlier)].vector, known[static_cast<std::size_t>(later)].vector, layer);
    int better = 0;
    for (int other = 0; other < later && better < static_cast<int>(shownTasks); ++other) {
      better += other != earlier && known[static_cast<std::size_t>(other)].task->session != known[static_cast<std::size_t>(later)].task->session && closeness(known[static_cast<std::size_t>(other)].vector, known[static_cast<std::size_t>(later)].vector, layer) > wanted;
    }
    found += better < static_cast<int>(shownTasks);
  }
  return end == start ? 0 : static_cast<double>(found) / static_cast<double>(end - start);
}

void trainLayer(Context& context, const std::vector<Known>& known) {
  const auto latest = context.models.latest(layerName);
  const auto count = static_cast<std::int64_t>(known.size());
  if (latest && count - latest->trainedSteps < std::max<std::int64_t>(minNewTasks, latest->trainedSteps / 10)) {
    return;
  }
  auto pairs = relatedPairs(context.data, known);
  if (static_cast<int>(pairs.size()) < minPairs) {
    return;
  }
  std::sort(pairs.begin(), pairs.end(), [](const auto& a, const auto& b) { return a.second < b.second; });
  int wins = 0;
  const std::size_t part = pairs.size() / 6;
  for (std::size_t check = 0; check < readiness::checkCount; ++check) {
    const std::size_t start = pairs.size() - (readiness::checkCount - check) * part;
    const Layer layer = learnLayer(known, pairs, start);
    wins += foundShare(known, pairs, start, start + part, layer) > foundShare(known, pairs, start, start + part, {});
  }
  utils::BinaryWriter writer;
  writer.write(learnLayer(known, pairs, pairs.size()));
  context.models.save({layerName, writer.take(), count, {{"wins", wins}, {"pairs", pairs.size()}}});
}

}

repository::FeatureOutcome similarPastWork(Context& context) {
  std::vector<Known> known;
  std::vector<const dataset::Task*> tasks;
  for (const auto& task : context.data.tasks) {
    tasks.push_back(&task);
  }
  std::stable_sort(tasks.begin(), tasks.end(), [](const auto* a, const auto* b) { return a->startedAtUs < b->startedAtUs; });
  for (const auto* task : tasks) {
    if (std::string goal = goalOf(context.data, *task); !goal.empty()) {
      known.push_back({task, std::move(goal), {}});
    }
  }
  if (known.size() > maxTasks) {
    known.erase(known.begin(), known.end() - static_cast<std::ptrdiff_t>(maxTasks));
  }

  repository::FeatureOutcome outcome;
  outcome.state.feature = enums::Feature::similarPastWork;
  outcome.state.method = "bge";
  outcome.state.status = {{"tasks", known.size()}};
  const bool isReady = static_cast<int>(known.size()) >= minTasks;
  outcome.state.state = readiness::stateAfter(context.previous(enums::Feature::similarPastWork), isReady);
  if (!isReady) {
    outcome.state.needed = {{"tasks_missing", minTasks - static_cast<int>(known.size())}, {"remarks", "tasks count when they have a goal"}};
    return outcome;
  }

  std::unique_ptr<embedding::TextEmbedder> embedder;
  for (auto& item : known) {
    auto vector = embeddingOf(context, embedder, item.goal);
    if (!vector) {
      throw std::runtime_error("stopped while reading tasks");
    }
    item.vector = std::move(*vector);
  }
  embedder.reset();

  if (context.mayTrain) {
    trainLayer(context, known);
  }
  Layer layer;
  if (const auto latest = context.models.latest(layerName); latest && latest->checks.value("wins", 0) == readiness::checkCount) {
    context.models.open(layerName, [&](const std::string& content) {
      Layer read = utils::BinaryReader(content).readValues<float>();
      if (read.size() != known.front().vector.size()) {
        throw std::runtime_error("layer has another size");
      }
      layer = std::move(read);
    });
    outcome.state.method = layer.empty() ? "bge" : "bge and learned layer";
  }

  std::map<int, int> latestTask;
  for (int i = 0; i < static_cast<int>(known.size()); ++i) {
    latestTask[known[static_cast<std::size_t>(i)].task->session] = i;
  }
  for (const auto& served : context.sessions) {
    const auto current = latestTask.find(served.session);
    if (current == latestTask.end()) {
      continue;
    }
    const Known& now = known[static_cast<std::size_t>(current->second)];
    std::vector<std::pair<double, int>> closest;
    for (int i = 0; i < current->second; ++i) {
      const Known& other = known[static_cast<std::size_t>(i)];
      if (other.task->session != now.task->session) {
        const double close = closeness(now.vector, other.vector, layer);
        if (close >= minCloseness) {
          closest.emplace_back(-close, -i);
        }
      }
    }
    const std::size_t count = std::min(closest.size(), shownTasks);
    std::partial_sort(closest.begin(), closest.begin() + static_cast<std::ptrdiff_t>(count), closest.end());
    utils::Json shown = utils::Json::array();
    for (std::size_t i = 0; i < count; ++i) {
      const Known& other = known[static_cast<std::size_t>(-closest[i].second)];
      const auto failed = std::count_if(other.task->calls.begin(), other.task->calls.end(), [&](int index) { return context.data.steps[static_cast<std::size_t>(index)].hasFailed(); });
      shown.push_back({{"goal", other.goal}, {"session_id", context.data.sessions.at(other.task->session)}, {"project_id", context.data.projects.at(other.task->project)}, {"model", context.data.models.at(other.task->model)}, {"started_at", utils::microsecondsToTimestamp(other.task->startedAtUs)}, {"calls", other.task->calls.size()}, {"failed", failed}, {"closeness", -closest[i].first},
                       {"explanation", "An earlier task had a similar goal: \"" + utils::shorten(other.goal, 120) + "\". It took " + std::to_string(other.task->calls.size()) + " calls and " + std::to_string(failed) + " failed."}});
    }
    addForSession(outcome, context, served, {{"goal", now.goal}, {"tasks", std::move(shown)}});
  }
  return outcome;
}

}
