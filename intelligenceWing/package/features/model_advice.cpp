#include "features/model_advice.hpp"

#include <algorithm>
#include <cmath>
#include <map>
#include <set>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int minTasksPerModel = 20;
constexpr int minTasksPerKind = 5;
constexpr double minConfidence = 0.95;
constexpr double smallestSpread = 1e-4;
constexpr double maxCallMinutes = 5;

struct Mean {
  int count = 0;
  double sum = 0;

  double value() const { return count == 0 ? 0 : sum / count; }
};

std::string kindOf(const dataset::Dataset& data, const dataset::Task& task) {
  bool hasWritten = false, hasWeb = false, hasCommand = false, hasRead = false;
  for (const int index : task.calls) {
    const auto& step = data.steps[static_cast<std::size_t>(index)];
    const std::string& type = data.types.at(step.type);
    hasWritten = hasWritten || ((type == "FILE_WRITE" || type == "DIRECTORY_WRITE") && !step.hasFailed());
    hasWeb = hasWeb || type == "WEB_CALL";
    hasCommand = hasCommand || type == "CLI_CALL";
    hasRead = hasRead || type == "FILE_READ" || type == "DIRECTORY_READ";
  }
  return hasWritten ? "changing files" : hasWeb ? "researching" : hasCommand ? "running commands" : hasRead ? "exploring" : "other work";
}

}

std::vector<Estimate> estimateModels(const std::vector<TaskValue>& values) {
  std::map<int, Mean> kinds;
  std::map<std::pair<int, int>, Mean> cells;
  for (const auto& item : values) {
    ++kinds[item.kind].count;
    kinds[item.kind].sum += item.value;
    ++cells[{item.kind, item.model}].count;
    cells[{item.kind, item.model}].sum += item.value;
  }
  double within = 0;
  int freedom = 0;
  for (const auto& item : values) {
    const double gap = item.value - cells[{item.kind, item.model}].value();
    within += gap * gap;
  }
  for (const auto& [key, cell] : cells) {
    freedom += cell.count - 1;
  }
  const double noise = std::max(freedom > 0 ? within / freedom : 0.0, smallestSpread);

  std::map<int, Mean> overall;
  for (const auto& item : values) {
    ++overall[item.model].count;
    overall[item.model].sum += item.value - kinds[item.kind].value();
  }
  const auto spreadOf = [&](const std::vector<std::pair<double, int>>& effects) {
    double sum = 0;
    for (const auto& [effect, count] : effects) {
      sum += effect * effect - noise / count;
    }
    return std::max(effects.empty() ? 0.0 : sum / static_cast<double>(effects.size()), smallestSpread);
  };
  std::vector<std::pair<double, int>> modelEffects;
  for (const auto& [model, mean] : overall) {
    modelEffects.emplace_back(mean.value(), mean.count);
  }
  const double modelSpread = spreadOf(modelEffects);
  std::map<int, std::pair<double, double>> modelEstimate;
  for (const auto& [model, mean] : overall) {
    const double precision = mean.count / noise + 1 / modelSpread;
    modelEstimate[model] = {mean.sum / noise / precision, 1 / precision};
  }
  std::vector<std::pair<double, int>> cellEffects;
  for (const auto& [key, cell] : cells) {
    cellEffects.emplace_back(cell.value() - kinds[key.first].value() - modelEstimate[key.second].first, cell.count);
  }
  const double cellSpread = spreadOf(cellEffects);

  std::vector<Estimate> estimates;
  for (const auto& [key, cell] : cells) {
    const auto [effect, uncertainty] = modelEstimate[key.second];
    const double priorPrecision = 1 / (cellSpread + uncertainty);
    const double precision = cell.count / noise + priorPrecision;
    const double seen = cell.value() - kinds[key.first].value();
    estimates.push_back({key.first, key.second, cell.count, kinds[key.first].value() + (seen * cell.count / noise + effect * priorPrecision) / precision, std::sqrt(1 / precision)});
  }
  return estimates;
}

double chanceThatLower(const Estimate& left, const Estimate& right) {
  const double error = std::sqrt(left.error * left.error + right.error * right.error);
  return 0.5 * std::erfc(-(right.value - left.value) / error / std::sqrt(2.0));
}

