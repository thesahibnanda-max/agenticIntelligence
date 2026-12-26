#include <doctest.h>

#include <sqlite3.h>

#include <functional>
#include <map>
#include <random>
#include <thread>

#include "consumer/consumer.hpp"
#include "consumer/problem.hpp"
#include "files/files.hpp"
#include "helpers.hpp"
#include "model_store/model_store.hpp"
#include "repository/repository.hpp"
#include "utils/file_utils.hpp"

using namespace intelligence;

namespace {

class FakeQueue {
 public:
  explicit FakeQueue(const std::filesystem::path& folder) : path(folder / "data.db"), extension(files::unpack(folder / "files", files::honkerExtensionName, files::honkerExtension())), database_(path, repository::Database::Mode::create) {
    database_.run("PRAGMA journal_mode = WAL");
    database_.loadExtension(extension, "sqlite3_honkerext_init");
    database_.prepare("SELECT honker_bootstrap()").run();
  }

  void publishID(const std::string& id) { publish(utils::toText({{"event_id", id}})); }
  void publish(const std::string& payload) { database_.prepare("SELECT honker_stream_publish('agent_session_hook', 'key', ?)").bind(payload).run(); }

  std::filesystem::path path;
  std::filesystem::path extension;

 private:
  repository::Database database_;
};

std::string eventText(const std::string& id, const std::string& name = "Read") {
  return utils::toText({{"id", id}, {"session_id", "s"}, {"project_id", "p"}, {"turn_id", "t"}, {"type", "FILE_READ"}, {"name", name}, {"input", {{"file_path", "/secret/path"}}}, {"output", "secret output"}, {"time_taken_ms", 12}, {"is_successful", false}, {"usefulness_percentage", 20}, {"goal", "look  at\nit"}, {"model", "claude-opus-5-6[1m]"}, {"effort", "High"}, {"started_at", "2026-12-26T14:30:15.123Z"}});
}

class FakeServer : public clients::ExternalFacingServer {
 public:
  std::vector<utils::Json> getEvents(const std::vector<std::string>& ids) override {
    if (problemsLeft > 0) {
      --problemsLeft;
      throw consumer::TemporaryProblem("not reachable");
    }
    std::vector<utils::Json> found;
    for (const auto& id : ids) {
      if (id == "poison") {
        throw std::runtime_error("poison");
      }
      if (id != "missing") {
        found.push_back(events.count(id) > 0 ? events[id] : utils::fromText(eventText(id)));
      }
    }
    return found;
  }

  std::map<std::string, utils::Json> events;
  int problemsLeft = 0;
};

void runUntil(consumer::Consumer& consumer, system::Stop& stop, const std::function<bool()>& isDone) {
  std::thread thread([&] { consumer.run(); });
  for (int i = 0; i < 500 && !isDone(); ++i) {
    std::this_thread::sleep_for(std::chrono::milliseconds(20));
  }
  stop.request();
  thread.join();
}

std::vector<repository::Step> stepsOf(repository::Repository& repository) {
  std::vector<repository::Step> steps;
  repository.forEachStep([&](const repository::Step& step) { steps.push_back(step); });
  return steps;
}

}

TEST_CASE("steps are saved once and come back unchanged") {
  const tests::TemporaryFolder folder;
  std::string name;
  auto step = tests::callStep("Read", "s", 1);
  step.inputHash = 0xFFFFFFFFFFFFFFFFULL;
  step.goal = "it's \"quoted\"";
  {
    repository::Repository repository(folder.path() / "test.db");
    name = repository.consumerName();
    repository.saveSteps({{step}, {}});
    repository.saveSteps({{step, tests::callStep("Edit", "s", 0)}, {{7, "x", "broken"}}});
    repository.saveSteps({{}, {{7, "x", "broken"}}});
    CHECK(repository.countRejected() == 1);
  }
  repository::Repository repository(folder.path() / "test.db");
  CHECK(repository.consumerName() == name);
  const auto steps = stepsOf(repository);
  REQUIRE(steps.size() == 2);
  CHECK(steps[0].name == "Edit");
  CHECK(steps[1].inputHash == step.inputHash);
  CHECK(steps[1].goal == step.goal);
  CHECK(steps[1].startedAtUs == step.startedAtUs);
}

