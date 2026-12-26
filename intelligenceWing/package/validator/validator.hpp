#pragma once

#include <string>

#include "dto/dto.hpp"

namespace intelligence::validator {

std::string problemWith(const dto::Event& event);
std::string problemWith(const dto::GetPredictionsRequest& request);

}
