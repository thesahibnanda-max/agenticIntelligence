#include <algorithm>
#include <cmath>
#include <map>
#include <set>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "trees/isolation_forest.hpp"
#include "utils/text_utils.hpp"
#include "utils/time_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int windowCalls = 15;
constexpr int callsAfterwards = 10;
constexpr int minSessions = 10;
constexpr int minFlagged = 5;
constexpr double strangeShare = 0.9;
constexpr double minBadShare = 0.2;
constexpr double minTimesWorse = 1.5;
constexpr double minConfidence = 1.64;
constexpr std::size_t maxWindows = 20000;

struct Window {
  int sequence = 0;
  int lastStep = 0;
  int failed = 0;
  int repeated = 0;
  double surprise = 0;
  double badShare = 0;
  double badShareAfterwards = -1;
  std::vector<double> row;
};

struct Judgement {
  std::vector<bool> isFlagged;
  int flagged = 0;
  double afterFlagged = 0;
  double afterOthers = 0;
  bool isUseful = false;
};

std::vector<Window> windowsOf(const Context& context) {
  std::vector<Window> windows;
  const auto& data = context.data;
  for (std::size_t sequence = 0; sequence < data.sequences.size(); ++sequence) {
    std::vector<int> calls;
    std::vector<bool> isRepeated;
    std::map<std::uint64_t, int> seen;
    int changes = 0;
    for (const int index : data.sequences[sequence]) {
      const auto& step = data.steps[static_cast<std::size_t>(index)];
      if (!step.isCall) {
        continue;
      }
      changes += step.changedFileHash != 0;
      const auto [before, isNew] = seen.try_emplace(step.inputHash, changes);
      isRepeated.push_back(!isNew && before->second == changes);
      before->second = changes;
      calls.push_back(index);
    }
    const auto isBad = [&](std::size_t at) { return data.steps[static_cast<std::size_t>(calls[at])].hasFailed() || isRepeated[at]; };
    for (std::size_t end = windowCalls; end <= calls.size(); ++end) {
      Window window;
      window.sequence = static_cast<int>(sequence);
      window.lastStep = calls[end - 1];
      std::set<int> names;
      int known = 0, bad = 0;
      double time = 0;
      for (std::size_t at = end - windowCalls; at < end; ++at) {
        const auto& step = data.steps[static_cast<std::size_t>(calls[at])];
        names.insert(step.name);
        window.failed += step.hasFailed();
        window.repeated += isRepeated[at];
        bad += isBad(at);
        time += std::log1p(static_cast<double>(std::max<std::int64_t>(step.timeTakenMs, 0)));
        if (const double surprise = context.surprises[static_cast<std::size_t>(calls[at])]; surprise >= 0) {
          window.surprise += surprise;
          ++known;
        }
      }
      if (known < windowCalls / 2) {
        continue;
      }
      window.surprise /= known;
      window.badShare = static_cast<double>(bad) / windowCalls;
      if (end + callsAfterwards <= calls.size()) {
        int badAfterwards = 0;
        for (std::size_t at = end; at < end + callsAfterwards; ++at) {
          badAfterwards += isBad(at);
        }
        window.badShareAfterwards = static_cast<double>(badAfterwards) / callsAfterwards;
      }
      window.row = {window.surprise, window.badShare, static_cast<double>(names.size()) / windowCalls, time / windowCalls};
      windows.push_back(std::move(window));
    }
  }
  if (windows.size() > maxWindows) {
    std::sort(windows.begin(), windows.end(), [](const Window& a, const Window& b) { return a.lastStep < b.lastStep; });
    windows.erase(windows.begin(), windows.end() - static_cast<std::ptrdiff_t>(maxWindows));
  }
  std::sort(windows.begin(), windows.end(), [](const Window& a, const Window& b) { return std::pair(a.sequence, a.lastStep) < std::pair(b.sequence, b.lastStep); });
  return windows;
}

