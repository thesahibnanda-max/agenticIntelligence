#pragma once

#include <filesystem>
#include <functional>
#include <optional>
#include <string>

#include "repository/repository.hpp"

namespace intelligence::model_store {

struct SaveParams {
  std::string name;
  std::string content;
  std::int64_t trainedSteps = 0;
  utils::Json checks = utils::Json::object();
};

class ModelStore {
 public:
  ModelStore(std::filesystem::path folder, repository::Repository& repository) : folder_(std::move(folder)), repository_(repository) {}

  void save(const SaveParams& params);
  std::optional<repository::ModelFile> latest(const std::string& name);
  bool open(const std::string& name, const std::function<void(const std::string&)>& use);

 private:
  std::filesystem::path folder_;
  repository::Repository& repository_;
};

}