TEST_CASE("other databases are refused") {
  const tests::TemporaryFolder folder;
  {
    repository::Database other(folder.path() / "other.db", repository::Database::Mode::create);
    other.run("CREATE TABLE things (id INTEGER)");
    repository::Database newer(folder.path() / "newer.db", repository::Database::Mode::create);
    newer.run("PRAGMA user_version = 99");
  }
  CHECK_THROWS(repository::Repository(folder.path() / "other.db"));
  CHECK_THROWS(repository::Repository(folder.path() / "newer.db"));
}

TEST_CASE("old steps become counts") {
  const tests::TemporaryFolder folder;
  repository::Repository repository(folder.path() / "test.db");
  std::vector<repository::Step> steps;
  for (int i = 0; i < 1000; ++i) {
    auto step = tests::callStep(i % 2 == 0 ? "a" : "b", "s", i);
    step.outcome = i % 4 != 0;
    steps.push_back(step);
  }
  repository.saveSteps({steps, {}});
  repository.forgetOldSteps({1000, 1LL << 40});
  CHECK(repository.countSteps() == 1000);
  repository.forgetOldSteps({500, 1LL << 40});
  const auto left = repository.countSteps();
  CHECK(left <= 500);
  CHECK(left >= 400);
  std::int64_t transitions = 0, calls = 0, failed = 0;
  for (const auto& transition : repository.oldTransitions()) {
    CHECK(transition.previous != transition.next);
    transitions += transition.count;
  }
  for (const auto& outcome : repository.oldOutcomes()) {
    calls += outcome.calls;
    failed += outcome.failed;
  }
  CHECK(calls == 1000 - left);
  CHECK(transitions == calls - 1);
  CHECK(failed == (calls + 3) / 4);
  repository.forgetOldSteps({1000000, 1});
  CHECK(repository.countSteps() < left);
}

TEST_CASE("crashes are counted per feature") {
  const tests::TemporaryFolder folder;
  repository::Repository repository(folder.path() / "test.db");
  for (int i = 0; i < 3; ++i) {
    repository.startFeature(enums::Feature::habits);
    repository.recordCrash();
  }
  CHECK(repository.recentCrashes(enums::Feature::habits) == 3);
  CHECK(repository.recentCrashes(enums::Feature::waste) == 0);
  repository.startFeature(enums::Feature::habits);
  repository.finishFeature(enums::Feature::habits);
  CHECK(repository.recentCrashes(enums::Feature::habits) == 0);
}

TEST_CASE("damaged models fall back to the previous one") {
  const tests::TemporaryFolder folder;
  repository::Repository repository(folder.path() / "test.db");
  model_store::ModelStore store(folder.path() / "models", repository);
  for (int i = 1; i <= 4; ++i) {
    store.save({"m", "content " + std::to_string(i), i, {}});
  }
  CHECK(std::distance(std::filesystem::directory_iterator(folder.path() / "models"), {}) == 2);
  std::string content;
  const auto use = [&](const std::string& read) { content = read; };
  CHECK(store.open("m", use));
  CHECK(content == "content 4");
  utils::writeFileSafely(folder.path() / "models" / "m-4.model", "content X");
  CHECK(store.open("m", use));
  CHECK(content == "content 3");
  std::filesystem::remove(folder.path() / "models" / "m-3.model");
  CHECK_FALSE(store.open("m", use));
  CHECK_FALSE(store.open("other", use));
}

TEST_CASE("events are read once, broken ones are set aside, private data stays out") {
  const tests::TemporaryFolder folder;
  FakeQueue queue(folder.path());
  repository::Repository repository(folder.path() / "test.db");
  FakeServer server;
  server.events["half"] = {{"id", "half"}};
  server.events["answer"] = {{"id", "answer"}, {"session_id", "s"}, {"project_id", "p"}, {"type", "MODEL_RESPONSE"}, {"started_at", "2026-12-26T14:30:15Z"}};
  for (int i = 0; i < 250; ++i) {
    queue.publishID("id" + std::to_string(i % 240));
  }
  for (const char* payload : {"{broken", "[]", "{}"}) {
    queue.publish(payload);
  }
  queue.publishID("half");
  queue.publishID("missing");
  queue.publishID("answer");
  events::EventReader reader(server);
  {
    system::Stop stop;
    consumer::Consumer consumer({queue.path, queue.extension, repository.consumerName()}, reader, repository, stop);
    runUntil(consumer, stop, [&] { return repository.countRejected() == 5; });
  }
  CHECK(repository.countSteps() == 240);
  const auto step = stepsOf(repository).front();
  CHECK(step.name == "Read");
  CHECK(step.model == "claude-opus-5-6");
  CHECK(step.effort == "high");
  CHECK(step.goal == "look at it");
  CHECK(step.outcome == 0);
  CHECK(step.usefulness == 20);
  repository::Database(folder.path() / "test.db", repository::Database::Mode::readWrite).run("PRAGMA wal_checkpoint(TRUNCATE)");
  CHECK(utils::readFile(folder.path() / "test.db").find("secret") == std::string::npos);

  consumer::Queue again({queue.path, queue.extension, repository.consumerName()});
  CHECK(again.read(10).empty());
}

