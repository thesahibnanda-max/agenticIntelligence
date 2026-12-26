#pragma once

#include <vector>

#include "clients/external_facing_server.hpp"
#include "consumer/queue.hpp"
#include "dto/dto.hpp"
#include "repository/models.hpp"

namespace intelligence::events {

struct ReadEvents {
  std::vector<repository::Step> steps;
  std::vector<repository::RejectedEvent> rejected;
};

class EventReader {
 public:
  explicit EventReader(clients::ExternalFacingServer& server) : server_(server) {}

  ReadEvents read(const std::vector<consumer::Message>& messages);

 private:
  void add(ReadEvents& events, const consumer::Message& message, const utils::Json& object) const;

  clients::ExternalFacingServer& server_;
};

}
