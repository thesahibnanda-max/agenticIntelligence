#include "events/event_reader.hpp"

#include <algorithm>
#include <array>
#include <cmath>
#include <map>
#include <stdexcept>
#include <string_view>

#include "normalization/normalization.hpp"
#include "utils/text_utils.hpp"
#include "utils/time_utils.hpp"
#include "validator/validator.hpp"

namespace intelligence::events {

namespace {

constexpr std::array<std::string_view, 10> callTypes{"TOOL_CALL", "FILE_READ", "FILE_WRITE", "DIRECTORY_READ", "DIRECTORY_WRITE", "CLI_CALL", "MCP_CALL", "WEB_CALL", "SUBAGENT_CALL", "SKILL_CALL"};
constexpr std::string_view promptType = "USER_PROMPT";
constexpr std::string_view promptName = "user message";

}

ReadEvents EventReader::read(const std::vector<consumer::Message>& messages) {
  std::vector<std::string> wanted(messages.size());
  std::vector<std::string> ids;
  for (std::size_t i = 0; i < messages.size(); ++i) {
    try {
      wanted[i] = normalization::text(utils::textField(utils::fromText(messages[i].payload), "event_id"));
    } catch (const std::invalid_argument&) {
      continue;
    }
    if (!wanted[i].empty()) {
      ids.push_back(wanted[i]);
    }
  }
  std::map<std::string, utils::Json> found;
  if (!ids.empty()) {
    for (auto& event : server_.getEvents(ids)) {
      std::string id = utils::textField(event, "id");
      found[std::move(id)] = std::move(event);
    }
  }

  ReadEvents events;
  for (std::size_t i = 0; i < messages.size(); ++i) {
    if (wanted[i].empty()) {
      events.rejected.push_back({messages[i].position, "", "message has no event_id"});
    } else if (const auto event = found.find(wanted[i]); event == found.end()) {
      events.rejected.push_back({messages[i].position, utils::shorten(wanted[i], 500), "event does not exist"});
    } else {
      add(events, messages[i], event->second);
    }
  }
  return events;
}

void EventReader::add(ReadEvents& events, const consumer::Message& message, const utils::Json& object) const {
  dto::Event event;
  try {
    event = dto::eventFrom(object);
  } catch (const std::exception& error) {
    events.rejected.push_back({message.position, utils::textField(object, "id"), error.what()});
    return;
  }
  event.id = normalization::text(event.id);
  event.sessionID = normalization::text(event.sessionID);
  event.agentID = normalization::text(event.agentID);
  event.turnID = normalization::text(event.turnID);
  event.projectID = normalization::text(event.projectID);
  event.type = normalization::text(event.type);
  event.name = normalization::text(event.name);
  event.startedAt = normalization::text(event.startedAt);
  if (const std::string problem = validator::problemWith(event); !problem.empty()) {
    events.rejected.push_back({message.position, utils::shorten(event.id, 500), problem});
    return;
  }
  const bool isCall = std::find(callTypes.begin(), callTypes.end(), event.type) != callTypes.end();
  if (!isCall && event.type != promptType) {
    return;
  }

  repository::Step step;
  step.eventID = event.id;
  step.sessionID = event.sessionID;
  step.agentID = event.agentID;
  step.turnID = event.turnID;
  step.projectID = event.projectID;
  step.kind = isCall ? enums::StepKind::call : enums::StepKind::prompt;
  step.type = event.type;
  step.startedAtUs = *utils::timestampToMicroseconds(event.startedAt);
  if (isCall) {
    step.name = normalization::callName(event.type, event.name.empty() ? "unnamed" : event.name, event.input);
    step.inputHash = normalization::inputHash(event.name, event.input, event.workingDirectory);
    step.changedFileHash = normalization::changedFileHash(event.type, event.input);
    step.timeTakenMs = event.timeTakenMs ? std::llround(*event.timeTakenMs) : -1;
    step.outcome = event.isSuccessful ? static_cast<int>(*event.isSuccessful) : -1;
    step.usefulness = event.usefulnessPercentage ? static_cast<int>(std::lround(*event.usefulnessPercentage)) : -1;
    step.model = normalization::modelName(event.model);
    step.effort = utils::lower(normalization::text(event.effort));
    step.goal = normalization::goal(event.goal);
  } else {
    step.name = promptName;
  }
  events.steps.push_back(std::move(step));
}

}
