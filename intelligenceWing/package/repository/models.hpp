#pragma once

#include <cstdint>
#include <optional>
#include <string>
#include <vector>

#include "enums/enums.hpp"
#include "utils/json_utils.hpp"

namespace intelligence::repository {

struct Step {
  std::int64_t id = 0;
  std::string eventID;
  std::string sessionID;
  std::string agentID;
  std::string turnID;
  std::string projectID;
  enums::StepKind kind = enums::StepKind::call;
  std::string type;
  std::string name;
  std::uint64_t inputHash = 0;
  std::uint64_t changedFileHash = 0;
  std::int64_t startedAtUs = 0;
  std::int64_t timeTakenMs = -1;
  int outcome = -1;
  int usefulness = -1;
  std::string model;
  std::string effort;
  std::string goal;
};

struct RejectedEvent {
  std::int64_t position = 0;
  std::string eventID;
  std::string reason;
};

struct FeatureState {
  enums::Feature feature = enums::Feature::nextCall;
  enums::State state = enums::State::learning;
  std::string method;
  utils::Json status = utils::Json::object();
  utils::Json needed;
};

struct Result {
  std::string projectID;
  std::string sessionID;
  utils::Json data;
};

struct FeatureOutcome {
  FeatureState state;
  std::vector<Result> results;
};

struct ModelFile {
  std::string name;
  std::int64_t version = 0;
  std::string file;
  std::uint64_t hash = 0;
  std::int64_t trainedSteps = 0;
  utils::Json checks = utils::Json::object();
};

struct OldTransition {
  std::string beforePrevious;
  std::string previous;
  std::string next;
  std::int64_t count = 0;
};

struct OldOutcome {
  std::string projectID;
  std::string name;
  std::int64_t calls = 0;
  std::int64_t failed = 0;
  std::int64_t scored = 0;
  std::int64_t wasted = 0;
};

struct GroupMember {
  std::string taskKey;
  std::int64_t groupID = 0;
};

struct TaskGroup {
  std::int64_t id = 0;
  std::string name;
};

}
