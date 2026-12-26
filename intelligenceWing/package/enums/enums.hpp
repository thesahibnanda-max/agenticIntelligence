#pragma once

#include <array>
#include <string_view>

namespace intelligence::enums {

enum class StepKind { call = 0, prompt = 1 };

enum class Feature { nextCall, failure, waste, offTrack, habits, taskGrouping, similarPastWork, modelAdvice };

inline constexpr std::array allFeatures{Feature::nextCall, Feature::failure, Feature::waste, Feature::offTrack, Feature::habits, Feature::taskGrouping, Feature::similarPastWork, Feature::modelAdvice};

constexpr std::string_view nameOf(Feature feature) {
  switch (feature) {
    case Feature::nextCall:
      return "next_call";
    case Feature::failure:
      return "failure";
    case Feature::waste:
      return "waste";
    case Feature::offTrack:
      return "off_track";
    case Feature::habits:
      return "habits";
    case Feature::taskGrouping:
      return "task_grouping";
    case Feature::similarPastWork:
      return "similar_past_work";
    case Feature::modelAdvice:
      return "model_advice";
  }
  return "";
}

enum class State { learning, ready, paused };

constexpr std::string_view nameOf(State state) {
  switch (state) {
    case State::learning:
      return "learning";
    case State::ready:
      return "ready";
    case State::paused:
      return "paused";
  }
  return "";
}

constexpr State stateOf(std::string_view name) {
  if (name == nameOf(State::ready)) {
    return State::ready;
  }
  return name == nameOf(State::paused) ? State::paused : State::learning;
}

}
