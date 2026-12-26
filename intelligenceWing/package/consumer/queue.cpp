#include "consumer/queue.hpp"

#include <stdexcept>

#include "utils/json_utils.hpp"

namespace intelligence::consumer {

namespace {

constexpr const char* topic = "agent_session_hook";

}

Queue::Queue(const OpenQueueParams& params) : database_(params.database, repository::Database::Mode::readWrite), consumerName_(params.consumerName) {
  if (std::filesystem::file_size(params.database) == 0) {
    throw std::runtime_error("queue database is still empty");
  }
  database_.run("PRAGMA synchronous = NORMAL");
  database_.loadExtension(params.extension, "sqlite3_honkerext_init");
  database_.prepare("SELECT honker_bootstrap()").run();
}

std::vector<Message> Queue::read(std::int64_t limit) {
  auto query = database_.prepare("SELECT honker_stream_read_since(?1, honker_stream_get_offset(?2, ?1), ?3)");
  query.bind(topic).bind(consumerName_).bind(limit);
  std::vector<Message> messages;
  if (!query.next()) {
    return messages;
  }
  for (const auto& item : utils::fromText(query.text(0))) {
    messages.push_back({item.at("offset").get<std::int64_t>(), utils::textField(item, "payload")});
  }
  return messages;
}

void Queue::savePosition(std::int64_t position) {
  database_.prepare("SELECT honker_stream_save_offset(?, ?, ?)").bind(consumerName_).bind(topic).bind(position).run();
}

}
