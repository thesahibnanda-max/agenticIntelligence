#include <algorithm>
#include <cmath>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "rwkv/trainer.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int maxSteps = 60000;
constexpr int minCallsForNetwork = 1000;
constexpr int minNewCalls = 200;
constexpr int minCallsWithoutCounts = 5000;
constexpr std::size_t shownCalls = 5;
constexpr std::string_view modelName = "next_call";

rwkv::Size sizeFor(int calls) {
  if (calls < 5000) {
    return {32, 1};
  }
  if (calls < 15000) {
    return {64, 2};
  }
  return calls < 40000 ? rwkv::Size{96, 3} : rwkv::Size{128, 4};
}

double averageSurprise(const rwkv::Score& score) {
  return score.calls == 0 ? 0 : score.surprise / score.calls;
}

double shareOf(int part, int whole) {
  return whole == 0 ? 0 : static_cast<double>(part) / whole;
}

rwkv::Network trainBest(const Context& context, const rwkv::TrainingData& data, rwkv::StepRange known, int calls) {
  const int cut = known.end - std::max(1, (known.end - known.start) * 15 / 100);
  rwkv::TrainParams params;
  params.size = sizeFor(calls);
  params.learned = {known.start, cut};
  params.checked = {cut, known.end};
  params.threads = context.threads;
  params.keepGoing = context.keepGoing;
  rwkv::Network withCounts = rwkv::train(data, params);
  if (calls < minCallsWithoutCounts) {
    return withCounts;
  }
  params.startsFromCounts = false;
  rwkv::Network alone = rwkv::train(data, params);
  const bool isAloneBetter = averageSurprise(rwkv::scoreOf(alone, data, params.checked)) < averageSurprise(rwkv::scoreOf(withCounts, data, params.checked));
  return isAloneBetter ? std::move(alone) : std::move(withCounts);
}

void trainNetwork(Context& context, int calls) {
  const auto latest = context.models.latest(std::string(modelName));
  if (calls < minCallsForNetwork || (latest && calls - latest->trainedSteps < std::max<std::int64_t>(minNewCalls, latest->trainedSteps / 10))) {
    return;
  }
  int wins = 0;
  utils::Json checks = utils::Json::array();
  for (const auto& window : readiness::lastWindows(context.data)) {
    const rwkv::StepRange known{std::max(0, window.start - maxSteps), window.start};
    const auto data = rwkv::prepare(context.data, {known, window.end, nullptr});
    const auto network = trainBest(context, data, known, calls);
    if (!context.keepGoing()) {
      return;
    }
    const auto score = rwkv::scoreOf(network, data, window);
    const auto counting = rwkv::scoreOfCounting(data, window);
    const auto mostCommon = rwkv::scoreOfMostCommon(data, window);
    const bool isWin = score.firstRight >= counting.firstRight && score.firstRight > mostCommon.firstRight && averageSurprise(score) < averageSurprise(counting);
    wins += isWin;
    checks.push_back({{"calls", score.calls}, {"right", score.firstRight}, {"right_by_counting", counting.firstRight}, {"won", isWin}});
  }
  const int end = static_cast<int>(context.data.steps.size());
  const rwkv::StepRange known{std::max(0, end - maxSteps), end};
  const auto data = rwkv::prepare(context.data, {known, end, nullptr});
  const auto network = trainBest(context, data, known, calls);
  if (context.keepGoing()) {
    context.models.save({std::string(modelName), network.save(), calls, {{"wins", wins}, {"checks", checks}, {"parameters", network.parameterCount()}}});
  }
}

std::vector<Candidate> candidatesFrom(const Context& context, const rwkv::TrainingData& data, const std::vector<double>& chances) {
  double total = 0;
  std::vector<Candidate> candidates;
  for (std::size_t name = 1; name < chances.size(); ++name) {
    if (static_cast<int>(name) != data.userMessage) {
      total += chances[name];
      candidates.push_back({context.data.names.find(data.vocabulary.names[name]), chances[name]});
    }
  }
  std::stable_sort(candidates.begin(), candidates.end(), [](const Candidate& a, const Candidate& b) { return a.chance > b.chance; });
  candidates.resize(std::min(candidates.size(), shownCalls));
  for (auto& candidate : candidates) {
    candidate.chance /= std::max(total, 1e-12);
  }
  return candidates;
}

}

