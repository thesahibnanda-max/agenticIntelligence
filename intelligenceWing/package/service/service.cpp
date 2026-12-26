#include "service/service.hpp"

#include <map>
#include <stdexcept>

#include "learner/learner.hpp"
#include "normalization/normalization.hpp"
#include "utils/time_utils.hpp"
#include "validator/validator.hpp"

namespace intelligence::service {

namespace {

std::string joined(const std::vector<std::string>& names) {
  std::string text;
  for (std::size_t i = 0; i < names.size(); ++i) {
    text += (i == 0 ? "" : i + 1 == names.size() ? " and " : ", ") + names[i];
  }
  return text;
}

}

dto::GetPredictionsResponse Service::getPredictions(const dto::GetPredictionsRequest& received) {
  const dto::GetPredictionsRequest request{normalization::text(received.projectID), normalization::text(received.sessionID)};
  if (const std::string problem = validator::problemWith(request); !problem.empty()) {
    throw std::invalid_argument(problem);
  }

  std::map<enums::Feature, utils::Json> found;
  for (auto& [feature, result] : repository_.results({request.projectID, request.sessionID})) {
    if (request.sessionID.empty() || result.sessionID == request.sessionID || !result.data.contains("session_id")) {
      found[feature] = std::move(result.data);
    }
  }

  dto::GetPredictionsResponse response;
  std::vector<std::string> ready;
  utils::Json prediction = utils::Json::object();
  int learning = 0, paused = 0;
  const std::int64_t learnedAt = repository_.number(learner::learnedAt);
  for (const auto& state : repository_.featureStates()) {
    const std::string name(enums::nameOf(state.feature));
    utils::Json status = state.status.is_object() ? state.status : utils::Json::object();
    status["state"] = enums::nameOf(state.state);
    if (!state.method.empty()) {
      status["method"] = state.method;
    }
    response.currentStatus[name] = std::move(status);
    if (state.state != enums::State::ready) {
      response.neededForInferenceReady[name] = state.needed.is_null() ? utils::Json{{"remarks", "no recorded calls yet"}} : state.needed;
      ++(state.state == enums::State::paused ? paused : learning);
      continue;
    }
    response.neededForInferenceReady[name] = nullptr;
    ready.push_back(name);
    const auto data = found.find(state.feature);
    prediction[name] = data == found.end() ? utils::Json{{"explanation", request.sessionID.empty() ? "There is nothing for this project yet." : "There is nothing for this session yet."}} : data->second;
  }

  if (ready.empty()) {
    response.remarks = paused == 0 ? "not ready yet" : "not ready yet, " + std::to_string(paused) + " paused";
    return response;
  }
  response.prediction = std::move(prediction);
  response.prediction["updated_at"] = utils::microsecondsToTimestamp(learnedAt);
  response.remarks = joined(ready) + (ready.size() == 1 ? " is ready" : " are ready");
  if (learning > 0) {
    response.remarks += ", " + std::to_string(learning) + " still learning";
  }
  if (paused > 0) {
    response.remarks += ", " + std::to_string(paused) + " paused";
  }
  return response;
}

}
