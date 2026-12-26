#include "dto/dto.hpp"

#include <stdexcept>

namespace intelligence::dto {

namespace {

std::optional<double> optionalNumber(const utils::Json& object, const char* name) {
  const auto field = object.find(name);
  if (field == object.end() || field->is_null()) {
    return std::nullopt;
  }
  if (!field->is_number()) {
    throw std::invalid_argument(std::string(name) + " must be a number");
  }
  return field->get<double>();
}

std::string requestText(const utils::Json& object, const char* name) {
  const auto field = object.find(name);
  if (field == object.end() || field->is_null()) {
    return "";
  }
  if (!field->is_string()) {
    throw std::invalid_argument(std::string(name) + " must be a text");
  }
  return field->get<std::string>();
}

}

Event eventFrom(const utils::Json& object) {
  if (!object.is_object()) {
    throw std::invalid_argument("event must be an object");
  }
  Event event;
  event.id = utils::textField(object, "id");
  event.sessionID = utils::textField(object, "session_id");
  event.agentID = utils::textField(object, "agent_id");
  event.turnID = utils::textField(object, "turn_id");
  event.projectID = utils::textField(object, "project_id");
  event.workingDirectory = utils::textField(object, "working_directory");
  event.type = utils::textField(object, "type");
  event.name = utils::textField(object, "name");
  event.input = utils::objectField(object, "input");
  event.timeTakenMs = optionalNumber(object, "time_taken_ms");
  if (const auto field = object.find("is_successful"); field != object.end() && field->is_boolean()) {
    event.isSuccessful = field->get<bool>();
  }
  event.usefulnessPercentage = optionalNumber(object, "usefulness_percentage");
  event.goal = utils::textField(object, "goal");
  event.model = utils::textField(object, "model");
  event.effort = utils::textField(object, "effort");
  event.startedAt = utils::textField(object, "started_at");
  return event;
}

GetPredictionsRequest predictionsRequestFrom(const utils::Json& object) {
  if (!object.is_object()) {
    throw std::invalid_argument("request must be an object");
  }
  return {requestText(object, "project_id"), requestText(object, "session_id")};
}

utils::Json toJson(const GetPredictionsResponse& response) {
  utils::Json data{{"current_status", response.currentStatus}, {"needed_for_inference_ready", response.neededForInferenceReady}};
  if (!response.prediction.is_null()) {
    data["prediction"] = response.prediction;
  }
  return {{"remarks", response.remarks}, {"data", std::move(data)}};
}

}
