#include "consumer/consumer.hpp"

#include <algorithm>
#include <string>

#include "consumer/problem.hpp"
#include "system/log.hpp"

namespace intelligence::consumer {

namespace {

constexpr std::int64_t batchSize = 100;
constexpr int maxAttempts = 3;
constexpr auto pollInterval = std::chrono::milliseconds(1000);
constexpr auto firstDelay = std::chrono::milliseconds(500);
constexpr auto maxDelay = std::chrono::milliseconds(60000);

}

Consumer::Consumer(OpenQueueParams params, events::EventReader& reader, repository::Repository& repository, const system::Stop& stop) : params_(std::move(params)), reader_(reader), repository_(repository), stop_(stop) {}

void Consumer::run() {
  auto delay = firstDelay;
  while (!stop_.isRequested()) {
    try {
      const auto queue = openQueue();
      while (queue && !stop_.isRequested()) {
        const auto messages = queue->read(batchSize);
        const bool isHandled = messages.empty() || handle(*queue, messages);
        if (isHandled) {
          delay = firstDelay;
        }
        if (static_cast<std::int64_t>(messages.size()) < batchSize && stop_.waitFor(pollInterval)) {
          return;
        }
      }
    } catch (const std::exception& error) {
      system::log(std::string("reading events failed, trying again: ") + error.what());
      if (stop_.waitFor(delay)) {
        return;
      }
      delay = std::min(delay * 2, maxDelay);
    }
  }
}

std::unique_ptr<Queue> Consumer::openQueue() {
  std::string lastProblem;
  while (!stop_.isRequested()) {
    try {
      return std::make_unique<Queue>(params_);
    } catch (const std::exception& error) {
      if (lastProblem != error.what()) {
        lastProblem = error.what();
        system::log("waiting for externalFacingServer's events: " + lastProblem);
      }
    }
    stop_.waitFor(pollInterval);
  }
  return nullptr;
}

bool Consumer::handle(Queue& queue, const std::vector<Message>& messages) {
  const std::int64_t batchKey = -messages.front().position;
  try {
    if (repository_.noteAttempt(batchKey) == 1) {
      try {
        handleTogether(queue, messages);
        return true;
      } catch (const repository::DatabaseError&) {
        throw;
      } catch (const TemporaryProblem&) {
        throw;
      } catch (const std::exception& error) {
        system::log(std::string("events failed together, trying one by one: ") + error.what());
      }
    }
    handleOneByOne(queue, messages);
    return true;
  } catch (...) {
    try {
      repository_.clearAttempts();
    } catch (const std::exception& error) {
      system::log(std::string("clearing attempts failed: ") + error.what());
    }
    throw;
  }
}

void Consumer::handleTogether(Queue& queue, const std::vector<Message>& messages) {
  save(queue, messages, reader_.read(messages));
}

void Consumer::handleOneByOne(Queue& queue, const std::vector<Message>& messages) {
  for (const auto& message : messages) {
    while (true) {
      if (stop_.isRequested()) {
        return;
      }
      if (repository_.noteAttempt(message.position) > maxAttempts) {
        events::ReadEvents rejected;
        rejected.rejected.push_back({message.position, "", "event failed " + std::to_string(maxAttempts) + " times"});
        save(queue, {message}, rejected);
        break;
      }
      try {
        handleTogether(queue, {message});
        break;
      } catch (const repository::DatabaseError&) {
        throw;
      } catch (const TemporaryProblem&) {
        throw;
      } catch (const std::exception& error) {
        system::log("event at position " + std::to_string(message.position) + " failed: " + error.what());
      }
    }
  }
}

void Consumer::save(Queue& queue, const std::vector<Message>& messages, const events::ReadEvents& read) {
  repository_.saveSteps({read.steps, read.rejected});
  for (const auto& rejected : read.rejected) {
    system::log("event at position " + std::to_string(rejected.position) + " was set aside: " + rejected.reason);
  }
  queue.savePosition(messages.back().position);
}

}
