#include "handler/handler.hpp"

#include <stdexcept>

#include "system/log.hpp"

namespace intelligence::handler {

Answer Handler::getPredictions(const std::string& body) {
  try {
    return {200, utils::toText(dto::toJson(service_.getPredictions(dto::predictionsRequestFrom(utils::fromText(body)))))};
  } catch (const std::invalid_argument& problem) {
    return error(400, problem.what());
  } catch (const std::exception& problem) {
    system::log(std::string("request failed: ") + problem.what());
    return error(500, "internal error");
  }
}

Answer Handler::error(int status, const std::string& message) {
  return {status, utils::toText({{"error", message}})};
}

}
