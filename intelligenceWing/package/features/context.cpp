#include "features/context.hpp"

#include <algorithm>

#include "files/files.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr std::size_t maxSessionsPerProject = 50;

}

enums::State Context::previous(enums::Feature feature) const {
  const auto state = previousStates.find(feature);
  return state == previousStates.end() ? enums::State::learning : state->second;
}

std::vector<ServedSession> sessionsToServe(const dataset::Dataset& data) {
  struct Seen {
    int last = -1;
    int sequence = -1;
    bool isMain = false;
  };
  std::map<std::pair<int, int>, Seen> seen;
  for (int i = 0; i < static_cast<int>(data.steps.size()); ++i) {
    const auto& step = data.steps[static_cast<std::size_t>(i)];
    Seen& session = seen[{step.project, step.session}];
    const bool isMain = data.isMainSequence[static_cast<std::size_t>(step.sequence)];
    session.last = i;
    if (isMain || !session.isMain) {
      session.sequence = step.sequence;
      session.isMain = isMain;
    }
  }
  std::map<int, std::vector<std::pair<int, ServedSession>>> byProject;
  for (const auto& [key, session] : seen) {
    byProject[key.first].push_back({-session.last, {key.first, key.second, session.sequence, false}});
  }
  std::vector<ServedSession> served;
  for (auto& [project, sessions] : byProject) {
    std::sort(sessions.begin(), sessions.end(), [](const auto& a, const auto& b) { return a.first < b.first; });
    for (std::size_t i = 0; i < std::min(sessions.size(), maxSessionsPerProject); ++i) {
      sessions[i].second.isLatest = i == 0;
      served.push_back(sessions[i].second);
    }
  }
  return served;
}

void addForSession(repository::FeatureOutcome& outcome, const Context& context, const ServedSession& served, const utils::Json& data) {
  utils::Json saved = data;
  saved["session_id"] = context.data.sessions.at(served.session);
  outcome.results.push_back({context.data.projects.at(served.project), context.data.sessions.at(served.session), saved});
  if (served.isLatest) {
    outcome.results.push_back({context.data.projects.at(served.project), "", std::move(saved)});
  }
}

std::optional<std::vector<float>> embeddingOf(Context& context, std::unique_ptr<embedding::TextEmbedder>& embedder, const std::string& text) {
  const std::uint64_t hash = utils::hashOf(text);
  if (auto known = context.repository.embedding(hash)) {
    return known;
  }
  if (context.keepGoing && !context.keepGoing()) {
    return std::nullopt;
  }
  if (!embedder) {
    embedder = std::make_unique<embedding::TextEmbedder>(files::unpack(context.filesFolder, "bge-small-en-v1.5-q8_0.gguf", files::languageModel()), context.threads);
  }
  auto vector = embedder->embed(text);
  context.repository.saveEmbedding(hash, vector);
  return vector;
}

}
