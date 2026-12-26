#include "clients/external_facing_server.hpp"

#include <httplib.h>

#include <stdexcept>

#include "consumer/problem.hpp"

namespace intelligence::clients {

namespace {

constexpr const char* eventsPath = "/events/get-by-ids";
constexpr std::size_t maxAnswerBytes = 512U << 20;

}

std::vector<utils::Json> ExternalFacingServer::getEvents(const std::vector<std::string>& ids) {
  httplib::Client client("127.0.0.1", port_);
  client.set_payload_max_length(maxAnswerBytes);
  const auto answer = client.Post(eventsPath, utils::toText({{"event_ids", ids}, {"without_output", true}}), "application/json");
  if (!answer) {
    if (answer.error() == httplib::Error::ExceedMaxPayloadSize) {
      throw std::runtime_error("events are too big to be read together");
    }
    throw consumer::TemporaryProblem("externalFacingServer can't be reached: " + httplib::to_string(answer.error()));
  }
  if (answer->status == 400) {
    throw std::runtime_error("externalFacingServer refused the events: " + answer->body.substr(0, 300));
  }
  if (answer->status != 200) {
    throw consumer::TemporaryProblem("externalFacingServer answered with status " + std::to_string(answer->status));
  }
  try {
    utils::Json body = utils::fromText(answer->body);
    auto& events = body.at("events");
    if (!events.is_array()) {
      throw std::invalid_argument("events must be a list");
    }
    return {std::make_move_iterator(events.begin()), std::make_move_iterator(events.end())};
  } catch (const std::exception& error) {
    throw std::runtime_error(std::string("externalFacingServer's answer can't be read: ") + error.what());
  }
}

}
