#include <doctest.h>

#include <atomic>
#include <fstream>
#include <thread>
#include <vector>

#include "normalization/normalization.hpp"
#include "utils/file_utils.hpp"
#include "utils/json_utils.hpp"
#include "utils/time_utils.hpp"
#include "helpers.hpp"

using namespace intelligence;

TEST_CASE("timestamps are read exactly") {
  CHECK(utils::timestampToMicroseconds("1970-01-01T00:00:01Z") == 1'000'000);
  CHECK(utils::timestampToMicroseconds("2026-12-26T14:30:15.123456789Z") == 1798295415123456);
  CHECK(utils::timestampToMicroseconds("2026-12-26T20:00:15.5+05:30") == 1798295415500000);
  CHECK(utils::microsecondsToTimestamp(1798295415123456) == "2026-12-26T14:30:15.123456Z");
  for (const char* broken : {"", "2026", "2026-13-01T00:00:00Z", "2026-02-30T00:00:00Z", "2026-01-01T25:00:00Z", "2026-01-01T00:00:00", "2026-01-01T00:00:00.Z", "2026-01-01T00:00:00Zx", "2026-01-01T00:00:00+0530"}) {
    CAPTURE(broken);
    CHECK_FALSE(utils::timestampToMicroseconds(broken).has_value());
  }
}

TEST_CASE("texts are cut between characters") {
  CHECK(utils::shorten("abc", 5) == "abc");
  CHECK(utils::shorten("a\xC3\xA9", 2) == "a");
  CHECK(utils::shorten("\xF0\x9F\x98\x80", 3).empty());
}

TEST_CASE("json survives broken text and refuses deep nesting") {
  CHECK_NOTHROW(utils::toText(utils::Json{{"a", "\xFF\xFE"}}));
  CHECK_THROWS(utils::fromText("{"));
  CHECK_THROWS(utils::fromText(std::string(100000, '[')));
  CHECK_THROWS(utils::fromText(std::string(5000, '[') + std::string(5000, ']')));
  CHECK(utils::fromText("{\"a\":[1,2]}").at("a").size() == 2);
}

TEST_CASE("command names are found") {
  using normalization::commandName;
  CHECK(commandName("go test ./...") == "go test");
  CHECK(commandName("cd /tmp && go test ./...") == "go test");
  CHECK(commandName("CGO_ENABLED=0 go build -o x .") == "go build");
  CHECK(commandName("git -C /tmp status") == "git");
  CHECK(commandName("/usr/bin/grep -rn 'a b' .") == "grep");
  CHECK(commandName("ls -la | head") == "ls");
  CHECK(commandName("\"$HOME/my tool\" run").empty());
  CHECK(commandName("sudo docker ps") == "docker ps");
  CHECK(commandName("cd /tmp") == "cd");
  CHECK(commandName("").empty());
  CHECK(commandName("'unclosed").empty() == false);
  CHECK(commandName("python3 - <<'E'\nprint(1)\nE") == "python3");
}

TEST_CASE("model names lose their release") {
  using normalization::modelName;
  CHECK(modelName("claude-haiku-4-5-20251001") == "claude-haiku-4-5");
  CHECK(modelName("us.anthropic.claude-opus-4-6-v1:0") == "claude-opus-4-6");
  CHECK(modelName("claude-opus-5-6[1m]") == "claude-opus-5-6");
  CHECK(modelName("Claude-Sonnet-latest") == "claude-sonnet");
  CHECK(modelName("claude-sonnet-4@20250514") == "claude-sonnet-4");
  CHECK(modelName("<synthetic>").empty());
}

TEST_CASE("call names keep no private details") {
  using normalization::callName;
  CHECK(callName("CLI_CALL", "Bash", {{"command", "cat /secret/file"}}) == "Bash cat");
  CHECK(callName("FILE_READ", "Read", {{"file_path", "/secret/file"}}) == "Read");
  CHECK(callName("SUBAGENT_CALL", "Agent", {{"subagent_type", "Explore"}}) == "Agent Explore");
  CHECK(callName("CLI_CALL", "Bash", {{"command", 5}}) == "Bash");
}

TEST_CASE("files are replaced completely") {
  const tests::TemporaryFolder folder;
  const auto path = folder.path() / "file";
  utils::writeFileSafely(path, "one");
  utils::writeFileSafely(path, std::string("two\0three", 9));
  CHECK(utils::readFile(path) == std::string("two\0three", 9));
  std::vector<std::thread> writers;
  std::atomic<int> problems = 0;
  for (int writer = 0; writer < 8; ++writer) {
    writers.emplace_back([&, writer] {
      for (int i = 0; i < 30; ++i) {
        try {
          utils::writeFileSafely(path, std::string(1000, static_cast<char>('a' + writer)));
        } catch (const std::exception&) {
          ++problems;
        }
      }
    });
  }
  for (auto& writer : writers) {
    writer.join();
  }
  CHECK(problems == 0);
  const std::string content = utils::readFile(path);
  CHECK(content == std::string(1000, content.front()));
  CHECK(std::distance(std::filesystem::directory_iterator(folder.path()), {}) == 1);
  std::ofstream(folder.path() / "left.tmp") << "x";
  utils::removeTemporaryFiles(folder.path());
  utils::removeTemporaryFiles(folder.path() / "missing");
  CHECK(std::distance(std::filesystem::directory_iterator(folder.path()), {}) == 1);
}
