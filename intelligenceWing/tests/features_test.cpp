#include <doctest.h>

#include <algorithm>
#include <cmath>
#include <random>
#include <set>

#include "features/model_advice.hpp"
#include "handler/handler.hpp"
#include "helpers.hpp"
#include "learner/learner.hpp"
#include "service/service.hpp"

using namespace intelligence;

namespace {

struct Bench {
  tests::TemporaryFolder folder;
  repository::Repository repository{folder.path() / "test.db"};
  system::Stop stop;
  learner::Learner learner{repository, folder.path(), stop};
  service::Service service{repository};

  utils::Json predictions(const std::string& session = "") { return dto::toJson(service.getPredictions({"project", session})); }
};

struct Scenario {
  int sessions = 30;
  int callsPerSession = 40;
  std::uint32_t seed = 1;
};

std::vector<repository::Step> randomWork(const Scenario& scenario) {
  std::mt19937 random(scenario.seed);
  std::vector<repository::Step> steps;
  std::int64_t time = 0;
  for (int session = 0; session < scenario.sessions; ++session) {
    const int favourite = static_cast<int>(random() % 8);
    for (int i = 0; i < scenario.callsPerSession; ++i) {
      const int name = random() % 3 == 0 ? favourite : static_cast<int>(random() % 8);
      auto step = tests::callStep("tool" + std::to_string(name), "s" + std::to_string(session), ++time);
      step.turnID = "t" + std::to_string(i / 10);
      step.outcome = random() % 10 != 0;
      step.usefulness = static_cast<int>(random() % 101);
      steps.push_back(step);
    }
  }
  return steps;
}

const utils::Json* habitWith(const utils::Json& habits, const std::string& kind, const std::string& last) {
  for (const auto& habit : habits) {
    if (habit.at("kind") == kind && habit.at("pattern").back().at("call") == last) {
      return &habit;
    }
  }
  return nullptr;
}

}

TEST_CASE("nothing recorded means every feature says what it needs") {
  Bench bench;
  for (int round = 0; round < 2; ++round) {
    const auto answer = bench.predictions();
    CHECK(answer.at("remarks") == "not ready yet");
    CHECK(answer.at("data").at("current_status").size() == 8);
    CHECK(answer.at("data").at("needed_for_inference_ready").size() == 8);
    CHECK_FALSE(answer.at("data").contains("prediction"));
    for (const auto& needed : answer.at("data").at("needed_for_inference_ready")) {
      CHECK_FALSE(needed.at("remarks").get<std::string>().empty());
    }
    bench.learner.learn();
  }
}

TEST_CASE("one single call breaks nothing") {
  Bench bench;
  auto prompt = tests::callStep("user message", "s", 1);
  prompt.kind = enums::StepKind::prompt;
  bench.repository.saveSteps({{prompt}, {}});
  bench.learner.learn();
  bench.repository.saveSteps({{tests::callStep("Read", "s", 2)}, {}});
  bench.learner.learn();
  CHECK(bench.predictions().at("remarks") == "not ready yet");
  CHECK_FALSE(bench.stop.isRequested());
}

TEST_CASE("random work gives no habits") {
  int withHabits = 0;
  for (std::uint32_t seed = 1; seed <= 20; ++seed) {
    Bench bench;
    bench.repository.saveSteps({randomWork({30, 40, seed}), {}});
    bench.learner.learn();
    const auto status = bench.predictions().at("data").at("current_status").at("habits");
    withHabits += status.at("habits").get<int>() > 0;
  }
  CHECK(withHabits <= 1);
}

TEST_CASE("planted habits are found and explained") {
  auto steps = randomWork({12, 60, 5});
  std::mt19937 random(9);
  std::vector<repository::Step> planted;
  for (auto& step : steps) {
    planted.push_back(step);
    if (step.name == "tool3") {
      auto next = tests::callStep("deploy", step.sessionID, 0);
      next.startedAtUs = step.startedAtUs + 1000;
      next.turnID = step.turnID;
      planted.push_back(next);
    }
  }
  std::int64_t time = 100000;
  for (int session = 0; session < 40; ++session) {
    const std::string id = "build" + std::to_string(session);
    const bool hasBuilt = random() % 2 == 0;
    if (hasBuilt) {
      planted.push_back(tests::callStep("Bash go build", id, ++time));
    }
    planted.push_back(tests::callStep("Edit", id, ++time));
    auto test = tests::callStep("Bash go test", id, ++time);
    test.outcome = hasBuilt ? random() % 10 != 0 : random() % 10 == 0;
    planted.push_back(test);
  }
  Bench bench;
  bench.repository.saveSteps({planted, {}});
  bench.learner.learn();
  const auto habits = bench.predictions().at("data").at("prediction").at("habits").at("habits");
  const auto* deploy = habitWith(habits, "sequence", "deploy");
  REQUIRE(deploy != nullptr);
  CHECK(deploy->at("share").get<double>() > 0.9);
  const auto* rule = habitWith(habits, "fails_without", "Bash go test");
  REQUIRE(rule != nullptr);
  CHECK(rule->at("pattern").front().at("call") == "Bash go build");
  CHECK(rule->at("explanation").get<std::string>().find("without \"Bash go build\"") != std::string::npos);
}

