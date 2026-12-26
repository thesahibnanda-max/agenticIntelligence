#include "system/machine.hpp"

#include <algorithm>
#include <cstdlib>
#include <stdexcept>
#include <string>
#include <thread>

#ifdef _WIN32
#include <windows.h>
#else
#include <pwd.h>
#include <sys/resource.h>
#include <unistd.h>
#ifdef __APPLE__
#include <IOKit/ps/IOPowerSources.h>
#else
#include <fstream>
#endif
#endif

namespace intelligence::system {

namespace {

constexpr double busyShare = 0.75;

}

unsigned trainingThreads() {
  return std::clamp(std::thread::hardware_concurrency() / 4, 1U, 4U);
}

#ifdef _WIN32

std::filesystem::path homeFolder() {
  wchar_t path[32768];
  const DWORD size = GetEnvironmentVariableW(L"USERPROFILE", path, 32768);
  if (size == 0 || size >= 32768) {
    throw std::runtime_error("find home folder: USERPROFILE is not set");
  }
  return path;
}

bool isOnBattery() {
  SYSTEM_POWER_STATUS status{};
  return GetSystemPowerStatus(&status) && status.ACLineStatus == 0;
}

bool isBusy() {
  const auto read = [](ULONGLONG& idle, ULONGLONG& total) {
    FILETIME idleTime, kernelTime, userTime;
    if (!GetSystemTimes(&idleTime, &kernelTime, &userTime)) {
      return false;
    }
    const auto toNumber = [](const FILETIME& time) { return (static_cast<ULONGLONG>(time.dwHighDateTime) << 32) | time.dwLowDateTime; };
    idle = toNumber(idleTime);
    total = toNumber(kernelTime) + toNumber(userTime);
    return true;
  };
  ULONGLONG idleBefore, totalBefore, idleAfter, totalAfter;
  if (!read(idleBefore, totalBefore)) {
    return false;
  }
  Sleep(300);
  if (!read(idleAfter, totalAfter) || totalAfter == totalBefore) {
    return false;
  }
  return 1.0 - static_cast<double>(idleAfter - idleBefore) / static_cast<double>(totalAfter - totalBefore) > busyShare;
}

void useLowPriority() {
  SetPriorityClass(GetCurrentProcess(), IDLE_PRIORITY_CLASS);
}

#else

std::filesystem::path homeFolder() {
  if (const char* home = std::getenv("HOME"); home != nullptr && *home != '\0') {
    return home;
  }
  if (const passwd* user = getpwuid(getuid()); user != nullptr && user->pw_dir != nullptr) {
    return user->pw_dir;
  }
  throw std::runtime_error("find home folder: HOME is not set");
}

bool isOnBattery() {
#ifdef __APPLE__
  const CFTimeInterval remaining = IOPSGetTimeRemainingEstimate();
  return remaining != kIOPSTimeRemainingUnlimited;
#else
  std::error_code error;
  bool hasBattery = false;
  for (auto entry = std::filesystem::directory_iterator("/sys/class/power_supply", error); !error && entry != std::filesystem::directory_iterator(); entry.increment(error)) {
    std::string kind, status, online;
    std::ifstream(entry->path() / "type") >> kind;
    if (kind == "Mains" || kind == "USB") {
      std::ifstream(entry->path() / "online") >> online;
      if (online == "1") {
        return false;
      }
    } else if (kind == "Battery") {
      std::ifstream(entry->path() / "status") >> status;
      hasBattery = hasBattery || status == "Discharging";
    }
  }
  return hasBattery;
#endif
}

bool isBusy() {
  double load[1];
  return getloadavg(load, 1) == 1 && load[0] > busyShare * std::max(1U, std::thread::hardware_concurrency()) + trainingThreads();
}

void useLowPriority() {
  setpriority(PRIO_PROCESS, 0, 15);
}

#endif

}
