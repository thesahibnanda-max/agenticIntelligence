#include <algorithm>
#include <cmath>
#include <map>
#include <optional>
#include <unordered_map>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "trees/boosted_trees.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int minCallsPerCommand = 20;
constexpr int minBadCalls = 60;
constexpr int minLabelledCalls = 500;
constexpr int minNewCalls = 200;
constexpr std::size_t shownRates = 10;
constexpr double minCandidateChance = 0.1;
constexpr double priorCalls = 10;
constexpr std::uint64_t highestCategory = 30000;
constexpr const char* categoryColumns = "0,1,2,3,4,5";

struct Kind {
  enums::Feature feature;
  std::string model;
  std::string bad;
  std::string sentence;
  bool (*isLabelled)(const dataset::Step&);
  bool (*isBad)(const dataset::Step&);
};

struct Rate {
  double calls = 0;
  double bad = 0;
};

struct Example {
  int step = 0;
  double rate = 0;
  bool isBad = false;
  std::vector<float> row;
};

float codeOf(const dataset::Names& names, int id) {
  return id == dataset::unknown ? 0.0F : static_cast<float>(1 + utils::hashOf(names.at(id)) % highestCategory);
}

class Walker {
 public:
  Walker(const dataset::Dataset& data, const Kind& kind) : data_(data), kind_(kind), histories_(data.sequences.size()) {
    for (const auto& outcome : data.oldOutcomes) {
      const bool isWaste = kind.feature == enums::Feature::waste;
      Rate& rate = rates_[data.names.find(outcome.name)];
      rate.calls += static_cast<double>(isWaste ? outcome.scored : outcome.calls);
      rate.bad += static_cast<double>(isWaste ? outcome.wasted : outcome.failed);
      total_.calls += static_cast<double>(isWaste ? outcome.scored : outcome.calls);
      total_.bad += static_cast<double>(isWaste ? outcome.wasted : outcome.failed);
    }
  }

  double rateOf(int name) const {
    const double overall = (total_.bad + 1) / (total_.calls + 20);
    const auto rate = rates_.find(name);
    return rate == rates_.end() ? overall : (rate->second.bad + priorCalls * overall) / (rate->second.calls + priorCalls);
  }

  std::vector<float> rowFor(int name, int type, int sequence) const {
    const History& history = histories_[static_cast<std::size_t>(sequence)];
    const auto known = [](const std::unordered_map<int, int>& counts, int key) {
      const auto count = counts.find(key);
      return count == counts.end() ? 0 : count->second;
    };
    const auto recentFailures = std::count(history.recent.begin(), history.recent.end(), true);
    return {codeOf(data_.names, name), codeOf(data_.names, history.previous), codeOf(data_.names, history.beforePrevious), codeOf(data_.types, type), codeOf(data_.projects, history.project), codeOf(data_.models, history.model),
            static_cast<float>(rateOf(name)), static_cast<float>(recentFailures), static_cast<float>(history.failuresInARow), static_cast<float>(known(history.failuresByName, name)), static_cast<float>(known(history.callsByName, name)),
            static_cast<float>(history.sinceMessage), static_cast<float>(history.calls), static_cast<float>(history.previousOutcome), static_cast<float>(std::log1p(static_cast<double>(std::max<std::int64_t>(history.previousTimeMs, 0))))};
  }

  void add(const dataset::Step& step) {
    History& history = histories_[static_cast<std::size_t>(step.sequence)];
    if (!step.isCall || step.task != history.task) {
      for (const auto& [name, isBad] : history.waiting) {
        learn(name, isBad);
      }
      history.waiting.clear();
      history.task = step.task;
    }
    if (!step.isCall) {
      history.sinceMessage = 0;
      return;
    }
    if (kind_.isLabelled(step)) {
      if (kind_.feature == enums::Feature::waste) {
        history.waiting.emplace_back(step.name, kind_.isBad(step));
      } else {
        learn(step.name, kind_.isBad(step));
      }
    }
    history.beforePrevious = history.previous;
    history.previous = step.name;
    history.previousOutcome = step.outcome;
    history.previousTimeMs = step.timeTakenMs;
    history.project = step.project;
    history.model = step.model;
    history.failuresInARow = step.hasFailed() ? history.failuresInARow + 1 : 0;
    history.failuresByName[step.name] += step.hasFailed();
    ++history.callsByName[step.name];
    ++history.sinceMessage;
    ++history.calls;
    history.recent.push_back(step.hasFailed());
    if (history.recent.size() > 5) {
      history.recent.erase(history.recent.begin());
    }
  }

