#pragma once

#include <functional>
#include <memory>

#include "consumer/queue.hpp"
#include "events/event_reader.hpp"
#include "repository/repository.hpp"
#include "system/stop.hpp"

namespace intelligence::consumer {

class Consumer {
 public:
  Consumer(OpenQueueParams params, events::EventReader& reader, repository::Repository& repository, const system::Stop& stop);

  void run();

 private:
  std::unique_ptr<Queue> openQueue();
  bool handle(Queue& queue, const std::vector<Message>& messages);
  void handleTogether(Queue& queue, const std::vector<Message>& messages);
  void handleOneByOne(Queue& queue, const std::vector<Message>& messages);
  void save(Queue& queue, const std::vector<Message>& messages, const events::ReadEvents& read);

  OpenQueueParams params_;
  events::EventReader& reader_;
  repository::Repository& repository_;
  const system::Stop& stop_;
};

}
