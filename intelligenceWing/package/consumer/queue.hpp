#pragma once

#include <cstdint>
#include <filesystem>
#include <string>
#include <vector>

#include "repository/database.hpp"

namespace intelligence::consumer {

struct Message {
  std::int64_t position = 0;
  std::string payload;
};

struct OpenQueueParams {
  std::filesystem::path database;
  std::filesystem::path extension;
  std::string consumerName;
};

class Queue {
 public:
  explicit Queue(const OpenQueueParams& params);

  std::vector<Message> read(std::int64_t limit);
  void savePosition(std::int64_t position);

 private:
  repository::Database database_;
  std::string consumerName_;
};

}
