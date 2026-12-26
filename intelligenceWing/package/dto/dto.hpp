#pragma once

#include <cstdint>
#include <optional>
#include <string>

#include "utils/json_utils.hpp"

namespace intelligence::dto {

struct Event {
  std::string id;
  std::string sessionID;
  std::string agentID;
  std::string turnID;
  std::string projectID;
  std::string workingDirectory;
  std::string type;
  std::string name;
  utils::Json input = utils::Json::object();
  std::optional<double> timeTakenMs;
  std::optional<bool> isSuccessful;
  std::optional<double> usefulnessPercentage;
  std::string goal;
  std::string model;
  std::string effort;
  std::string startedAt;
};

struct GetPredictionsRequest {
  std::string projectID;
  std::string sessionID;
};

struct GetPredictionsResponse {
  std::string remarks;
  utils::Json currentStatus = utils::Json::object();
  utils::Json neededForInferenceReady = utils::Json::object();
  utils::Json prediction;
};

Event eventFrom(const utils::Json& object);
GetPredictionsRequest predictionsRequestFrom(const utils::Json& object);
utils::Json toJson(const GetPredictionsResponse& response);

}
