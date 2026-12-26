#pragma once

#include <functional>
#include <map>
#include <utility>
#include <vector>

#include "dataset/dataset.hpp"
#include "embedding/text_embedder.hpp"
#include "enums/enums.hpp"
#include "model_store/model_store.hpp"
#include "repository/repository.hpp"

namespace intelligence::features {

struct Candidate {
  int name = 0;
  double chance = 0;
};

struct ServedSession {
  int project = 0;
  int session = 0;
  int sequence = 0;
  bool isLatest = false;
};

struct Context {
  const dataset::Dataset& data;
  repository::Repository& repository;
  model_store::ModelStore& models;
  std::filesystem::path filesFolder;
  bool mayTrain = false;
  unsigned threads = 1;
  std::function<bool()> keepGoing;

  std::vector<ServedSession> sessions;
  std::map<int, std::vector<Candidate>> candidates;
  std::vector<double> surprises;
  std::map<enums::Feature, enums::State> previousStates;

  enums::State previous(enums::Feature feature) const;
};

std::vector<ServedSession> sessionsToServe(const dataset::Dataset& data);
void addForSession(repository::FeatureOutcome& outcome, const Context& context, const ServedSession& served, const utils::Json& data);
std::optional<std::vector<float>> embeddingOf(Context& context, std::unique_ptr<embedding::TextEmbedder>& embedder, const std::string& text);

repository::FeatureOutcome nextCall(Context& context);
repository::FeatureOutcome failure(Context& context);
repository::FeatureOutcome waste(Context& context);
repository::FeatureOutcome offTrack(Context& context);
repository::FeatureOutcome habits(Context& context);
repository::FeatureOutcome taskGrouping(Context& context);
repository::FeatureOutcome similarPastWork(Context& context);
repository::FeatureOutcome modelAdvice(Context& context);

}
