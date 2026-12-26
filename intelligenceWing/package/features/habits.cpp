#include <algorithm>
#include <cmath>
#include <map>
#include <set>

#include "features/context.hpp"
#include "readiness/readiness.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::features {

namespace {

constexpr int maxGap = 3;
constexpr std::size_t maxLength = 4;
constexpr int minSessions = 3;
constexpr int minTimes = 5;
constexpr int minChances = 8;
constexpr double minShare = 0.3;
constexpr double minTimesChance = 1.5;
constexpr double maxLuck = 0.01;
constexpr std::size_t shownHabits = 15;
constexpr std::size_t maxStepsPerProject = 30000;
constexpr int minOutcomes = 5;
constexpr double minGap = 0.3;

struct Place {
  int sequence = 0;
  int position = 0;
};

struct Habit {
  std::vector<int> items;
  int sessions = 0;
  int times = 0;
  int chances = 0;
  double usual = 0;
  double luck = 1;
  bool isRule = false;
  bool isWithout = false;
  double shareWithout = 0;
};

struct Item {
  int name = 0;
  bool hasFailed = false;
};

double luckOf(double expected, double seen) {
  if (seen <= expected) {
    return 1;
  }
  if (expected <= 0) {
    return 0;
  }
  return std::exp(seen - expected + seen * std::log(expected / seen));
}

double logChoose(int n, int k) {
  return std::lgamma(n + 1.0) - std::lgamma(k + 1.0) - std::lgamma(n - k + 1.0);
}

double fisher(int badWith, int with, int badWithout, int without) {
  const int bad = badWith + badWithout;
  double sum = 0;
  for (int k = badWith; k <= std::min(with, bad); ++k) {
    if (bad - k <= without) {
      sum += std::exp(logChoose(with, k) + logChoose(without, bad - k) - logChoose(with + without, bad));
    }
  }
  return std::min(sum, 1.0);
}

class Finder {
 public:
  Finder(const dataset::Dataset& data, int project) : data_(data) {
    std::size_t used = 0;
    for (auto step = data.steps.rbegin(); step != data.steps.rend() && used < maxStepsPerProject; ++step) {
      used += step->isCall && step->project == project;
      oldest_ = step->startedAtUs;
    }
    for (const auto& sequence : data.sequences) {
      std::vector<int> items;
      std::vector<int> steps;
      for (const int index : sequence) {
        const auto& step = data.steps[static_cast<std::size_t>(index)];
        if (step.isCall && step.project == project && step.startedAtUs >= oldest_) {
          items.push_back(step.name * 2 + step.hasFailed());
          steps.push_back(index);
        }
      }
      if (items.size() >= 2) {
        sessionOf_.push_back(data.steps[static_cast<std::size_t>(steps.front())].session);
        sequences_.push_back(std::move(items));
        steps_.push_back(std::move(steps));
      }
    }
  }

  int sessions() const { return static_cast<int>(std::set<int>(sessionOf_.begin(), sessionOf_.end()).size()); }

  std::vector<Habit> find() {
    std::map<int, std::vector<Place>> starts;
    for (std::size_t sequence = 0; sequence < sequences_.size(); ++sequence) {
      std::map<int, int> usual;
      const auto& items = sequences_[sequence];
      for (std::size_t position = 0; position < items.size(); ++position) {
        starts[items[position]].push_back({static_cast<int>(sequence), static_cast<int>(position)});
        if (position + 1 < items.size()) {
          for (const int item : followers(items, position)) {
            ++usual[item];
          }
        }
      }
      usual_.push_back(std::move(usual));
    }
    for (const auto& [item, places] : starts) {
      grow({item}, places);
    }
    addRules();
    std::vector<Habit> found;
    for (auto& habit : habits_) {
      habit.luck *= std::max(1, habit.isRule ? testedRules_ : tested_);
      if (habit.luck <= maxLuck) {
        found.push_back(std::move(habit));
      }
    }
    std::stable_sort(found.begin(), found.end(), [](const Habit& a, const Habit& b) {
      const auto isAboutFailure = [](const Habit& habit) { return habit.isRule || habit.items.back() % 2 == 1; };
      return std::pair(!isAboutFailure(a), a.luck) < std::pair(!isAboutFailure(b), b.luck);
    });
    return withoutCopies(std::move(found));
  }

 private:
  static std::set<int> followers(const std::vector<int>& items, std::size_t position) {
    std::set<int> found;
    for (std::size_t next = position + 1; next < std::min(items.size(), position + 1 + maxGap); ++next) {
      found.insert(items[next]);
    }
    return found;
  }

