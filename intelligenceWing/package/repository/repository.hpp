#pragma once

#include <filesystem>
#include <functional>
#include <memory>
#include <mutex>
#include <optional>
#include <string>
#include <vector>

#include "repository/database.hpp"
#include "repository/models.hpp"

namespace intelligence::repository {

struct SaveStepsParams {
  std::vector<Step> steps;
  std::vector<RejectedEvent> rejected;
};

struct GetResultsParams {
  std::string projectID;
  std::string sessionID;
};

struct ForgetOldStepsParams {
  std::int64_t maxSteps = 0;
  std::int64_t maxBytes = 0;
};

class Repository {
 public:
  explicit Repository(const std::filesystem::path& path);

  std::string consumerName();

  int noteAttempt(std::int64_t position);
  void clearAttempts();
  void saveSteps(const SaveStepsParams& params);
  void forEachStep(const std::function<void(const Step&)>& work);
  std::int64_t lastStepID();
  std::int64_t countSteps();
  std::int64_t countRejected();
  void forgetOldSteps(const ForgetOldStepsParams& params);
  std::vector<OldTransition> oldTransitions();
  std::vector<OldOutcome> oldOutcomes();

  void saveOutcome(const FeatureOutcome& outcome);
  std::vector<FeatureState> featureStates();
  std::vector<std::pair<enums::Feature, Result>> results(const GetResultsParams& params);

  void startFeature(enums::Feature feature);
  void finishFeature(enums::Feature feature);
  void clearRunningFeatures();
  void recordCrash();
  int recentCrashes(enums::Feature feature);

  std::int64_t number(const std::string& name);
  void saveNumber(const std::string& name, std::int64_t value);

  void saveModelFile(const ModelFile& file);
  std::vector<ModelFile> modelFiles(const std::string& name);
  std::vector<std::string> removeOldModelFiles(const std::string& name);

  std::optional<std::vector<float>> embedding(std::uint64_t textHash);
  void saveEmbedding(std::uint64_t textHash, const std::vector<float>& vector);

  std::vector<TaskGroup> taskGroups();
  std::vector<GroupMember> groupMembers();
  void saveGroups(const std::vector<TaskGroup>& groups, const std::vector<GroupMember>& members);

 private:
  void prepareTables();
  void compactPages();

  std::recursive_mutex mutex_;
  Database database_;
  std::string consumerName_;
};

}