TEST_CASE("one poisonous event does not block the others and unreachable services cost nothing") {
  const tests::TemporaryFolder folder;
  FakeQueue queue(folder.path());
  repository::Repository repository(folder.path() / "test.db");
  for (int i = 0; i < 20; ++i) {
    queue.publishID(i == 7 ? "poison" : "id" + std::to_string(i));
  }
  FakeServer server;
  server.problemsLeft = 2;
  events::EventReader reader(server);
  system::Stop stop;
  consumer::Consumer consumer({queue.path, queue.extension, repository.consumerName()}, reader, repository, stop);
  runUntil(consumer, stop, [&] { return repository.countSteps() == 19; });
  CHECK(repository.countSteps() == 19);
  CHECK(repository.countRejected() == 1);
}

TEST_CASE("consumer waits for a queue that does not exist yet") {
  const tests::TemporaryFolder folder;
  const auto extension = files::unpack(folder.path() / "files", files::honkerExtensionName, files::honkerExtension());
  repository::Repository repository(folder.path() / "test.db");
  FakeServer server;
  events::EventReader reader(server);
  system::Stop stop;
  consumer::Consumer consumer({folder.path() / "data.db", extension, repository.consumerName()}, reader, repository, stop);
  std::unique_ptr<FakeQueue> queue;
  std::thread later([&] {
    std::this_thread::sleep_for(std::chrono::milliseconds(300));
    queue = std::make_unique<FakeQueue>(folder.path());
    queue->publishID("late");
  });
  runUntil(consumer, stop, [&] { return repository.countSteps() == 1; });
  later.join();
  CHECK(repository.countSteps() == 1);
}

TEST_CASE("broken events never crash the reader") {
  FakeServer server;
  events::EventReader reader(server);
  std::mt19937 random(5);
  const utils::Json whole = utils::fromText(eventText("x"));
  const std::vector<utils::Json> strange{nullptr, true, -1, 1e300, "", std::string("\xFF\x00\xC3", 3), std::string(100000, 'a'), utils::Json::array({1, "a"}), {{"command", {{"a", 1}}}}, "2026-99-99T00:00:00Z", 18446744073709551615ULL};
  int accepted = 0, refused = 0;
  for (int i = 0; i < 5000; ++i) {
    utils::Json event = whole;
    event["type"] = i % 2 == 0 ? "CLI_CALL" : "FILE_WRITE";
    for (int change = 0; change < 1 + i % 3; ++change) {
      auto field = event.begin();
      std::advance(field, random() % event.size());
      if (field.key() != "id") {
        *field = strange[random() % strange.size()];
      }
    }
    event["input"] = i % 4 == 0 ? strange[random() % strange.size()] : utils::Json{{"command", strange[random() % strange.size()]}, {"file_path", strange[random() % strange.size()]}};
    server.events["x"] = event;
    const auto read = reader.read({{1, "{\"event_id\":\"x\"}"}});
    CHECK(read.steps.size() + read.rejected.size() <= 1);
    accepted += static_cast<int>(read.steps.size());
    refused += static_cast<int>(read.rejected.size());
    for (const auto& step : read.steps) {
      CHECK(step.name.size() <= 80);
      CHECK(step.goal.size() <= 300);
    }
  }
  CHECK(accepted > 500);
  CHECK(refused > 500);
}

TEST_CASE("an unreachable server is a temporary problem") {
  clients::ExternalFacingServer server(1);
  CHECK_THROWS_AS(server.getEvents({"a"}), consumer::TemporaryProblem);
}