  void grow(const std::vector<int>& prefix, const std::vector<Place>& places) {
    if (prefix.size() >= maxLength || static_cast<int>(places.size()) < minTimes) {
      return;
    }
    struct Growth {
      int times = 0;
      std::set<int> sessions;
      std::vector<Place> places;
    };
    std::map<int, Growth> growths;
    int chances = 0;
    std::map<int, int> chancesBySequence;
    for (const auto& place : places) {
      const auto& items = sequences_[static_cast<std::size_t>(place.sequence)];
      if (static_cast<std::size_t>(place.position) + 1 >= items.size()) {
        continue;
      }
      ++chances;
      ++chancesBySequence[place.sequence];
      std::set<int> seen;
      for (int next = place.position + 1; next < std::min(static_cast<int>(items.size()), place.position + 1 + maxGap); ++next) {
        const int item = items[static_cast<std::size_t>(next)];
        if (seen.insert(item).second) {
          Growth& growth = growths[item];
          ++growth.times;
          growth.sessions.insert(sessionOf_[static_cast<std::size_t>(place.sequence)]);
          if (growth.places.empty() || growth.places.back().sequence != place.sequence || growth.places.back().position != next) {
            growth.places.push_back({place.sequence, next});
          }
        }
      }
    }
    for (const auto& [item, growth] : growths) {
      if (growth.times < minTimes || static_cast<int>(growth.sessions.size()) < minSessions) {
        continue;
      }
      std::vector<int> items = prefix;
      items.push_back(item);
      ++tested_;
      double expected = 0;
      for (const auto& [sequence, count] : chancesBySequence) {
        const auto& usual = usual_[static_cast<std::size_t>(sequence)];
        const auto times = usual.find(item);
        const auto length = static_cast<double>(sequences_[static_cast<std::size_t>(sequence)].size() - 1);
        expected += count * std::min(1.0, ((times == usual.end() ? 0 : times->second) + 0.5) / (length + 1));
      }
      const bool isOneCall = std::all_of(items.begin(), items.end(), [&](int other) { return other / 2 == item / 2; });
      if (!isOneCall && chances >= minChances && growth.times >= minShare * chances && growth.times >= minTimesChance * expected) {
        habits_.push_back({items, static_cast<int>(growth.sessions.size()), growth.times, chances, expected / chances, luckOf(expected, growth.times), false, false, 0});
      }
      grow(items, growth.places);
    }
  }

  void addRules() {
    struct Outcome {
      std::set<int> before;
      bool hasFailed = false;
      int session = 0;
    };
    std::map<int, std::vector<Outcome>> outcomes;
    std::map<int, std::pair<std::set<int>, std::set<int>>> tasks;
    for (std::size_t sequence = 0; sequence < sequences_.size(); ++sequence) {
      for (std::size_t position = 0; position < sequences_[sequence].size(); ++position) {
        const auto& step = data_.steps[static_cast<std::size_t>(steps_[sequence][position])];
        if (step.task < 0) {
          continue;
        }
        auto& [before, measured] = tasks[step.task];
        if (step.outcome >= 0 && measured.insert(step.name).second) {
          outcomes[step.name].push_back({before, step.hasFailed(), step.session});
        }
        before.insert(step.name);
      }
    }
    for (const auto& [name, seen] : outcomes) {
      const auto failed = std::count_if(seen.begin(), seen.end(), [](const Outcome& outcome) { return outcome.hasFailed; });
      if (failed < minOutcomes || static_cast<int>(seen.size()) - failed < minOutcomes) {
        continue;
      }
      std::set<int> earlier;
      for (const auto& outcome : seen) {
        earlier.insert(outcome.before.begin(), outcome.before.end());
      }
      for (const int other : earlier) {
        int with = 0, failedWith = 0, without = 0, failedWithout = 0;
        std::set<int> sessionsWith, sessionsWithout;
        for (const auto& outcome : seen) {
          if (outcome.before.count(other) > 0) {
            ++with;
            failedWith += outcome.hasFailed;
            sessionsWith.insert(outcome.session);
          } else {
            ++without;
            failedWithout += outcome.hasFailed;
            sessionsWithout.insert(outcome.session);
          }
        }
        if (with < minOutcomes || without < minOutcomes || static_cast<int>(sessionsWith.size()) < minSessions || static_cast<int>(sessionsWithout.size()) < minSessions) {
          continue;
        }
        testedRules_ += 2;
        const double shareWith = static_cast<double>(failedWith) / with;
        const double shareWithout = static_cast<double>(failedWithout) / without;
        if (shareWithout - shareWith >= minGap) {
          habits_.push_back({{other * 2, name * 2 + 1}, static_cast<int>(sessionsWithout.size()), failedWithout, without, shareWith, fisher(failedWithout, without, failedWith, with), true, true, shareWithout});
        } else if (shareWith - shareWithout >= minGap) {
          habits_.push_back({{other * 2, name * 2 + 1}, static_cast<int>(sessionsWith.size()), failedWith, with, shareWithout, fisher(failedWith, with, failedWithout, without), true, false, shareWithout});
        }
      }
    }
  }

