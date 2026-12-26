#pragma once

#include <string>

#include "service/service.hpp"

namespace intelligence::handler {

struct Answer {
  int status = 200;
  std::string body;
};

class Handler {
 public:
  explicit Handler(service::Service& service) : service_(service) {}

  Answer getPredictions(const std::string& body);
  static Answer error(int status, const std::string& message);

 private:
  service::Service& service_;
};

}
