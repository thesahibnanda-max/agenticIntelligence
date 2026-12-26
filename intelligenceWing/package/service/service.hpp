#pragma once

#include "dto/dto.hpp"
#include "repository/repository.hpp"

namespace intelligence::service {

class Service {
 public:
  explicit Service(repository::Repository& repository) : repository_(repository) {}

  dto::GetPredictionsResponse getPredictions(const dto::GetPredictionsRequest& request);

 private:
  repository::Repository& repository_;
};

}