  static std::vector<Habit> withoutCopies(std::vector<Habit> found) {
    std::vector<Habit> kept;
    for (auto& habit : found) {
      const bool isCopy = std::any_of(kept.begin(), kept.end(), [&](const Habit& other) {
        if (habit.isRule || other.isRule) {
          return habit.isRule == other.isRule && habit.items == other.items;
        }
        const auto& longer = habit.items.size() >= other.items.size() ? habit.items : other.items;
        const auto& shorter = habit.items.size() >= other.items.size() ? other.items : habit.items;
        return habit.items.back() == other.items.back() && std::search(longer.begin(), longer.end(), shorter.begin(), shorter.end()) != longer.end();
      });
      if (!isCopy && kept.size() < shownHabits) {
        kept.push_back(std::move(habit));
      }
    }
    return kept;
  }

  const dataset::Dataset& data_;
  std::int64_t oldest_ = 0;
  std::vector<std::vector<int>> sequences_;
  std::vector<std::vector<int>> steps_;
  std::vector<int> sessionOf_;
  std::vector<std::map<int, int>> usual_;
  std::vector<Habit> habits_;
  int tested_ = 0;
  int testedRules_ = 0;
};

utils::Json toJson(const dataset::Dataset& data, const Habit& habit) {
  const auto nameOf = [&](int item) { return "\"" + data.names.at(item / 2) + "\""; };
  const double share = static_cast<double>(habit.times) / habit.chances;
  const std::string counted = std::to_string(habit.times) + " of " + std::to_string(habit.chances) + " times";
  utils::Json pattern = utils::Json::array();
  for (const int item : habit.items) {
    pattern.push_back({{"call", data.names.at(item / 2)}, {"failed", item % 2 == 1}});
  }
  std::string explanation;
  if (habit.isRule) {
    explanation = nameOf(habit.items.back()) + " failed " + counted + (habit.isWithout ? " without " : " after ") + nameOf(habit.items.front()) + " earlier in the task, but only " + utils::percent(habit.usual) + (habit.isWithout ? " with it." : " without it.");
  } else {
    explanation = "After ";
    for (std::size_t i = 0; i + 1 < habit.items.size(); ++i) {
      explanation += (i == 0 ? "" : ", then ") + nameOf(habit.items[i]) + (habit.items[i] % 2 == 1 ? " failed" : "");
    }
    explanation += ", " + nameOf(habit.items.back()) + (habit.items.back() % 2 == 1 ? " fails" : " follows") + " within " + std::to_string(maxGap) + " calls " + counted + ". By chance it would be " + utils::percent(habit.usual) + ".";
  }
  return {{"kind", habit.isRule ? (habit.isWithout ? "fails_without" : "fails_after") : "sequence"}, {"pattern", pattern}, {"sessions", habit.sessions}, {"times", habit.times}, {"chances", habit.chances}, {"share", share}, {"usual_share", habit.usual}, {"explanation", explanation}};
}

}

repository::FeatureOutcome habits(Context& context) {
  repository::FeatureOutcome outcome;
  int most = 0;
  std::size_t total = 0;
  for (int project = 1; project < context.data.projects.size(); ++project) {
    Finder finder(context.data, project);
    most = std::max(most, finder.sessions());
    utils::Json shown = utils::Json::array();
    if (finder.sessions() >= minSessions) {
      for (const auto& habit : finder.find()) {
        shown.push_back(toJson(context.data, habit));
      }
    }
    total += shown.size();
    outcome.results.push_back({context.data.projects.at(project), "", {{"habits", std::move(shown)}}});
  }
  outcome.state.feature = enums::Feature::habits;
  outcome.state.state = readiness::stateAfter(context.previous(enums::Feature::habits), total > 0);
  outcome.state.method = "prefixspan and association rules";
  outcome.state.status = {{"habits", total}, {"most_sessions_in_one_project", most}};
  if (total == 0) {
    outcome.state.needed = {{"sessions_in_one_project_missing", std::max(0, minSessions - most)}, {"remarks", most < minSessions ? "at least 3 sessions in one project are needed" : "no pattern is far enough above chance yet"}};
  }
  return outcome;
}

}
