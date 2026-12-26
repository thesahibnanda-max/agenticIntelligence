#include "repository/repository.hpp"

#include <algorithm>
#include <cstring>
#include <map>
#include <random>

#include "utils/text_utils.hpp"
#include "utils/time_utils.hpp"

namespace intelligence::repository {

namespace {

constexpr int schemaVersion = 1;
constexpr std::int64_t maxRejectedEvents = 1000;
constexpr std::int64_t maxEmbeddings = 20000;
constexpr std::int64_t crashMemoryUs = 24LL * 3600 * 1'000'000;
constexpr double forgottenShare = 0.1;
constexpr std::int64_t unhelpfulLimit = 25;

constexpr const char* createTables = R"(
CREATE TABLE steps (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  event_id TEXT NOT NULL UNIQUE,
  session_id TEXT NOT NULL,
  agent_id TEXT NOT NULL,
  turn_id TEXT NOT NULL,
  project_id TEXT NOT NULL,
  kind INTEGER NOT NULL,
  type TEXT NOT NULL,
  name TEXT NOT NULL,
  input_hash INTEGER NOT NULL,
  changed_file_hash INTEGER NOT NULL,
  started_at_us INTEGER NOT NULL,
  time_taken_ms INTEGER NOT NULL,
  outcome INTEGER NOT NULL,
  usefulness INTEGER NOT NULL,
  model TEXT NOT NULL,
  effort TEXT NOT NULL,
  goal TEXT NOT NULL
) STRICT;
CREATE INDEX idx_steps_started ON steps (started_at_us, id);
CREATE TABLE attempts (position INTEGER PRIMARY KEY, attempts INTEGER NOT NULL) STRICT;
CREATE TABLE rejected_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  position INTEGER NOT NULL,
  event_id TEXT NOT NULL,
  reason TEXT NOT NULL,
  created_at_us INTEGER NOT NULL
) STRICT;
CREATE TABLE old_transitions (
  before_previous TEXT NOT NULL,
  previous TEXT NOT NULL,
  next TEXT NOT NULL,
  count INTEGER NOT NULL,
  PRIMARY KEY (before_previous, previous, next)
) STRICT, WITHOUT ROWID;
CREATE TABLE old_outcomes (
  project_id TEXT NOT NULL,
  name TEXT NOT NULL,
  calls INTEGER NOT NULL,
  failed INTEGER NOT NULL,
  scored INTEGER NOT NULL,
  wasted INTEGER NOT NULL,
  PRIMARY KEY (project_id, name)
) STRICT, WITHOUT ROWID;
CREATE TABLE features (
  feature TEXT PRIMARY KEY,
  state TEXT NOT NULL DEFAULT 'learning',
  method TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT '{}',
  needed TEXT NOT NULL DEFAULT 'null',
  updated_at_us INTEGER NOT NULL DEFAULT 0,
  is_running INTEGER NOT NULL DEFAULT 0,
  crashes INTEGER NOT NULL DEFAULT 0,
  crashed_at_us INTEGER NOT NULL DEFAULT 0
) STRICT, WITHOUT ROWID;
CREATE TABLE results (
  feature TEXT NOT NULL,
  project_id TEXT NOT NULL,
  session_id TEXT NOT NULL,
  data TEXT NOT NULL,
  PRIMARY KEY (feature, project_id, session_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE model_files (
  name TEXT NOT NULL,
  version INTEGER NOT NULL,
  file TEXT NOT NULL,
  hash INTEGER NOT NULL,
  trained_steps INTEGER NOT NULL,
  checks TEXT NOT NULL,
  PRIMARY KEY (name, version)
) STRICT, WITHOUT ROWID;
CREATE TABLE embeddings (text_hash INTEGER PRIMARY KEY, vector BLOB NOT NULL, created_at_us INTEGER NOT NULL) STRICT;
CREATE TABLE task_groups (id INTEGER PRIMARY KEY, name TEXT NOT NULL) STRICT;
CREATE TABLE task_group_members (task_key TEXT PRIMARY KEY, group_id INTEGER NOT NULL) STRICT, WITHOUT ROWID;
CREATE TABLE numbers (name TEXT PRIMARY KEY, value INTEGER NOT NULL) STRICT, WITHOUT ROWID;
CREATE TABLE meta (database_id TEXT NOT NULL) STRICT;
)";

std::string newDatabaseID() {
  std::random_device random;
  const auto part = [&] { return (static_cast<std::uint64_t>(random()) << 32) | random(); };
  return utils::toHex(part()) + utils::toHex(part());
}

std::int64_t toSigned(std::uint64_t value) {
  return static_cast<std::int64_t>(value);
}

}

Repository::Repository(const std::filesystem::path& path) : database_(path, Database::Mode::create) {
  database_.run("PRAGMA auto_vacuum = INCREMENTAL; PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA journal_size_limit = 16777216; PRAGMA foreign_keys = ON;");
  prepareTables();
}

void Repository::prepareTables() {
  database_.inTransaction([&] {
    auto readVersion = database_.prepare("PRAGMA user_version");
    readVersion.next();
    const std::int64_t version = readVersion.number(0);
    readVersion.reset();
    if (version > schemaVersion) {
      throw DatabaseError("intelligence database has version " + std::to_string(version) + " but this program only knows " + std::to_string(schemaVersion) + ": update the program");
    }
    if (version == 0) {
      auto countTables = database_.prepare("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'");
      countTables.next();
      if (countTables.number(0) > 0) {
        throw DatabaseError("file is not an intelligence database");
      }
      countTables.reset();
      database_.run(createTables);
      database_.prepare("INSERT INTO meta (database_id) VALUES (?)").bind(newDatabaseID()).run();
      auto addFeature = database_.prepare("INSERT INTO features (feature) VALUES (?)");
      for (const auto feature : enums::allFeatures) {
        addFeature.bind(enums::nameOf(feature)).run();
      }
      database_.run("PRAGMA user_version = 1");
    }
    auto readID = database_.prepare("SELECT database_id FROM meta");
    if (!readID.next()) {
      throw DatabaseError("read database id: not found");
    }
    consumerName_ = "intelligenceWing-" + readID.text(0);
  });
}

std::string Repository::consumerName() {
  return consumerName_;
}

int Repository::noteAttempt(std::int64_t position) {
  const std::lock_guard lock(mutex_);
  int attempts = 0;
  database_.inTransaction([&] {
    database_.prepare("INSERT INTO attempts (position, attempts) VALUES (?, 1) ON CONFLICT (position) DO UPDATE SET attempts = attempts + 1").bind(position).run();
    auto read = database_.prepare("SELECT attempts FROM attempts WHERE position = ?");
    read.bind(position).next();
    attempts = static_cast<int>(read.number(0));
  });
  return attempts;
}

void Repository::clearAttempts() {
  const std::lock_guard lock(mutex_);
  database_.run("DELETE FROM attempts");
}

void Repository::saveSteps(const SaveStepsParams& params) {
  const std::lock_guard lock(mutex_);
  database_.inTransaction([&] {
    auto insert = database_.prepare(R"(INSERT INTO steps (event_id, session_id, agent_id, turn_id, project_id, kind, type, name, input_hash, changed_file_hash, started_at_us, time_taken_ms, outcome, usefulness, model, effort, goal)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (event_id) DO NOTHING)");
    for (const auto& step : params.steps) {
      insert.bind(step.eventID).bind(step.sessionID).bind(step.agentID).bind(step.turnID).bind(step.projectID).bind(static_cast<std::int64_t>(step.kind)).bind(step.type).bind(step.name);
      insert.bind(toSigned(step.inputHash)).bind(toSigned(step.changedFileHash)).bind(step.startedAtUs).bind(step.timeTakenMs).bind(static_cast<std::int64_t>(step.outcome)).bind(static_cast<std::int64_t>(step.usefulness));
      insert.bind(step.model).bind(step.effort).bind(step.goal).run();
    }
    auto reject = database_.prepare("INSERT INTO rejected_events (position, event_id, reason, created_at_us) SELECT ?1, ?2, ?3, ?4 WHERE NOT EXISTS (SELECT 1 FROM rejected_events WHERE position = ?1)");
    for (const auto& event : params.rejected) {
      reject.bind(event.position).bind(event.eventID).bind(event.reason).bind(utils::nowMicroseconds()).run();
    }
    if (!params.rejected.empty()) {
      database_.prepare("DELETE FROM rejected_events WHERE id <= (SELECT MAX(id) FROM rejected_events) - ?").bind(maxRejectedEvents).run();
    }
    database_.run("DELETE FROM attempts");
  });
}

void Repository::forEachStep(const std::function<void(const Step&)>& work) {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT id, event_id, session_id, agent_id, turn_id, project_id, kind, type, name, input_hash, changed_file_hash, started_at_us, time_taken_ms, outcome, usefulness, model, effort, goal FROM steps ORDER BY started_at_us, id");
  while (query.next()) {
    Step step;
    step.id = query.number(0);
    step.eventID = query.text(1);
    step.sessionID = query.text(2);
    step.agentID = query.text(3);
    step.turnID = query.text(4);
    step.projectID = query.text(5);
    step.kind = static_cast<enums::StepKind>(query.number(6));
    step.type = query.text(7);
    step.name = query.text(8);
    step.inputHash = static_cast<std::uint64_t>(query.number(9));
    step.changedFileHash = static_cast<std::uint64_t>(query.number(10));
    step.startedAtUs = query.number(11);
    step.timeTakenMs = query.number(12);
    step.outcome = static_cast<int>(query.number(13));
    step.usefulness = static_cast<int>(query.number(14));
    step.model = query.text(15);
    step.effort = query.text(16);
    step.goal = query.text(17);
    work(step);
  }
}

std::int64_t Repository::lastStepID() {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT COALESCE(MAX(id), 0) FROM steps");
  query.next();
  return query.number(0);
}

std::int64_t Repository::countSteps() {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT COUNT(*) FROM steps");
  query.next();
  return query.number(0);
}

std::int64_t Repository::countRejected() {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT COUNT(*) FROM rejected_events");
  query.next();
  return query.number(0);
}

void Repository::forgetOldSteps(const ForgetOldStepsParams& params) {
  const std::lock_guard lock(mutex_);
  const std::int64_t count = countSteps();
  auto readSize = database_.prepare("SELECT (SELECT page_count FROM pragma_page_count) * (SELECT page_size FROM pragma_page_size)");
  readSize.next();
  const bool isTooBig = readSize.number(0) > params.maxBytes;
  readSize.reset();
  if (count == 0 || (count <= params.maxSteps && !isTooBig)) {
    return;
  }
  const std::int64_t wanted = std::max<std::int64_t>(count - params.maxSteps, 0) + static_cast<std::int64_t>(static_cast<double>(std::min(count, params.maxSteps)) * forgottenShare) + 1;

  database_.inTransaction([&] {
    std::map<std::pair<std::string, std::string>, std::pair<std::string, std::string>> before;
    std::map<std::vector<std::string>, std::int64_t> transitions;
    std::map<std::pair<std::string, std::string>, OldOutcome> outcomes;
    std::vector<std::int64_t> forgotten;
    auto query = database_.prepare("SELECT id, session_id, agent_id, project_id, kind, name, outcome, usefulness FROM steps ORDER BY started_at_us, id LIMIT ?");
    query.bind(wanted);
    while (query.next()) {
      forgotten.push_back(query.number(0));
      const std::string name = query.text(5);
      auto& [beforePrevious, previous] = before[{query.text(1), query.text(2)}];
      if (!previous.empty()) {
        ++transitions[{beforePrevious, previous, name}];
      }
      beforePrevious = previous;
      previous = name;
      if (static_cast<enums::StepKind>(query.number(4)) == enums::StepKind::call) {
        auto& outcome = outcomes[{query.text(3), name}];
        ++outcome.calls;
        outcome.failed += query.number(6) == 0;
        outcome.scored += query.number(7) >= 0;
        outcome.wasted += query.number(7) >= 0 && query.number(7) <= unhelpfulLimit;
      }
    }
    query.reset();

    auto addTransition = database_.prepare("INSERT INTO old_transitions (before_previous, previous, next, count) VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET count = count + excluded.count");
    for (const auto& [names, times] : transitions) {
      addTransition.bind(names[0]).bind(names[1]).bind(names[2]).bind(times).run();
    }
    auto addOutcome = database_.prepare("INSERT INTO old_outcomes (project_id, name, calls, failed, scored, wasted) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET calls = calls + excluded.calls, failed = failed + excluded.failed, scored = scored + excluded.scored, wasted = wasted + excluded.wasted");
    for (const auto& [key, outcome] : outcomes) {
      addOutcome.bind(key.first).bind(key.second).bind(outcome.calls).bind(outcome.failed).bind(outcome.scored).bind(outcome.wasted).run();
    }
    auto remove = database_.prepare("DELETE FROM steps WHERE id = ?");
    for (const std::int64_t id : forgotten) {
      remove.bind(id).run();
    }
    database_.prepare("DELETE FROM embeddings WHERE text_hash NOT IN (SELECT text_hash FROM embeddings ORDER BY created_at_us DESC LIMIT ?)").bind(maxEmbeddings).run();
  });
  compactPages();
}

void Repository::compactPages() {
  auto vacuum = database_.prepare("PRAGMA incremental_vacuum");
  vacuum.run();
  database_.run("PRAGMA wal_checkpoint(TRUNCATE)");
}

std::vector<OldTransition> Repository::oldTransitions() {
  const std::lock_guard lock(mutex_);
  std::vector<OldTransition> transitions;
  auto query = database_.prepare("SELECT before_previous, previous, next, count FROM old_transitions");
  while (query.next()) {
    transitions.push_back({query.text(0), query.text(1), query.text(2), query.number(3)});
  }
  return transitions;
}

std::vector<OldOutcome> Repository::oldOutcomes() {
  const std::lock_guard lock(mutex_);
  std::vector<OldOutcome> outcomes;
  auto query = database_.prepare("SELECT project_id, name, calls, failed, scored, wasted FROM old_outcomes");
  while (query.next()) {
    outcomes.push_back({query.text(0), query.text(1), query.number(2), query.number(3), query.number(4), query.number(5)});
  }
  return outcomes;
}

void Repository::saveOutcome(const FeatureOutcome& outcome) {
  const std::lock_guard lock(mutex_);
  database_.inTransaction([&] {
    const std::string_view feature = enums::nameOf(outcome.state.feature);
    database_.prepare("UPDATE features SET state = ?, method = ?, status = ?, needed = ?, updated_at_us = ? WHERE feature = ?")
        .bind(enums::nameOf(outcome.state.state)).bind(outcome.state.method).bind(utils::toText(outcome.state.status)).bind(utils::toText(outcome.state.needed)).bind(utils::nowMicroseconds()).bind(feature).run();
    database_.prepare("DELETE FROM results WHERE feature = ?").bind(feature).run();
    auto insert = database_.prepare("INSERT INTO results (feature, project_id, session_id, data) VALUES (?, ?, ?, ?)");
    for (const auto& result : outcome.results) {
      insert.bind(feature).bind(result.projectID).bind(result.sessionID).bind(utils::toText(result.data)).run();
    }
  });
}

std::vector<FeatureState> Repository::featureStates() {
  const std::lock_guard lock(mutex_);
  std::vector<FeatureState> states;
  auto query = database_.prepare("SELECT state, method, status, needed FROM features WHERE feature = ?");
  for (const auto feature : enums::allFeatures) {
    query.bind(enums::nameOf(feature));
    if (query.next()) {
      states.push_back({feature, enums::stateOf(query.text(0)), query.text(1), utils::fromText(query.text(2)), utils::fromText(query.text(3))});
    }
    query.reset();
  }
  return states;
}

std::vector<std::pair<enums::Feature, Result>> Repository::results(const GetResultsParams& params) {
  const std::lock_guard lock(mutex_);
  std::vector<std::pair<enums::Feature, Result>> results;
  auto query = database_.prepare("SELECT project_id, session_id, data FROM results WHERE feature = ? AND project_id = ? AND session_id IN (?, '') ORDER BY session_id DESC LIMIT 1");
  for (const auto feature : enums::allFeatures) {
    query.bind(enums::nameOf(feature)).bind(params.projectID).bind(params.sessionID);
    if (query.next()) {
      results.emplace_back(feature, Result{query.text(0), query.text(1), utils::fromText(query.text(2))});
    }
    query.reset();
  }
  return results;
}

void Repository::startFeature(enums::Feature feature) {
  const std::lock_guard lock(mutex_);
  database_.prepare("UPDATE features SET is_running = 1 WHERE feature = ?").bind(enums::nameOf(feature)).run();
}

void Repository::finishFeature(enums::Feature feature) {
  const std::lock_guard lock(mutex_);
  database_.prepare("UPDATE features SET is_running = 0, crashes = 0 WHERE feature = ?").bind(enums::nameOf(feature)).run();
}

void Repository::clearRunningFeatures() {
  const std::lock_guard lock(mutex_);
  database_.run("UPDATE features SET is_running = 0 WHERE is_running = 1");
}

void Repository::recordCrash() {
  const std::lock_guard lock(mutex_);
  database_.prepare("UPDATE features SET is_running = 0, crashes = crashes + 1, crashed_at_us = ? WHERE is_running = 1").bind(utils::nowMicroseconds()).run();
}

int Repository::recentCrashes(enums::Feature feature) {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT crashes FROM features WHERE feature = ? AND crashed_at_us > ?");
  query.bind(enums::nameOf(feature)).bind(utils::nowMicroseconds() - crashMemoryUs);
  return query.next() ? static_cast<int>(query.number(0)) : 0;
}

std::int64_t Repository::number(const std::string& name) {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT value FROM numbers WHERE name = ?");
  query.bind(name);
  return query.next() ? query.number(0) : 0;
}

void Repository::saveNumber(const std::string& name, std::int64_t value) {
  const std::lock_guard lock(mutex_);
  database_.prepare("INSERT INTO numbers (name, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value").bind(name).bind(value).run();
}

void Repository::saveModelFile(const ModelFile& file) {
  const std::lock_guard lock(mutex_);
  database_.prepare("INSERT INTO model_files (name, version, file, hash, trained_steps, checks) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET file = excluded.file, hash = excluded.hash, trained_steps = excluded.trained_steps, checks = excluded.checks")
      .bind(file.name).bind(file.version).bind(file.file).bind(toSigned(file.hash)).bind(file.trainedSteps).bind(utils::toText(file.checks)).run();
}

std::vector<ModelFile> Repository::modelFiles(const std::string& name) {
  const std::lock_guard lock(mutex_);
  std::vector<ModelFile> files;
  auto query = database_.prepare("SELECT version, file, hash, trained_steps, checks FROM model_files WHERE name = ? ORDER BY version DESC");
  query.bind(name);
  while (query.next()) {
    files.push_back({name, query.number(0), query.text(1), static_cast<std::uint64_t>(query.number(2)), query.number(3), utils::fromText(query.text(4))});
  }
  return files;
}

std::vector<std::string> Repository::removeOldModelFiles(const std::string& name) {
  const std::lock_guard lock(mutex_);
  std::vector<std::string> removed;
  const auto files = modelFiles(name);
  for (std::size_t i = 2; i < files.size(); ++i) {
    database_.prepare("DELETE FROM model_files WHERE name = ? AND version = ?").bind(name).bind(files[i].version).run();
    removed.push_back(files[i].file);
  }
  return removed;
}

std::optional<std::vector<float>> Repository::embedding(std::uint64_t textHash) {
  const std::lock_guard lock(mutex_);
  auto query = database_.prepare("SELECT vector FROM embeddings WHERE text_hash = ?");
  query.bind(toSigned(textHash));
  if (!query.next()) {
    return std::nullopt;
  }
  const std::string bytes = query.text(0);
  std::vector<float> vector(bytes.size() / sizeof(float));
  std::memcpy(vector.data(), bytes.data(), vector.size() * sizeof(float));
  return vector;
}

void Repository::saveEmbedding(std::uint64_t textHash, const std::vector<float>& vector) {
  const std::lock_guard lock(mutex_);
  database_.prepare("INSERT INTO embeddings (text_hash, vector, created_at_us) VALUES (?, ?, ?) ON CONFLICT DO NOTHING")
      .bind(toSigned(textHash)).bindBytes({reinterpret_cast<const char*>(vector.data()), vector.size() * sizeof(float)}).bind(utils::nowMicroseconds()).run();
}

std::vector<TaskGroup> Repository::taskGroups() {
  const std::lock_guard lock(mutex_);
  std::vector<TaskGroup> groups;
  auto query = database_.prepare("SELECT id, name FROM task_groups ORDER BY id");
  while (query.next()) {
    groups.push_back({query.number(0), query.text(1)});
  }
  return groups;
}

std::vector<GroupMember> Repository::groupMembers() {
  const std::lock_guard lock(mutex_);
  std::vector<GroupMember> members;
  auto query = database_.prepare("SELECT task_key, group_id FROM task_group_members");
  while (query.next()) {
    members.push_back({query.text(0), query.number(1)});
  }
  return members;
}

void Repository::saveGroups(const std::vector<TaskGroup>& groups, const std::vector<GroupMember>& members) {
  const std::lock_guard lock(mutex_);
  database_.inTransaction([&] {
    database_.run("DELETE FROM task_groups; DELETE FROM task_group_members;");
    auto addGroup = database_.prepare("INSERT INTO task_groups (id, name) VALUES (?, ?)");
    for (const auto& group : groups) {
      addGroup.bind(group.id).bind(group.name).run();
    }
    auto addMember = database_.prepare("INSERT INTO task_group_members (task_key, group_id) VALUES (?, ?)");
    for (const auto& member : members) {
      addMember.bind(member.taskKey).bind(member.groupID).run();
    }
  });
}

}
