#include <algorithm>
#include <cmath>
#include <map>
#include <random>
#include <set>

#include "clustering/hdbscan.hpp"
#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int minTasks = 50;
constexpr int minTasksPerGroup = 10;
constexpr std::size_t minCallsPerTask = 2;
constexpr std::size_t maxTasks = 2000;
constexpr int dimensions = 8;
constexpr int stabilityChecks = 4;
constexpr double stabilityShare = 0.8;
constexpr double minStability = 0.6;
constexpr double minOverlap = 0.3;
constexpr std::size_t wordsPerName = 4;
constexpr std::size_t shownGoals = 3;

std::vector<std::string> wordsOf(const std::string& text) {
  static const std::set<std::string> ignored{"the", "and", "for", "with", "that", "this", "from", "into", "how", "what", "was", "are", "all", "its", "has", "have", "not", "any", "can", "see", "check", "find", "make", "use", "whether", "where", "which", "before", "after", "tools", "claude"};
  std::vector<std::string> words;
  std::string word;
  for (const char character : text + " ") {
    const bool isLetter = (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (static_cast<unsigned char>(character) >= 0x80);
    if (isLetter) {
      word += character;
      continue;
    }
    word = utils::lower(word);
    if (word.size() >= 3 && ignored.count(word) == 0) {
      words.push_back(word);
    }
    word.clear();
  }
  return words;
}

std::vector<int> group(const std::vector<std::vector<float>>& points) {
  return clustering::hdbscan(clustering::reduceDimensions(points, dimensions), {std::max(minTasksPerGroup, static_cast<int>(points.size()) / 40), 5});
}

double stabilityOf(const std::vector<std::vector<float>>& points, const std::vector<int>& labels) {
  std::mt19937 random(1);
  double total = 0;
  for (int check = 0; check < stabilityChecks; ++check) {
    std::vector<std::vector<float>> some;
    std::vector<int> before;
    for (std::size_t i = 0; i < points.size(); ++i) {
      if (std::uniform_real_distribution<double>(0, 1)(random) < stabilityShare) {
        some.push_back(points[i]);
        before.push_back(labels[i]);
      }
    }
    const auto after = group(some);
    std::vector<int> left, right;
    for (std::size_t i = 0; i < after.size(); ++i) {
      if (before[i] != clustering::noGroup && after[i] != clustering::noGroup) {
        left.push_back(before[i]);
        right.push_back(after[i]);
      }
    }
    const auto grouped = std::count_if(before.begin(), before.end(), [](int label) { return label != clustering::noGroup; });
    total += grouped == 0 ? 0 : clustering::agreement(left, right) * static_cast<double>(left.size()) / static_cast<double>(grouped);
  }
  return total / stabilityChecks;
}

}

