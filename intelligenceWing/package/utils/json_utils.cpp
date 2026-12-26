#include "utils/json_utils.hpp"

#include <stdexcept>

namespace intelligence::utils {

namespace {

constexpr int maxDepth = 200;

}

std::string toText(const Json& value) {
  return value.dump(-1, ' ', false, Json::error_handler_t::replace);
}

Json fromText(std::string_view text) {
  const Json::parser_callback_t limitDepth = [](int depth, Json::parse_event_t, Json&) {
    if (depth > maxDepth) {
      throw std::invalid_argument("JSON is nested too deeply");
    }
    return true;
  };
  Json value = Json::parse(text, limitDepth, false);
  if (value.is_discarded()) {
    throw std::invalid_argument("text is not valid JSON");
  }
  return value;
}

std::string textField(const Json& object, const char* name) {
  if (!object.is_object()) {
    return "";
  }
  const auto field = object.find(name);
  if (field == object.end() || !field->is_string()) {
    return "";
  }
  return field->get<std::string>();
}

Json objectField(const Json& object, const char* name) {
  if (!object.is_object()) {
    return Json::object();
  }
  const auto field = object.find(name);
  if (field == object.end() || !field->is_object()) {
    return Json::object();
  }
  return *field;
}

}