TEST_CASE("next call, failure and waste become ready with enough calls") {
  std::vector<repository::Step> steps;
  std::int64_t time = 0;
  std::mt19937 random(4);
  for (int session = 0; session < 20; ++session) {
    for (int i = 0; i < 30; ++i) {
      static const char* names[] = {"Read", "Edit", "Bash go test"};
      auto step = tests::callStep(names[i % 3], "s" + std::to_string(session), ++time);
      step.outcome = i % 3 != 2 || random() % 10 == 0;
      step.usefulness = i % 3 == 0 && random() % 10 != 0 ? 10 : 90;
      step.turnID = "t" + std::to_string(i / 6);
      steps.push_back(step);
    }
  }
  Bench bench;
  bench.repository.saveSteps({steps, {}});
  bench.learner.learn();
  const auto data = bench.predictions("s19").at("data");
  CHECK(data.at("current_status").at("next_call").at("state") == "ready");
  CHECK(data.at("needed_for_inference_ready").at("next_call").is_null());
  const auto next = data.at("prediction").at("next_call");
  CHECK(next.at("session_id") == "s19");
  CHECK(next.at("calls").front().at("call") == "Read");
  CHECK(next.at("calls").front().at("probability").get<double>() > 0.8);
  CHECK(data.at("prediction").at("failure").at("commands").front().at("call") == "Bash go test");
  CHECK(data.at("prediction").at("waste").at("commands").front().at("call") == "Read");
  CHECK(data.at("prediction").at("waste").at("warnings").front().at("call") == "Read");
  CHECK(data.at("current_status").at("waste").at("warnings").at("state") == "ready");
  const auto unknown = bench.predictions("other").at("data").at("prediction").at("next_call");
  CHECK_FALSE(unknown.contains("calls"));
  CHECK(bench.predictions("s19") == bench.predictions("s19"));
}

TEST_CASE("the network is used once it beats counting") {
  std::mt19937 random(12);
  std::vector<repository::Step> steps;
  std::int64_t time = 0;
  for (int session = 0; session < 70; ++session) {
    const std::string secret = random() % 2 == 0 ? "a" : "b";
    steps.push_back(tests::callStep("start " + secret, "s" + std::to_string(session), ++time));
    for (int i = 0; i < 30; ++i) {
      steps.push_back(tests::callStep(i % 5 != 4 ? "shared" + std::to_string(i % 5) : "finish " + secret, "s" + std::to_string(session), ++time));
    }
  }
  Bench bench;
  bench.repository.saveSteps({steps, {}});
  bench.learner.train([] { return true; });
  bench.learner.learn();
  const auto status = bench.predictions().at("data").at("current_status").at("next_call");
  CAPTURE(status.dump());
  CHECK(status.at("state") == "ready");
  CHECK(status.at("method") == "rwkv_7");
  CHECK(status.at("rwkv_7").at("state") == "ready");
  CHECK_FALSE(bench.predictions().at("data").at("prediction").at("next_call").at("calls").empty());
}

TEST_CASE("random failures give no warnings") {
  Bench bench;
  bench.repository.saveSteps({randomWork({60, 40, 11}), {}});
  bench.learner.train([] { return true; });
  bench.learner.learn();
  const auto answer = bench.predictions().at("data");
  for (const char* feature : {"failure", "waste"}) {
    CAPTURE(feature);
    CHECK(answer.at("current_status").at(feature).at("warnings").at("state") == "learning");
    CHECK(answer.at("prediction").at(feature).at("warnings").empty());
  }
  CHECK(answer.at("current_status").at("next_call").at("method") == "counting");
}