repository::FeatureOutcome modelAdvice(Context& context) {
  std::map<std::string, std::int64_t> groupOf;
  std::map<std::int64_t, std::string> groupNames;
  if (context.previous(enums::Feature::taskGrouping) == enums::State::ready) {
    for (const auto& member : context.repository.groupMembers()) {
      groupOf[member.taskKey] = member.groupID;
    }
    for (const auto& group : context.repository.taskGroups()) {
      groupNames[group.id] = group.name;
    }
  }

  dataset::Names kinds;
  std::vector<TaskValue> problems, times;
  std::map<int, int> tasksPerModel;
  for (const auto& task : context.data.tasks) {
    if (task.model == dataset::unknown) {
      continue;
    }
    int bad = 0;
    double minutes = 0;
    for (const int index : task.calls) {
      const auto& step = context.data.steps[static_cast<std::size_t>(index)];
      bad += step.hasFailed() || step.isWasted();
      minutes += std::min(static_cast<double>(std::max<std::int64_t>(step.timeTakenMs, 0)) / 60000, maxCallMinutes);
    }
    const auto group = groupOf.find(task.key);
    const int kind = kinds.add(group == groupOf.end() ? kindOf(context.data, task) : groupNames[group->second]);
    problems.push_back({kind, task.model, static_cast<double>(bad) / static_cast<double>(task.calls.size())});
    times.push_back({kind, task.model, std::log(minutes + 0.05)});
    ++tasksPerModel[task.model];
  }

  const auto enough = std::count_if(tasksPerModel.begin(), tasksPerModel.end(), [](const auto& entry) { return entry.second >= minTasksPerModel; });
  repository::FeatureOutcome outcome;
  outcome.state.feature = enums::Feature::modelAdvice;
  outcome.state.method = "bayesian";
  outcome.state.state = readiness::stateAfter(context.previous(enums::Feature::modelAdvice), enough >= 2);
  utils::Json counted = utils::Json::object(), missing = utils::Json::object();
  for (const auto& [model, count] : tasksPerModel) {
    counted[context.data.models.at(model)] = count;
    if (count < minTasksPerModel) {
      missing[context.data.models.at(model)] = minTasksPerModel - count;
    }
  }
  outcome.state.status = {{"tasks_per_model", counted}};
  if (enough < 2) {
    outcome.state.needed = {{"models_with_enough_tasks", enough}, {"models_needed", 2}, {"tasks_missing", missing}, {"remarks", tasksPerModel.size() < 2 ? "at least two AI models must be used" : "at least two AI models need " + std::to_string(minTasksPerModel) + " tasks each"}};
    return outcome;
  }

  const auto isCompared = [&](const Estimate& estimate) { return estimate.tasks >= minTasksPerKind && tasksPerModel[estimate.model] >= minTasksPerModel; };
  std::map<int, std::vector<Estimate>> problemsByKind;
  for (const auto& estimate : estimateModels(problems)) {
    if (isCompared(estimate)) {
      problemsByKind[estimate.kind].push_back(estimate);
    }
  }
  std::map<std::pair<int, int>, Estimate> timeOf;
  for (const auto& estimate : estimateModels(times)) {
    timeOf[{estimate.kind, estimate.model}] = estimate;
  }

  utils::Json advice = utils::Json::array();
  for (auto& [kind, estimates] : problemsByKind) {
    if (estimates.size() < 2) {
      continue;
    }
    std::stable_sort(estimates.begin(), estimates.end(), [](const Estimate& a, const Estimate& b) { return a.value < b.value; });
    double confidence = 1;
    for (std::size_t i = 1; i < estimates.size(); ++i) {
      confidence = std::min(confidence, chanceThatLower(estimates[0], estimates[i]));
    }
    double needed = 1 - (1 - minConfidence) / static_cast<double>(estimates.size() - 1);
    const Estimate& best = estimates.front();
    const bool hasBest = confidence >= needed;
    utils::Json models = utils::Json::array();
    for (const auto& estimate : estimates) {
      models.push_back({{"model", context.data.models.at(estimate.model)}, {"tasks", estimate.tasks}, {"problem_share", std::clamp(estimate.value, 0.0, 1.0)}, {"typical_minutes", std::max(0.0, std::exp(timeOf[{kind, estimate.model}].value) - 0.05)}});
    }
    const std::string sentence = hasBest ? "For \"" + kinds.at(kind) + "\", " + context.data.models.at(best.model) + " had the fewest failed or useless calls (" + utils::percent(best.value) + " against " + utils::percent(estimates[1].value) + " for " + context.data.models.at(estimates[1].model) + ")."
                                         : "For \"" + kinds.at(kind) + "\", there is no clear difference between the models yet.";
    advice.push_back({{"kind", kinds.at(kind)}, {"best_model", hasBest ? utils::Json(context.data.models.at(best.model)) : utils::Json()}, {"confidence", confidence}, {"models", models}, {"explanation", sentence}});
  }
  for (int project = 1; project < context.data.projects.size(); ++project) {
    outcome.results.push_back({context.data.projects.at(project), "", {{"kinds", advice}}});
  }
  return outcome;
}

}
