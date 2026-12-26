#include "app/app.hpp"

#include <algorithm>
#include <atomic>
#include <cstdio>
#include <cstdlib>
#include <functional>
#include <thread>

#include "app/scheduler.hpp"
#include "consumer/consumer.hpp"
#include "events/event_reader.hpp"
#include "files/files.hpp"
#include "handler/handler.hpp"
#include "learner/learner.hpp"
#include "repository/repository.hpp"
#include "router/router.hpp"
#include "service/service.hpp"
#include "system/file_lock.hpp"
#include "system/log.hpp"
#include "system/machine.hpp"
#include "system/process.hpp"
#include "system/stop.hpp"
#include "utils/file_utils.hpp"

#ifdef _WIN32
#include <windows.h>
#else
#include <signal.h>
#include <sys/stat.h>
#endif

namespace intelligence::app {

namespace {

constexpr int port = 12836;
constexpr auto childPatience = std::chrono::milliseconds(15000);
constexpr auto helperPatience = std::chrono::milliseconds(3000);
constexpr auto firstRestartDelay = std::chrono::milliseconds(1000);
constexpr auto maxRestartDelay = std::chrono::milliseconds(60000);
constexpr auto healthyTime = std::chrono::seconds(60);
constexpr auto checkInterval = std::chrono::milliseconds(200);
constexpr auto computerCheckInterval = std::chrono::seconds(10);

std::atomic<bool> isInterrupted = false;

#ifdef _WIN32

BOOL WINAPI onConsoleEvent(DWORD) {
  isInterrupted = true;
  Sleep(20000);
  return TRUE;
}

void listenForInterrupts() {
  SetConsoleCtrlHandler(onConsoleEvent, TRUE);
}

void ignoreInterrupts() {
  SetConsoleCtrlHandler(nullptr, TRUE);
}

#else

void onSignal(int) {
  isInterrupted = true;
}

void listenForInterrupts() {
  struct sigaction action {};
  action.sa_handler = onSignal;
  for (const int number : {SIGINT, SIGTERM, SIGHUP}) {
    sigaction(number, &action, nullptr);
  }
  signal(SIGPIPE, SIG_IGN);
}

void ignoreInterrupts() {
  for (const int number : {SIGINT, SIGHUP, SIGPIPE}) {
    signal(number, SIG_IGN);
  }
}

#endif

class StopWithParent {
 public:
  explicit StopWithParent(system::Stop& stop, std::chrono::milliseconds patience) {
    std::thread([&stop, patience] {
      system::waitUntilParentStops();
      stop.request();
      std::this_thread::sleep_for(patience);
      std::_Exit(0);
    }).detach();
  }
};

}

App::App() {
  const std::filesystem::path home = system::homeFolder() / "agenticIntelligence";
  folder_ = home / "intelligence";
  queue_ = home / "repository" / "data.db";
  std::filesystem::create_directories(folder_);
  std::error_code ignored;
  std::filesystem::permissions(folder_, std::filesystem::perms::owner_all, ignored);
#ifndef _WIN32
  umask(0077);
#endif
  system::openLog(folder_ / "intelligence.log");
}

int App::run(const std::string& role) {
  if (role.empty()) {
    return watch();
  }
  if (role == "serve") {
    return serve();
  }
  if (role == "learn") {
    return learn();
  }
  if (role == "train") {
    return train();
  }
  std::fprintf(stderr, "unknown command \"%s\"\nusage: intelligenceWing [version | licences]\n", role.c_str());
  return doNotRestart;
}

int App::watch() {
  listenForInterrupts();
  const system::FileLock lock(folder_ / "watcher.lock");
  if (!lock.isHeld()) {
    system::log("intelligenceWing is already running");
    return doNotRestart;
  }
  auto delay = firstRestartDelay;
  while (!isInterrupted) {
    const auto startedAt = std::chrono::steady_clock::now();
    system::ChildProcess server(system::programPath(), {"serve"});
    while (!isInterrupted && !server.exitCode()) {
      std::this_thread::sleep_for(checkInterval);
    }
    if (isInterrupted) {
      server.stop(childPatience);
      return 0;
    }
    if (*server.exitCode() == doNotRestart) {
      return doNotRestart;
    }
    if (std::chrono::steady_clock::now() - startedAt >= healthyTime) {
      delay = firstRestartDelay;
    }
    system::log("server stopped with code " + std::to_string(*server.exitCode()) + ", starting again in " + std::to_string(delay.count()) + " ms");
    const auto restartAt = std::chrono::steady_clock::now() + delay;
    while (!isInterrupted && std::chrono::steady_clock::now() < restartAt) {
      std::this_thread::sleep_for(checkInterval);
    }
    delay = std::min(delay * 2, maxRestartDelay);
  }
  return 0;
}

int App::serve() {
  ignoreInterrupts();
  system::FileLock lock(folder_ / "server.lock");
  const auto giveUpAt = std::chrono::steady_clock::now() + childPatience + helperPatience;
  while (!lock.isHeld() && std::chrono::steady_clock::now() < giveUpAt) {
    std::this_thread::sleep_for(checkInterval);
    lock.tryAgain();
  }
  if (!lock.isHeld()) {
    system::log("another copy of the server is already running");
    return doNotRestart;
  }
  for (const char* name : {"files", "models"}) {
    utils::removeTemporaryFiles(folder_ / name);
  }
  static system::Stop stop;
  const auto extension = files::unpack(folder_ / "files", files::honkerExtensionName, files::honkerExtension());
  repository::Repository repository(folder_ / "intelligence.db");
  service::Service service(repository);
  handler::Handler handler(service);
  router::Router router(handler, port);
  try {
    router.listen();
  } catch (const std::exception& error) {
    system::log("port " + std::to_string(port) + ": " + error.what());
    return doNotRestart;
  }
  const StopWithParent stopWithParent(stop, childPatience - std::chrono::milliseconds(2000));

  clients::ExternalFacingServer server;
  events::EventReader reader(server);
  consumer::Consumer consumer({queue_, extension, repository.consumerName()}, reader, repository, stop);
  Scheduler scheduler(repository, stop);
  std::atomic<bool> hasFailed = false;
  const auto work = [&](const char* name, const std::function<void()>& run) {
    return std::thread([&, name, run] {
      try {
        run();
      } catch (const std::exception& error) {
        system::log(std::string(name) + " stopped unexpectedly: " + error.what());
        hasFailed = true;
      }
      stop.request();
    });
  };
  std::thread consuming = work("event reader", [&] { consumer.run(); });
  std::thread scheduling = work("scheduler", [&] { scheduler.run(); });
  std::thread serving = work("api", [&] { router.serve(); });
  system::log("intelligenceWing is running on port " + std::to_string(port));
  while (!stop.waitFor(std::chrono::milliseconds(60000))) {
  }
  if (!hasFailed) {
    router.close();
  }
  consuming.join();
  scheduling.join();
  if (hasFailed) {
    std::_Exit(1);
  }
  serving.join();
  return 0;
}

int App::learn() {
  ignoreInterrupts();
  system::useLowPriority();
  static system::Stop stop;
  const StopWithParent stopWithParent(stop, helperPatience);
  try {
    repository::Repository repository(folder_ / "intelligence.db");
    learner::Learner(repository, folder_, stop).learn();
  } catch (const repository::DatabaseError& error) {
    system::log(std::string("learning stopped: ") + error.what());
    return temporaryProblem;
  }
  return 0;
}

int App::train() {
  ignoreInterrupts();
  system::useLowPriority();
  static system::Stop stop;
  const StopWithParent stopWithParent(stop, helperPatience);
  repository::Repository repository(folder_ / "intelligence.db");
  auto nextCheck = std::chrono::steady_clock::now();
  learner::Learner(repository, folder_, stop).train([&] {
    while (std::chrono::steady_clock::now() >= nextCheck && (system::isOnBattery() || system::isBusy())) {
      if (stop.waitFor(computerCheckInterval)) {
        return false;
      }
    }
    if (std::chrono::steady_clock::now() >= nextCheck) {
      nextCheck = std::chrono::steady_clock::now() + computerCheckInterval;
    }
    return true;
  });
  return 0;
}

}
