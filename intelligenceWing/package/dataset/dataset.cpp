#include "dataset/dataset.hpp"

#include <algorithm>
#include <map>
#include <set>

namespace intelligence::dataset {

namespace {

constexpr std::size_t maxGoalsPerTask = 3;
constexpr std::size_t maxToolsPerTask = 5;

class Builder {
 public:
  void add(const repository::Step& row) {
    Step step;
    step.id = row.id;
    step.startedAtUs = row.startedAtUs;
    step.timeTakenMs = row.timeTakenMs;
    step.inputHash = row.inputHash;
    step.changedFileHash = row.changedFileHash;
    step.session = data_.sessions.add(row.sessionID);
    step.project = data_.projects.add(row.projectID);
    step.name = data_.names.add(row.name);
    step.type = data_.types.add(row.type);
    step.model = row.model.empty() ? unknown : data_.models.add(row.effort.empty() ? row.model : row.model + ", " + row.effort + " effort");
    step.goal = data_.goals.add(row.goal);
    step.outcome = row.outcome;
    step.usefulness = row.usefulness;
    step.isCall = row.kind == enums::StepKind::call;
    step.sequence = sequences_.add(row.sessionID + "\n" + row.agentID) - 1;

    const int index = static_cast<int>(data_.steps.size());
    if (static_cast<std::size_t>(step.sequence) == data_.sequences.size()) {
      data_.sequences.emplace_back();
      data_.isMainSequence.push_back(row.agentID.empty());
    }
    data_.sequences[static_cast<std::size_t>(step.sequence)].push_back(index);
    if (step.isCall && !row.turnID.empty()) {
      const std::string key = row.sessionID + "\n" + row.turnID + "\n" + row.agentID;
      step.task = tasks_.add(key) - 1;
      if (static_cast<std::size_t>(step.task) == data_.tasks.size()) {
        data_.tasks.push_back({key, step.session, step.project, step.model, step.startedAtUs, {}});
      }
      Task& task = data_.tasks[static_cast<std::size_t>(step.task)];
      task.model = task.model == step.model ? step.model : unknown;
      task.calls.push_back(index);
    }
    data_.steps.push_back(step);
  }

  Dataset take() { return std::move(data_); }

 private:
  Dataset data_;
  Names sequences_;
  Names tasks_;
};

}

int Names::add(const std::string& name) {
  const auto [entry, isNew] = ids_.try_emplace(name, static_cast<int>(names_.size()));
  if (isNew) {
    names_.push_back(name);
  }
  return entry->second;
}

int Names::find(const std::string& name) const {
  const auto entry = ids_.find(name);
  return entry == ids_.end() ? unknown : entry->second;
}

int Dataset::countCalls() const {
  return static_cast<int>(std::count_if(steps.begin(), steps.end(), [](const Step& step) { return step.isCall; }));
}

std::string Dataset::textOf(const Task& task) const {
  std::vector<int> taskGoals;
  std::map<int, int> tools;
  for (const int index : task.calls) {
    const Step& step = steps[static_cast<std::size_t>(index)];
    if (step.goal != unknown && taskGoals.size() < maxGoalsPerTask && std::find(taskGoals.begin(), taskGoals.end(), step.goal) == taskGoals.end()) {
      taskGoals.push_back(step.goal);
    }
    ++tools[step.name];
  }
  std::string text;
  for (const int goal : taskGoals) {
    text += goals.at(goal) + ". ";
  }
  std::vector<std::pair<int, int>> common;
  for (const auto& [name, count] : tools) {
    common.emplace_back(-count, name);
  }
  std::sort(common.begin(), common.end());
  text += "Tools:";
  for (std::size_t i = 0; i < std::min(common.size(), maxToolsPerTask); ++i) {
    text += (i == 0 ? " " : ", ") + names.at(common[i].second);
  }
  return text;
}

Dataset load(repository::Repository& repository) {
  Builder builder;
  repository.forEachStep([&](const repository::Step& row) { builder.add(row); });
  Dataset data = builder.take();
  data.oldTransitions = repository.oldTransitions();
  data.oldOutcomes = repository.oldOutcomes();
  for (const auto& transition : data.oldTransitions) {
    data.names.add(transition.beforePrevious);
    data.names.add(transition.previous);
    data.names.add(transition.next);
  }
  for (const auto& outcome : data.oldOutcomes) {
    data.names.add(outcome.name);
    data.projects.add(outcome.projectID);
  }
  return data;
}

Dataset build(const std::vector<repository::Step>& steps) {
  Builder builder;
  for (const auto& step : steps) {
    builder.add(step);
  }
  return builder.take();
}

}