repository::FeatureOutcome taskGrouping(Context& context) {
  std::vector<const dataset::Task*> tasks;
  for (const auto& task : context.data.tasks) {
    const bool hasGoal = std::any_of(task.calls.begin(), task.calls.end(), [&](int index) { return context.data.steps[static_cast<std::size_t>(index)].goal != dataset::unknown; });
    if (hasGoal && task.calls.size() >= minCallsPerTask) {
      tasks.push_back(&task);
    }
  }
  std::stable_sort(tasks.begin(), tasks.end(), [](const auto* a, const auto* b) { return a->startedAtUs < b->startedAtUs; });
  if (tasks.size() > maxTasks) {
    tasks.erase(tasks.begin(), tasks.end() - static_cast<std::ptrdiff_t>(maxTasks));
  }

  repository::FeatureOutcome outcome;
  outcome.state.feature = enums::Feature::taskGrouping;
  outcome.state.method = "bge and hdbscan";
  outcome.state.status = {{"tasks", tasks.size()}};
  const auto previous = context.previous(enums::Feature::taskGrouping);
  if (static_cast<int>(tasks.size()) < minTasks) {
    outcome.state.state = readiness::stateAfter(previous, false);
    outcome.state.needed = {{"tasks_missing", minTasks - static_cast<int>(tasks.size())}, {"remarks", "tasks count when they have a goal and at least 2 calls"}};
    return outcome;
  }

  std::unique_ptr<embedding::TextEmbedder> embedder;
  std::vector<std::vector<float>> points;
  for (const auto* task : tasks) {
    auto point = embeddingOf(context, embedder, context.data.textOf(*task));
    if (!point) {
      throw std::runtime_error("stopped while reading tasks");
    }
    points.push_back(std::move(*point));
  }
  embedder.reset();

  const auto labels = group(points);
  const int groups = 1 + *std::max_element(labels.begin(), labels.end());
  const double stability = groups < 2 ? 0 : stabilityOf(points, labels);
  const bool isReady = groups >= 2 && (stability >= minStability || (previous == enums::State::ready && stability >= minStability - 0.1));
  outcome.state.state = readiness::stateAfter(previous, isReady);
  outcome.state.status["groups"] = groups;
  outcome.state.status["stability"] = stability;
  if (!isReady) {
    outcome.state.needed = {{"groups_needed", 2}, {"stability_needed", minStability}, {"remarks", "the groups must stay the same when a part of the tasks is left out"}};
    return outcome;
  }

  std::map<std::string, std::int64_t> oldGroupOf;
  for (const auto& member : context.repository.groupMembers()) {
    oldGroupOf[member.taskKey] = member.groupID;
  }
  std::map<std::int64_t, std::string> oldNames;
  for (const auto& old : context.repository.taskGroups()) {
    oldNames[old.id] = old.name;
  }
  std::vector<int> sizes(static_cast<std::size_t>(groups));
  std::map<std::int64_t, int> oldSizes;
  std::map<std::pair<int, std::int64_t>, int> shared;
  for (std::size_t i = 0; i < tasks.size(); ++i) {
    const auto old = oldGroupOf.find(tasks[i]->key);
    if (old != oldGroupOf.end()) {
      ++oldSizes[old->second];
    }
    if (labels[i] != clustering::noGroup) {
      ++sizes[static_cast<std::size_t>(labels[i])];
      if (old != oldGroupOf.end()) {
        ++shared[{labels[i], old->second}];
      }
    }
  }
  std::vector<std::tuple<double, int, std::int64_t>> matches;
  for (const auto& [key, count] : shared) {
    const double overlap = static_cast<double>(count) / (sizes[static_cast<std::size_t>(key.first)] + oldSizes[key.second] - count);
    if (overlap >= minOverlap) {
      matches.emplace_back(-overlap, key.first, key.second);
    }
  }
  std::sort(matches.begin(), matches.end());
  std::vector<std::int64_t> ids(static_cast<std::size_t>(groups));
  std::set<std::int64_t> usedOld;
  for (const auto& [overlap, label, old] : matches) {
    if (ids[static_cast<std::size_t>(label)] == 0 && usedOld.insert(old).second) {
      ids[static_cast<std::size_t>(label)] = old;
    }
  }
  std::int64_t lastID = context.repository.number("last_group_id");
  for (auto& id : ids) {
    if (id == 0) {
      id = ++lastID;
    }
  }

  std::map<std::string, int> tasksWithWord;
  std::vector<std::map<std::string, int>> groupWords(static_cast<std::size_t>(groups));
  for (std::size_t i = 0; i < tasks.size(); ++i) {
    std::set<std::string> words;
    for (const int index : tasks[i]->calls) {
      const auto& step = context.data.steps[static_cast<std::size_t>(index)];
      words.insert(context.data.names.at(step.name));
      for (const auto& word : wordsOf(context.data.goals.at(step.goal))) {
        words.insert(word);
      }
    }
    for (const auto& word : words) {
      ++tasksWithWord[word];
      if (labels[i] != clustering::noGroup) {
        ++groupWords[static_cast<std::size_t>(labels[i])][word];
      }
    }
  }
  std::vector<repository::TaskGroup> saved;
  for (int label = 0; label < groups; ++label) {
    const std::int64_t id = ids[static_cast<std::size_t>(label)];
    std::string name = oldNames.count(id) > 0 ? oldNames[id] : "";
    if (name.empty()) {
      std::vector<std::pair<double, std::string>> best;
      for (const auto& [word, count] : groupWords[static_cast<std::size_t>(label)]) {
        const double inside = static_cast<double>(count) / sizes[static_cast<std::size_t>(label)];
        const double outside = (tasksWithWord[word] - count + 0.5) / (static_cast<double>(tasks.size()) - sizes[static_cast<std::size_t>(label)] + 1);
        best.emplace_back(-inside * std::log(std::max(inside / outside, 1e-6)), word);
      }
      std::sort(best.begin(), best.end());
      for (std::size_t i = 0; i < std::min(best.size(), wordsPerName) && best[i].first < 0; ++i) {
        name += (i == 0 ? "" : ", ") + best[i].second;
      }
      if (name.empty()) {
        name = "group " + std::to_string(id);
      }
    }
    saved.push_back({id, name});
  }
  std::vector<repository::GroupMember> members;
  for (std::size_t i = 0; i < tasks.size(); ++i) {
    if (labels[i] != clustering::noGroup) {
      members.push_back({tasks[i]->key, ids[static_cast<std::size_t>(labels[i])]});
    }
  }
  context.repository.saveNumber("last_group_id", lastID);
  context.repository.saveGroups(saved, members);

  for (int project = 1; project < context.data.projects.size(); ++project) {
    utils::Json shown = utils::Json::array();
    for (int label = 0; label < groups; ++label) {
      int count = 0, calls = 0, failed = 0;
      std::vector<std::string> goals;
      for (std::size_t i = tasks.size(); i-- > 0;) {
        if (labels[i] != label || tasks[i]->project != project) {
          continue;
        }
        ++count;
        std::string goal;
        for (const int index : tasks[i]->calls) {
          const auto& step = context.data.steps[static_cast<std::size_t>(index)];
          ++calls;
          failed += step.hasFailed();
          goal = goal.empty() ? context.data.goals.at(step.goal) : goal;
        }
        if (goals.size() < shownGoals && !goal.empty()) {
          goals.push_back(goal);
        }
      }
      if (count > 0) {
        const auto& saveGroup = saved[static_cast<std::size_t>(label)];
        shown.push_back({{"id", saveGroup.id}, {"name", saveGroup.name}, {"tasks", count}, {"calls", calls}, {"failed", failed}, {"latest_goals", goals}, {"explanation", std::to_string(count) + " tasks in this project are of the kind \"" + saveGroup.name + "\"; " + utils::percent(static_cast<double>(failed) / calls) + " of their calls failed."}});
      }
    }
    std::stable_sort(shown.begin(), shown.end(), [](const utils::Json& a, const utils::Json& b) { return a.at("tasks").get<int>() > b.at("tasks").get<int>(); });
    outcome.results.push_back({context.data.projects.at(project), "", {{"groups", std::move(shown)}}});
  }
  return outcome;
}

}