TEST_CASE("trees warn when a failure depends on what happened before") {
  std::vector<repository::Step> steps;
  std::mt19937 random(6);
  std::int64_t time = 0;
  for (int session = 0; session < 80; ++session) {
    std::string previous;
    for (int i = 0; i < 30; ++i) {
      const std::string name = random() % 2 == 0 ? "deploy" : "tool" + std::to_string(random() % 4);
      auto step = tests::callStep(name, "s" + std::to_string(session), ++time);
      step.outcome = !(name == "deploy" && previous == "tool1" && random() % 20 != 0);
      previous = name;
      steps.push_back(step);
    }
  }
  Bench bench;
  bench.repository.saveSteps({steps, {}});
  bench.learner.train([] { return true; });
  bench.learner.learn();
  const auto status = bench.predictions().at("data").at("current_status").at("failure");
  CHECK(status.at("method") == "lightgbm");
  CHECK(status.at("warnings").at("right").get<double>() >= 0.7 * status.at("warnings").at("checked").get<double>());
}

TEST_CASE("off-track sessions are flagged") {
  std::mt19937 random(8);
  std::vector<repository::Step> steps;
  std::int64_t time = 0;
  for (int session = 0; session < 60; ++session) {
    const bool goesWrong = session % 5 == 4;
    for (int i = 0; i < 50; ++i) {
      static const char* normal[] = {"Read", "Edit", "Bash go test"};
      const bool isWrong = goesWrong && i >= 20;
      auto step = tests::callStep(isWrong ? "odd" + std::to_string(random() % 12) : normal[i % 3], "s" + std::to_string(session), ++time);
      step.outcome = isWrong ? random() % 2 == 0 : random() % 25 != 0;
      steps.push_back(step);
    }
  }
  Bench bench;
  bench.repository.saveSteps({steps, {}});
  bench.learner.learn();
  const auto wrong = bench.predictions("s59").at("data");
  CHECK(wrong.at("current_status").at("off_track").at("state") == "ready");
  CHECK(wrong.at("prediction").at("off_track").at("is_off_track") == true);
  CHECK(bench.predictions("s58").at("data").at("prediction").at("off_track").at("is_off_track") == false);
}

TEST_CASE("tasks are grouped, names stay the same and similar work is found") {
  static const char* goals[3][5] = {{"fix the failing login test", "repair broken sign-in unit test", "make the login test pass", "find out why the sign-in test fails", "fix login test assertion"},
                                    {"write documentation for the api", "update the api documentation page", "document the new api endpoint", "improve api docs wording", "add examples to the api documentation"},
                                    {"deploy the server to production", "release the server to production", "roll out the new server version", "ship the server release", "deploy server version two"}};
  static const char* tools[3][2] = {{"Bash go test", "Edit"}, {"Write", "WebFetch"}, {"Bash kubectl apply", "Bash docker push"}};
  std::mt19937 random(3);
  const auto work = [&](int start, int end) {
    std::vector<repository::Step> steps;
    for (int task = start; task < end; ++task) {
      const auto kind = random() % 3;
      const std::string goal = std::string(goals[kind][random() % 5]) + " number " + std::to_string(task);
      for (int i = 0; i < 4; ++i) {
        auto step = tests::callStep(tools[kind][i % 2], "s" + std::to_string(task), task * 10 + i);
        step.goal = goal;
        steps.push_back(step);
      }
    }
    return steps;
  };
  Bench bench;
  bench.repository.saveSteps({work(0, 90), {}});
  bench.learner.learn();
  const auto first = bench.predictions().at("data");
  REQUIRE(first.at("current_status").at("task_grouping").at("state") == "ready");
  const auto groups = first.at("prediction").at("task_grouping").at("groups");
  CHECK(groups.size() >= 3);
  CHECK(groups.size() <= 5);
  for (const auto& group : groups) {
    std::set<std::string> topics;
    for (const auto& goal : group.at("latest_goals")) {
      const auto text = goal.get<std::string>();
      topics.insert(text.find("test") != std::string::npos ? "test" : text.find("server") != std::string::npos ? "server" : "docs");
    }
    CHECK(topics.size() == 1);
  }
  const auto similar = first.at("prediction").at("similar_past_work");
  REQUIRE_FALSE(similar.at("tasks").empty());
  const auto topicOf = [](const std::string& text) { return text.find("test") != std::string::npos ? 0 : text.find("server") != std::string::npos ? 1 : 2; };
  for (const auto& task : similar.at("tasks")) {
    CHECK(topicOf(task.at("goal").get<std::string>()) == topicOf(similar.at("goal").get<std::string>()));
  }

  bench.repository.saveSteps({work(90, 120), {}});
  bench.learner.learn();
  const auto later = bench.predictions().at("data").at("prediction").at("task_grouping").at("groups");
  int kept = 0;
  for (const auto& group : later) {
    const auto same = std::find_if(groups.begin(), groups.end(), [&](const utils::Json& old) { return old.at("id") == group.at("id"); });
    if (same != groups.end()) {
      ++kept;
      CHECK(same->at("name") == group.at("name"));
    }
  }
  CHECK(kept >= 3);
}

