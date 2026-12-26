#pragma once

#include <filesystem>
#include <functional>

#include "features/context.hpp"
#include "repository/repository.hpp"
#include "system/stop.hpp"

namespace intelligence::learner {

inline constexpr const char* learnedStep = "learned_step_id";
inline constexpr const char* learnedModels = "learned_models_version";
inline constexpr const char* trainedStep = "trained_step_id";
inline constexpr const char* modelsVersion = "models_version";
inline constexpr const char* learnedAt = "learned_at_us";

struct Limits {
  std::int64_t maxSteps = 200000;
  std::int64_t maxBytes = 300LL << 20;
};

class Learner {
 public:
  Learner(repository::Repository& repository, std::filesystem::path folder, const system::Stop& stop, Limits limits = {});

  void learn();
  void train(const std::function<bool()>& mayUseComputer);

 private:
  features::Context contextFor(const dataset::Dataset& data, bool mayTrain);

  repository::Repository& repository_;
  std::filesystem::path folder_;
  const system::Stop& stop_;
  Limits limits_;
  model_store::ModelStore models_;
};

}
