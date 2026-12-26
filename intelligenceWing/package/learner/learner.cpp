#include "learner/learner.hpp"

#include <array>

#include "system/log.hpp"
#include "system/machine.hpp"
#include "utils/time_utils.hpp"

namespace intelligence::learner {

namespace {

constexpr int maxCrashes = 3;

using Compute = repository::FeatureOutcome (*)(features::Context&);

struct Part {
  enums::Feature feature;
  Compute compute;
};

constexpr std::array<Part, 8> parts{{{enums::Feature::nextCall, features::nextCall},
                                     {enums::Feature::failure, features::failure},
                                     {enums::Feature::waste, features::waste},
                                     {enums::Feature::offTrack, features::offTrack},
                                     {enums::Feature::habits, features::habits},
                                     {enums::Feature::taskGrouping, features::taskGrouping},
                                     {enums::Feature::similarPastWork, features::similarPastWork},
                                     {enums::Feature::modelAdvice, features::modelAdvice}}};

constexpr std::array<Part, 4> trainedParts{{{enums::Feature::nextCall, features::nextCall}, {enums::Feature::failure, features::failure}, {enums::Feature::waste, features::waste}, {enums::Feature::similarPastWork, features::similarPastWork}}};

repository::FeatureOutcome pausedOutcome(enums::Feature feature, const std::string& reason) {
  repository::FeatureOutcome outcome;
  outcome.state.feature = feature;
  outcome.state.state = enums::State::paused;
  outcome.state.needed = {{"remarks", reason}};
  return outcome;
}

}

Learner::Learner(repository::Repository& repository, std::filesystem::path folder, const system::Stop& stop, Limits limits) : repository_(repository), folder_(std::move(folder)), stop_(stop), limits_(limits), models_(folder_ / "models", repository) {}

features::Context Learner::contextFor(const dataset::Dataset& data, bool mayTrain) {
  features::Context context{data, repository_, models_, folder_ / "files", mayTrain, mayTrain ? system::trainingThreads() : 1, [this] { return !stop_.isRequested(); }, features::sessionsToServe(data), {}, {}, {}};
  context.surprises.assign(data.steps.size(), -1);
  for (const auto& state : repository_.featureStates()) {
    context.previousStates[state.feature] = state.state;
  }
  return context;
}

void Learner::learn() {
  repository_.clearRunningFeatures();
  repository_.forgetOldSteps({limits_.maxSteps, limits_.maxBytes});
  const std::int64_t lastStep = repository_.lastStepID();
  const std::int64_t models = repository_.number(modelsVersion);
  const auto data = dataset::load(repository_);
  auto context = contextFor(data, false);
  for (const auto& part : parts) {
    if (stop_.isRequested()) {
      return;
    }
    if (repository_.recentCrashes(part.feature) >= maxCrashes) {
      repository_.saveOutcome(pausedOutcome(part.feature, "it stopped unexpectedly several times and is tried again after a day"));
      continue;
    }
    repository_.startFeature(part.feature);
    try {
      const auto outcome = part.compute(context);
      repository_.saveOutcome(outcome);
      context.previousStates[part.feature] = outcome.state.state;
    } catch (const repository::DatabaseError&) {
      throw;
    } catch (const std::exception& error) {
      if (stop_.isRequested()) {
        repository_.clearRunningFeatures();
        return;
      }
      system::log(std::string(enums::nameOf(part.feature)) + " failed: " + error.what());
      repository_.saveOutcome(pausedOutcome(part.feature, "it failed and is tried again with the next events"));
    }
    repository_.finishFeature(part.feature);
  }
  repository_.saveNumber(learnedModels, models);
  repository_.saveNumber(learnedAt, utils::nowMicroseconds());
  repository_.saveNumber(learnedStep, lastStep);
}

void Learner::train(const std::function<bool()>& mayUseComputer) {
  const std::int64_t lastStep = repository_.lastStepID();
  const auto data = dataset::load(repository_);
  auto context = contextFor(data, true);
  context.keepGoing = [&] { return !stop_.isRequested() && mayUseComputer() && !stop_.isRequested(); };
  for (const auto& part : trainedParts) {
    if (!context.keepGoing()) {
      return;
    }
    try {
      part.compute(context);
    } catch (const repository::DatabaseError&) {
      throw;
    } catch (const std::exception& error) {
      system::log("training " + std::string(enums::nameOf(part.feature)) + " failed: " + error.what());
    }
  }
  if (!stop_.isRequested()) {
    repository_.saveNumber(trainedStep, lastStep);
    repository_.saveNumber(modelsVersion, repository_.number(modelsVersion) + 1);
  }
}

}