TEST_CASE("model comparison is right when models differ and careful when they do not") {
  std::mt19937 random(5);
  std::normal_distribution<double> normal;
  int falseAlarms = 0, found = 0, wrong = 0;
  constexpr int rounds = 400;
  for (int round = 0; round < rounds; ++round) {
    std::vector<features::TaskValue> same, different;
    for (int task = 0; task < 120; ++task) {
      const int kind = static_cast<int>(random() % 3), model = 1 + static_cast<int>(random() % 2);
      const double base = 0.1 * kind + 0.15 * normal(random);
      same.push_back({kind, model, base});
      different.push_back({kind, model, base + (model == 2 ? 0.15 : 0)});
    }
    const auto judge = [](const std::vector<features::TaskValue>& values) {
      const auto estimates = features::estimateModels(values);
      return features::chanceThatLower(estimates[0], estimates[1]);
    };
    const double equal = judge(same);
    falseAlarms += equal >= 0.95 || equal <= 0.05;
    const double unequal = judge(different);
    found += unequal >= 0.95;
    wrong += unequal <= 0.05;
  }
  CHECK(falseAlarms <= rounds * 12 / 100);
  CHECK(found >= rounds * 80 / 100);
  CHECK(wrong == 0);
}

TEST_CASE("model advice names the better model only with evidence") {
  std::mt19937 random(2);
  std::vector<repository::Step> steps;
  for (int task = 0; task < 160; ++task) {
    for (int i = 0; i < 5; ++i) {
      auto step = tests::callStep("Bash go test", "s" + std::to_string(task), task * 10 + i);
      step.type = "CLI_CALL";
      step.model = task % 2 == 0 ? "claude-opus" : "claude-haiku";
      step.outcome = random() % 100 >= (task % 2 == 0 ? 5U : 40U);
      steps.push_back(step);
    }
  }
  Bench bench;
  bench.repository.saveSteps({steps, {}});
  bench.learner.learn();
  const auto kinds = bench.predictions().at("data").at("prediction").at("model_advice").at("kinds");
  REQUIRE(kinds.size() == 1);
  CHECK(kinds.front().at("best_model") == "claude-opus");
  CHECK(kinds.front().at("models").size() == 2);
}

TEST_CASE("a feature that crashes again and again is paused, the others go on") {
  Bench bench;
  bench.repository.saveSteps({randomWork({10, 30, 1}), {}});
  for (int i = 0; i < 3; ++i) {
    bench.repository.startFeature(enums::Feature::habits);
    bench.repository.recordCrash();
  }
  bench.learner.learn();
  const auto status = bench.predictions().at("data").at("current_status");
  CHECK(status.at("habits").at("state") == "paused");
  CHECK(status.at("failure").at("state") == "ready");
}

TEST_CASE("learning still works after old steps became counts") {
  Bench bench;
  bench.repository.saveSteps({randomWork({40, 40, 1}), {}});
  bench.repository.forgetOldSteps({800, 1LL << 40});
  bench.learner.train([] { return true; });
  bench.learner.learn();
  CHECK(bench.predictions().at("data").at("current_status").at("failure").at("state") == "ready");
}

TEST_CASE("requests are checked") {
  Bench bench;
  handler::Handler handler(bench.service);
  CHECK(handler.getPredictions("{\"project_id\":\"p\"}").status == 200);
  CHECK(handler.getPredictions("{\"project_id\":\"p\",\"session_id\":null}").status == 200);
  for (const std::string body : {"", "{", "[]", "{}", "{\"project_id\":5}", "{\"project_id\":\"  \"}", "null"}) {
    CAPTURE(body);
    const auto answer = handler.getPredictions(body);
    CHECK(answer.status == 400);
    CHECK_FALSE(utils::fromText(answer.body).at("error").get<std::string>().empty());
  }
  std::mt19937 random(1);
  for (int i = 0; i < 3000; ++i) {
    std::string body = "{\"project_id\":\"p\",\"session_id\":\"s\"}";
    for (int k = 0; k < 3; ++k) {
      body[random() % body.size()] = static_cast<char>(random());
    }
    const int status = handler.getPredictions(body).status;
    CHECK((status == 200 || status == 400));
  }
}
