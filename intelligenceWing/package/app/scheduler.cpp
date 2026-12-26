#include "app/scheduler.hpp"

#include <algorithm>

#include "learner/learner.hpp"
#include "system/log.hpp"
#include "system/machine.hpp"

namespace intelligence::app {

namespace {

constexpr auto patience = std::chrono::milliseconds(5000);
constexpr auto firstCrashDelay = std::chrono::seconds(10);
constexpr int maxDoublings = 8;

}

Scheduler::Scheduler(repository::Repository& repository, const system::Stop& stop, Timing timing) : repository_(repository), stop_(stop), timing_(timing) {
  learner_.role = "learn";
  trainer_.role = "train";
}

void Scheduler::run() {
  while (!stop_.waitFor(timing_.poll)) {
    try {
      check(learner_);
      check(trainer_);
      const auto now = Clock::now();
      if (!learner_.process && now >= learner_.nextStart && needsLearning()) {
        start(learner_);
      }
      if (!trainer_.process && now >= trainer_.nextStart && needsTraining()) {
        start(trainer_);
      }
    } catch (const std::exception& error) {
      system::log(std::string("scheduling learning failed: ") + error.what());
      stop_.waitFor(patience);
    }
  }
  for (Helper* helper : {&learner_, &trainer_}) {
    if (helper->process) {
      helper->process->askToStop();
    }
  }
  for (Helper* helper : {&learner_, &trainer_}) {
    if (helper->process) {
      helper->process->stop(patience);
      helper->process.reset();
    }
  }
}

void Scheduler::check(Helper& helper) {
  if (!helper.process) {
    return;
  }
  const auto code = helper.process->exitCode();
  if (!code) {
    return;
  }
  helper.process.reset();
  const auto now = Clock::now();
  const auto duration = std::chrono::duration_cast<std::chrono::milliseconds>(now - helper.startedAt);
  if (*code == 0) {
    helper.crashes = 0;
    helper.nextStart = now + std::max(timing_.betweenLearning, duration * timing_.restFactor);
    return;
  }
  const auto delay = firstCrashDelay * (1 << std::min(helper.crashes, maxDoublings));
  ++helper.crashes;
  helper.nextStart = now + delay;
  system::log("helper \"" + helper.role + "\" stopped unexpectedly with code " + std::to_string(*code) + ", trying again in " + std::to_string(delay.count()) + " s");
  if (&helper == &learner_ && *code != temporaryProblem) {
    repository_.recordCrash();
  }
}

void Scheduler::start(Helper& helper) {
  helper.startedAt = Clock::now();
  helper.nextStart = helper.startedAt + timing_.betweenLearning;
  helper.process = std::make_unique<system::ChildProcess>(system::programPath(), std::vector<std::string>{helper.role});
}

bool Scheduler::needsLearning() {
  return repository_.lastStepID() > repository_.number(learner::learnedStep) || repository_.number(learner::modelsVersion) != repository_.number(learner::learnedModels);
}

bool Scheduler::needsTraining() {
  return repository_.lastStepID() - repository_.number(learner::trainedStep) >= timing_.minNewStepsToTrain && !system::isOnBattery() && !system::isBusy();
}

}
