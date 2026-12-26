#pragma once

#include <cstdint>
#include <string>
#include <unordered_map>
#include <vector>

#include "repository/repository.hpp"

namespace intelligence::dataset {

inline constexpr int unknown = 0;
inline constexpr int unhelpfulLimit = 25;

class Names {
 public:
  Names() { add(""); }
  int add(const std::string& name);
  int find(const std::string& name) const;
  const std::string& at(int id) const { return names_[static_cast<std::size_t>(id)]; }
  int size() const { return static_cast<int>(names_.size()); }

 private:
  std::vector<std::string> names_;
  std::unordered_map<std::string, int> ids_;
};

struct Step {
  std::int64_t id = 0;
  std::int64_t startedAtUs = 0;
  std::int64_t timeTakenMs = -1;
  std::uint64_t inputHash = 0;
  std::uint64_t changedFileHash = 0;
  int session = 0;
  int sequence = 0;
  int project = 0;
  int name = 0;
  int type = 0;
  int model = 0;
  int goal = 0;
  int task = -1;
  int outcome = -1;
  int usefulness = -1;
  bool isCall = true;

  bool hasFailed() const { return outcome == 0; }
  bool isScored() const { return usefulness >= 0; }
  bool isWasted() const { return usefulness >= 0 && usefulness <= unhelpfulLimit; }
};

struct Task {
  std::string key;
  int session = 0;
  int project = 0;
  int model = 0;
  std::int64_t startedAtUs = 0;
  std::vector<int> calls;
};

struct Dataset {
  Names names;
  Names types;
  Names sessions;
  Names projects;
  Names models;
  Names goals;
  std::vector<Step> steps;
  std::vector<std::vector<int>> sequences;
  std::vector<bool> isMainSequence;
  std::vector<Task> tasks;
  std::vector<repository::OldTransition> oldTransitions;
  std::vector<repository::OldOutcome> oldOutcomes;

  int countCalls() const;
  std::string textOf(const Task& task) const;
};

Dataset load(repository::Repository& repository);
Dataset build(const std::vector<repository::Step>& steps);

}