 private:
  struct History {
    int previous = 0, beforePrevious = 0, project = 0, model = 0, task = -1;
    int failuresInARow = 0, sinceMessage = 0, calls = 0, previousOutcome = -1;
    std::int64_t previousTimeMs = -1;
    std::unordered_map<int, int> failuresByName, callsByName;
    std::vector<bool> recent;
    std::vector<std::pair<int, bool>> waiting;
  };

  void learn(int name, bool isBad) {
    Rate& rate = rates_[name];
    ++rate.calls;
    ++total_.calls;
    rate.bad += isBad;
    total_.bad += isBad;
  }

  const dataset::Dataset& data_;
  const Kind& kind_;
  std::unordered_map<int, Rate> rates_;
  Rate total_;
  std::vector<History> histories_;
};

struct Warnings {
  int given = 0;
  int right = 0;

  bool areGood() const { return given >= readiness::minWarnings && right >= readiness::minRightWarnings * given; }
};

trees::Table tableOf(const std::vector<Example>& examples, int start, int end) {
  trees::Table table;
  for (const auto& example : examples) {
    if (example.step >= start && example.step < end) {
      table.add(example.row, example.isBad);
    }
  }
  return table;
}

bool canTrain(const trees::Table& table) {
  const auto bad = std::count(table.labels.begin(), table.labels.end(), 1.0F);
  return table.rows() >= minLabelledCalls && bad >= minBadCalls && table.rows() - bad >= minBadCalls;
}

void trainTrees(Context& context, const Kind& kind, const std::vector<Example>& examples) {
  const auto latest = context.models.latest(kind.model);
  const auto count = static_cast<std::int64_t>(examples.size());
  if (latest && count - latest->trainedSteps < std::max<std::int64_t>(minNewCalls, latest->trainedSteps / 10)) {
    return;
  }
  const int end = static_cast<int>(context.data.steps.size());
  const auto everything = tableOf(examples, 0, end);
  if (!canTrain(everything)) {
    return;
  }
  Warnings warnings;
  for (const auto& window : readiness::lastWindows(context.data)) {
    const auto table = tableOf(examples, 0, window.start);
    if (!canTrain(table)) {
      continue;
    }
    const auto model = trees::BoostedTrees::train(table, categoryColumns, context.threads);
    for (const auto& example : examples) {
      if (example.step >= window.start && example.step < window.end && model.chanceOf(example.row) >= readiness::minRightWarnings) {
        ++warnings.given;
        warnings.right += example.isBad;
      }
    }
    if (!context.keepGoing()) {
      return;
    }
  }
  const auto model = trees::BoostedTrees::train(everything, categoryColumns, context.threads);
  context.models.save({kind.model, model.save(), count, {{"warnings", warnings.given}, {"right", warnings.right}}});
}

