#include "validator/validator.hpp"

#include "utils/time_utils.hpp"

namespace intelligence::validator {

namespace {

constexpr double maxTimeTakenMs = 365.0 * 24 * 3600 * 1000;
constexpr std::size_t maxIDBytes = 500;

}

std::string problemWith(const dto::Event& event) {
  if (event.id.empty()) {
    return "id is required";
  }
  if (event.sessionID.empty()) {
    return "session_id is required";
  }
  if (event.projectID.empty()) {
    return "project_id is required";
  }
  if (event.type.empty()) {
    return "type is required";
  }
  if (event.id.size() > maxIDBytes || event.sessionID.size() > maxIDBytes || event.projectID.size() > maxIDBytes || event.agentID.size() > maxIDBytes || event.turnID.size() > maxIDBytes) {
    return "ids must be at most 500 bytes";
  }
  const auto startedAt = utils::timestampToMicroseconds(event.startedAt);
  if (!startedAt || *startedAt <= 0) {
    return "started_at must be an RFC 3339 timestamp after 1970";
  }
  if (event.timeTakenMs && !(*event.timeTakenMs >= 0 && *event.timeTakenMs <= maxTimeTakenMs)) {
    return "time_taken_ms must be between 0 and one year";
  }
  if (event.usefulnessPercentage && !(*event.usefulnessPercentage >= 0 && *event.usefulnessPercentage <= 100)) {
    return "usefulness_percentage must be between 0 and 100";
  }
  return "";
}

std::string problemWith(const dto::GetPredictionsRequest& request) {
  if (request.projectID.empty()) {
    return "project_id is required";
  }
  if (request.projectID.size() > maxIDBytes || request.sessionID.size() > maxIDBytes) {
    return "ids must be at most 500 bytes";
  }
  return "";
}

}
