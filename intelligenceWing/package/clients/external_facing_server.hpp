#pragma once

#include <string>
#include <vector>

#include "utils/json_utils.hpp"

namespace intelligence::clients {

class ExternalFacingServer {
 public:
  explicit ExternalFacingServer(int port = 12834) : port_(port) {}
  virtual ~ExternalFacingServer() = default;

  virtual std::vector<utils::Json> getEvents(const std::vector<std::string>& ids);

 private:
  int port_;
};

}