repository::FeatureOutcome riskOf(Context& context, const Kind& kind) {
  Walker walker(context.data, kind);
  std::vector<Example> examples;
  std::unordered_map<int, int> typeOf;
  std::map<std::pair<int, int>, Rate> byProject;
  for (int i = 0; i < static_cast<int>(context.data.steps.size()); ++i) {
    const auto& step = context.data.steps[static_cast<std::size_t>(i)];
    if (step.isCall) {
      typeOf[step.name] = step.type;
      if (kind.isLabelled(step)) {
        const bool isBad = kind.isBad(step);
        examples.push_back({i, walker.rateOf(step.name), isBad, walker.rowFor(step.name, step.type, step.sequence)});
        Rate& rate = byProject[{step.project, step.name}];
        ++rate.calls;
        rate.bad += isBad;
      }
    }
    walker.add(step);
  }
  for (const auto& old : context.data.oldOutcomes) {
    Rate& rate = byProject[{context.data.projects.find(old.projectID), context.data.names.find(old.name)}];
    rate.calls += static_cast<double>(kind.feature == enums::Feature::waste ? old.scored : old.calls);
    rate.bad += static_cast<double>(kind.feature == enums::Feature::waste ? old.wasted : old.failed);
  }
  if (context.mayTrain) {
    trainTrees(context, kind, examples);
  }

  Warnings byRate;
  const auto windows = readiness::lastWindows(context.data);
  for (const auto& example : examples) {
    if (!windows.empty() && example.step >= windows.front().start && example.rate >= readiness::minRightWarnings) {
      ++byRate.given;
      byRate.right += example.isBad;
    }
  }
  std::optional<trees::BoostedTrees> model;
  Warnings byTrees;
  if (const auto latest = context.models.latest(kind.model)) {
    byTrees = {latest->checks.value("warnings", 0), latest->checks.value("right", 0)};
    if (byTrees.areGood() && byTrees.right >= byRate.right) {
      context.models.open(kind.model, [&](const std::string& content) { model.emplace(trees::BoostedTrees::load(content)); });
    }
  }
  const bool canWarn = model.has_value() || byRate.areGood();
  const Warnings& used = model ? byTrees : byRate;

  std::map<int, std::vector<std::pair<int, Rate>>> known;
  double mostCalls = 0;
  for (const auto& [key, rate] : byProject) {
    mostCalls = std::max(mostCalls, rate.calls);
    if (rate.calls >= minCallsPerCommand) {
      known[key.first].emplace_back(key.second, rate);
    }
  }
  const auto bad = std::count_if(examples.begin(), examples.end(), [](const Example& example) { return example.isBad; });
  repository::FeatureOutcome outcome;
  outcome.state.feature = kind.feature;
  outcome.state.state = readiness::stateAfter(context.previous(kind.feature), !known.empty());
  outcome.state.method = model ? "lightgbm" : "counting";
  outcome.state.status = {{"calls", examples.size()}, {kind.bad + "_calls", bad}, {"warnings", {{"state", canWarn ? "ready" : "learning"}, {"checked", used.given}, {"right", used.right}}}};
  if (!canWarn) {
    outcome.state.status["warnings"]["needed"] = {{"warnings_to_check", readiness::minWarnings}, {"share_that_must_be_right", readiness::minRightWarnings}, {kind.bad + "_calls_missing_for_lightgbm", std::max<std::int64_t>(0, minBadCalls - bad)}};
  }
  if (known.empty()) {
    outcome.state.needed = {{"calls_of_one_command", minCallsPerCommand}, {"most_so_far", mostCalls}, {"remarks", kind.feature == enums::Feature::waste ? "one command must be used and scored more often" : "one command must be used more often"}};
  }

  std::map<int, utils::Json> ratesByProject;
  for (auto& [project, rates] : known) {
    std::stable_sort(rates.begin(), rates.end(), [](const auto& a, const auto& b) { return a.second.bad / a.second.calls > b.second.bad / b.second.calls; });
    utils::Json shown = utils::Json::array();
    for (const auto& [name, rate] : rates) {
      if (shown.size() < shownRates && rate.bad > 0) {
        const std::string& call = context.data.names.at(name);
        shown.push_back({{"call", call}, {"calls", rate.calls}, {kind.bad, rate.bad}, {"share", rate.bad / rate.calls}, {"explanation", "\"" + call + "\" " + kind.sentence + " in " + std::to_string(static_cast<long>(rate.bad)) + " of " + std::to_string(static_cast<long>(rate.calls)) + " calls (" + utils::percent(rate.bad / rate.calls) + ")."}});
      }
    }
    ratesByProject[project] = std::move(shown);
  }
  for (const auto& served : context.sessions) {
    utils::Json warnings = utils::Json::array();
    const auto candidates = context.candidates.find(served.session);
    if (canWarn && candidates != context.candidates.end()) {
      for (const auto& candidate : candidates->second) {
        if (candidate.chance < minCandidateChance) {
          continue;
        }
        const double chance = model ? model->chanceOf(walker.rowFor(candidate.name, typeOf[candidate.name], served.sequence)) : walker.rateOf(candidate.name);
        if (chance >= readiness::minRightWarnings) {
          const std::string& call = context.data.names.at(candidate.name);
          warnings.push_back({{"call", call}, {"probability", chance}, {"explanation", "If the next call is \"" + call + "\", it probably " + (kind.feature == enums::Feature::waste ? "helps little" : "fails") + " (" + utils::percent(chance) + ")."}});
        }
      }
    }
    const auto rates = ratesByProject.find(served.project);
    addForSession(outcome, context, served, {{"commands", rates == ratesByProject.end() ? utils::Json::array() : rates->second}, {"warnings", warnings}});
  }
  return outcome;
}

}

repository::FeatureOutcome failure(Context& context) {
  static const Kind kind{enums::Feature::failure, "failure", "failed", "failed", [](const dataset::Step& step) { return step.outcome >= 0; }, [](const dataset::Step& step) { return step.hasFailed(); }};
  return riskOf(context, kind);
}

repository::FeatureOutcome waste(Context& context) {
  static const Kind kind{enums::Feature::waste, "waste", "wasted", "helped little", [](const dataset::Step& step) { return step.isScored(); }, [](const dataset::Step& step) { return step.isWasted(); }};
  return riskOf(context, kind);
}

}