Judgement judge(const std::vector<Window>& windows, const std::vector<double>& strangeness) {
  Judgement judgement;
  judgement.isFlagged.resize(windows.size());
  if (windows.empty()) {
    return judgement;
  }
  std::vector<double> sorted = strangeness;
  const auto limitAt = static_cast<std::ptrdiff_t>(strangeShare * static_cast<double>(sorted.size() - 1));
  std::nth_element(sorted.begin(), sorted.begin() + limitAt, sorted.end());
  const double limit = sorted[static_cast<std::size_t>(limitAt)];

  std::vector<double> flaggedAfter, otherAfter;
  std::set<int> flaggedSequences;
  int lastCounted = -callsAfterwards;
  for (std::size_t i = 0; i < windows.size(); ++i) {
    judgement.isFlagged[i] = strangeness[i] >= limit && windows[i].badShare >= minBadShare;
    if (windows[i].badShareAfterwards < 0) {
      continue;
    }
    if (judgement.isFlagged[i] && flaggedSequences.insert(windows[i].sequence).second) {
      flaggedAfter.push_back(windows[i].badShareAfterwards);
    } else if (!judgement.isFlagged[i] && static_cast<int>(i) - lastCounted >= callsAfterwards) {
      otherAfter.push_back(windows[i].badShareAfterwards);
      lastCounted = static_cast<int>(i);
    }
  }
  const auto summary = [](const std::vector<double>& values) {
    double mean = 0, spread = 0;
    for (const double value : values) {
      mean += value / static_cast<double>(values.size());
    }
    for (const double value : values) {
      spread += (value - mean) * (value - mean);
    }
    return std::pair(mean, values.size() < 2 ? 1.0 : spread / static_cast<double>(values.size() - 1) / static_cast<double>(values.size()));
  };
  const auto [flaggedMean, flaggedError] = summary(flaggedAfter);
  const auto [otherMean, otherError] = summary(otherAfter);
  judgement.flagged = static_cast<int>(flaggedAfter.size());
  judgement.afterFlagged = flaggedMean;
  judgement.afterOthers = otherMean;
  const double error = std::sqrt(flaggedError + otherError);
  judgement.isUseful = judgement.flagged >= minFlagged && otherAfter.size() >= minFlagged && flaggedMean >= minTimesWorse * std::max(otherMean, 0.01) && flaggedMean - otherMean > minConfidence * error;
  return judgement;
}

}

repository::FeatureOutcome offTrack(Context& context) {
  const auto windows = windowsOf(context);
  std::set<int> sessions;
  for (const auto& window : windows) {
    sessions.insert(context.data.steps[static_cast<std::size_t>(window.lastStep)].session);
  }
  std::vector<double> surprise;
  std::vector<std::vector<double>> rows;
  for (const auto& window : windows) {
    surprise.push_back(window.surprise);
    rows.push_back(window.row);
  }
  Judgement judgement = judge(windows, surprise);
  std::string method = "surprise";
  if (static_cast<int>(sessions.size()) >= minSessions) {
    const trees::IsolationForest forest(rows, 1);
    std::vector<double> strangeness;
    for (const auto& row : rows) {
      strangeness.push_back(forest.strangenessOf(row));
    }
    Judgement byForest = judge(windows, strangeness);
    const auto timesWorse = [](const Judgement& judged) { return judged.afterFlagged / std::max(judged.afterOthers, 0.01); };
    if (byForest.isUseful && (!judgement.isUseful || timesWorse(byForest) > timesWorse(judgement))) {
      judgement = std::move(byForest);
      method = "surprise and isolation forest";
    }
  }

  repository::FeatureOutcome outcome;
  const bool isReady = static_cast<int>(sessions.size()) >= minSessions && judgement.isUseful;
  outcome.state.feature = enums::Feature::offTrack;
  outcome.state.state = readiness::stateAfter(context.previous(enums::Feature::offTrack), isReady);
  outcome.state.method = method;
  outcome.state.status = {{"long_sessions", sessions.size()}, {"flagged_before", judgement.flagged}, {"problems_after_flag", judgement.afterFlagged}, {"problems_otherwise", judgement.afterOthers}};
  if (!isReady) {
    const int missing = std::max(0, minSessions - static_cast<int>(sessions.size()));
    outcome.state.needed = {{"long_sessions_missing", missing}, {"flagged_sessions_missing", std::max(0, minFlagged - judgement.flagged)}, {"times_worse_needed", minTimesWorse}, {"remarks", missing > 0 ? "more sessions with at least 15 calls are needed" : "flagged sessions must really have gone worse than others"}};
  }

  std::map<int, std::pair<const Window*, const Window*>> bySequence;
  for (std::size_t i = 0; i < windows.size(); ++i) {
    auto& [first, last] = bySequence[windows[i].sequence];
    if (judgement.isFlagged[i]) {
      if (last == nullptr) {
        first = &windows[i];
      }
      last = &windows[i];
    } else {
      last = nullptr;
    }
  }
  for (const auto& served : context.sessions) {
    utils::Json result{{"is_off_track", false}, {"explanation", "The latest calls look like normal work."}};
    if (const auto found = bySequence.find(served.sequence); found != bySequence.end() && found->second.second != nullptr) {
      const Window& first = *found->second.first;
      const Window& last = *found->second.second;
      std::string reason;
      if (last.failed > 0) {
        reason += std::to_string(last.failed) + " failed";
      }
      if (last.repeated > 0) {
        reason += (reason.empty() ? "" : " and ") + std::to_string(last.repeated) + " repeated an earlier call";
      }
      result = {{"is_off_track", true}, {"since", utils::microsecondsToTimestamp(context.data.steps[static_cast<std::size_t>(first.lastStep)].startedAtUs)}, {"failed", last.failed}, {"repeated", last.repeated}, {"explanation", "The last " + std::to_string(windowCalls) + " calls are unusual for this user: " + reason + "."}};
    }
    addForSession(outcome, context, served, result);
  }
  return outcome;
}

}