repository::FeatureOutcome nextCall(Context& context) {
  const auto previous = context.previous(enums::Feature::nextCall);
  const int calls = context.data.countCalls();
  if (context.mayTrain) {
    trainNetwork(context, calls);
  }

  const int end = static_cast<int>(context.data.steps.size());
  const rwkv::StepRange known{std::max(0, end - maxSteps), end};
  const auto data = rwkv::prepare(context.data, {known, end, nullptr});
  rwkv::Score all = rwkv::scoreOfCounting(data, known);

  int wins = 0;
  int checked = 0, right = 0, rightOfThree = 0, rightByMostCommon = 0;
  const auto windows = readiness::lastWindows(context.data);
  for (const auto& window : windows) {
    const auto counting = rwkv::scoreOfCounting(data, window);
    const auto mostCommon = rwkv::scoreOfMostCommon(data, window);
    wins += counting.firstRight > mostCommon.firstRight;
    checked += counting.calls;
    right += counting.firstRight;
    rightOfThree += counting.firstThreeRight;
    rightByMostCommon += mostCommon.firstRight;
  }

  repository::FeatureOutcome outcome;
  outcome.state.feature = enums::Feature::nextCall;
  outcome.state.state = readiness::stateAfterChecks(previous, wins);
  outcome.state.method = "counting";

  const auto latest = context.models.latest(std::string(modelName));
  std::vector<rwkv::Network> networks;
  std::vector<rwkv::TrainingData> networkData;
  utils::Json networkStatus{{"state", "learning"}, {"needed", {{"calls_missing", std::max(0, minCallsForNetwork - calls)}, {"checks_to_win", readiness::checkCount}}}};
  if (latest) {
    const int networkWins = latest->checks.value("wins", 0);
    networkStatus["checks_won"] = networkWins;
    networkStatus["checks"] = latest->checks.value("checks", utils::Json::array());
    networkStatus["parameters"] = latest->checks.value("parameters", 0);
    if (networkWins == readiness::checkCount) {
      const bool isOpen = context.models.open(std::string(modelName), [&](const std::string& content) { networks.push_back(rwkv::Network::load(content)); });
      if (isOpen) {
        networkData.push_back(rwkv::prepare(context.data, {known, end, &networks.front().vocabulary()}));
        all = rwkv::scoreOf(networks.front(), networkData.front(), known);
        outcome.state.method = "rwkv_7";
        outcome.state.state = enums::State::ready;
        networkStatus = {{"state", "ready"}, {"checks", latest->checks.at("checks")}, {"parameters", latest->checks.value("parameters", 0)}};
        checked = right = rightByMostCommon = 0;
        for (const auto& check : latest->checks.at("checks")) {
          checked += check.at("calls").get<int>();
          right += check.at("right").get<int>();
        }
        rightOfThree = 0;
      }
    } else {
      networkStatus["remarks"] = "RWKV-7 must beat counting in " + std::to_string(readiness::checkCount) + " checks in a row before it is used";
    }
  }

  context.surprises.assign(context.data.steps.size(), -1);
  for (const auto& [step, surprise] : all.surprises) {
    context.surprises[static_cast<std::size_t>(step)] = surprise;
  }

  outcome.state.status = {{"calls", calls}, {"checked_calls", checked}, {"accuracy", shareOf(right, checked)}, {"rwkv_7", networkStatus}};
  if (outcome.state.method == "counting") {
    outcome.state.status["accuracy_of_first_three"] = shareOf(rightOfThree, checked);
  }
  if (outcome.state.state != enums::State::ready) {
    outcome.state.needed = {{"calls_missing", std::max(0, readiness::minCallsToCheck - calls)}, {"checks_won", wins}, {"checks_to_win", readiness::checkCount}, {"accuracy_to_beat", shareOf(rightByMostCommon, checked)}, {"remarks", calls < readiness::minCallsToCheck ? "more recorded calls are needed" : "it must beat always guessing the most common call"}};
  }

  for (const auto& served : context.sessions) {
    const bool usesNetwork = !networks.empty();
    const auto& used = usesNetwork ? networkData.front() : data;
    const int sequence = used.sequenceOf[static_cast<std::size_t>(served.sequence)];
    if (sequence < 0) {
      continue;
    }
    const auto candidates = candidatesFrom(context, used, usesNetwork ? rwkv::nextProbabilities(networks.front(), used, sequence) : rwkv::nextProbabilitiesByCounting(used, sequence));
    if (candidates.empty()) {
      continue;
    }
    context.candidates[served.session] = candidates;
    utils::Json shown = utils::Json::array();
    for (const auto& candidate : candidates) {
      shown.push_back({{"call", context.data.names.at(candidate.name)}, {"probability", candidate.chance}});
    }
    const auto& last = context.data.steps[static_cast<std::size_t>(context.data.sequences[static_cast<std::size_t>(served.sequence)].back())];
    const std::string& lastName = context.data.names.at(last.name);
    addForSession(outcome, context, served, {{"after", lastName}, {"calls", shown}, {"explanation", "After \"" + lastName + "\", the most likely next call is \"" + context.data.names.at(candidates.front().name) + "\" (" + utils::percent(candidates.front().chance) + ")."}});
  }
  return outcome;
}

}
