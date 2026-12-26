#include "system/process.hpp"

#include <system_error>
#include <thread>

#ifdef _WIN32
#include <windows.h>
#else
#include <fcntl.h>
#include <signal.h>
#include <spawn.h>
#include <sys/wait.h>
#include <unistd.h>

#include <cerrno>
#ifdef __APPLE__
#include <crt_externs.h>
#include <mach-o/dyld.h>
#else
extern char** environ;
#endif
#endif

namespace intelligence::system {

namespace {

constexpr auto checkInterval = std::chrono::milliseconds(20);

}

#ifdef _WIN32

ChildProcess::ChildProcess(const std::filesystem::path& program, const std::vector<std::string>& arguments) {
  SECURITY_ATTRIBUTES inheritable{sizeof(SECURITY_ATTRIBUTES), nullptr, TRUE};
  HANDLE childInput = nullptr;
  if (!CreatePipe(&childInput, &input_, &inheritable, 0)) {
    throw std::system_error(static_cast<int>(GetLastError()), std::system_category(), "create pipe");
  }
  SetHandleInformation(input_, HANDLE_FLAG_INHERIT, 0);

  std::wstring command = L"\"" + program.wstring() + L"\"";
  for (const auto& argument : arguments) {
    command += L" " + std::wstring(argument.begin(), argument.end());
  }
  STARTUPINFOW startup{};
  startup.cb = sizeof(startup);
  startup.dwFlags = STARTF_USESTDHANDLES;
  startup.hStdInput = childInput;
  startup.hStdOutput = GetStdHandle(STD_OUTPUT_HANDLE);
  startup.hStdError = GetStdHandle(STD_ERROR_HANDLE);
  PROCESS_INFORMATION information{};
  const BOOL isStarted = CreateProcessW(program.c_str(), command.data(), nullptr, nullptr, TRUE, CREATE_NO_WINDOW, nullptr, nullptr, &startup, &information);
  const DWORD error = GetLastError();
  CloseHandle(childInput);
  if (!isStarted) {
    CloseHandle(input_);
    throw std::system_error(static_cast<int>(error), std::system_category(), "start " + program.string());
  }
  CloseHandle(information.hThread);
  process_ = information.hProcess;
}

ChildProcess::~ChildProcess() {
  stop(std::chrono::milliseconds(0));
  CloseHandle(process_);
}

std::optional<int> ChildProcess::exitCode() {
  if (!exitCode_ && WaitForSingleObject(process_, 0) == WAIT_OBJECT_0) {
    DWORD code = 1;
    GetExitCodeProcess(process_, &code);
    exitCode_ = static_cast<int>(code);
  }
  return exitCode_;
}

void ChildProcess::askToStop() {
  if (input_ != nullptr) {
    CloseHandle(input_);
    input_ = nullptr;
  }
}

void ChildProcess::stop(std::chrono::milliseconds patience) {
  askToStop();
  const auto end = std::chrono::steady_clock::now() + patience;
  while (!exitCode() && std::chrono::steady_clock::now() < end) {
    std::this_thread::sleep_for(checkInterval);
  }
  if (!exitCode()) {
    TerminateProcess(process_, 1);
    WaitForSingleObject(process_, INFINITE);
    exitCode();
  }
}

std::filesystem::path programPath() {
  std::wstring path(32768, L'\0');
  const DWORD size = GetModuleFileNameW(nullptr, path.data(), static_cast<DWORD>(path.size()));
  if (size == 0 || size == path.size()) {
    throw std::system_error(static_cast<int>(GetLastError()), std::system_category(), "find own program");
  }
  path.resize(size);
  return path;
}

void waitUntilParentStops() {
  const HANDLE input = GetStdHandle(STD_INPUT_HANDLE);
  char byte;
  DWORD size = 0;
  while (ReadFile(input, &byte, 1, &size, nullptr) && size > 0) {
  }
}

#else

ChildProcess::ChildProcess(const std::filesystem::path& program, const std::vector<std::string>& arguments) {
  int ends[2];
  if (pipe(ends) != 0) {
    throw std::system_error(errno, std::generic_category(), "create pipe");
  }
  fcntl(ends[0], F_SETFD, FD_CLOEXEC);
  fcntl(ends[1], F_SETFD, FD_CLOEXEC);

  std::vector<std::string> texts{program.string()};
  texts.insert(texts.end(), arguments.begin(), arguments.end());
  std::vector<char*> pointers;
  for (auto& text : texts) {
    pointers.push_back(text.data());
  }
  pointers.push_back(nullptr);

#ifdef __APPLE__
  char** const environment = *_NSGetEnviron();
#else
  char** const environment = environ;
#endif
  posix_spawn_file_actions_t actions;
  posix_spawn_file_actions_init(&actions);
  posix_spawn_file_actions_adddup2(&actions, ends[0], STDIN_FILENO);
  const int error = posix_spawn(&process_, texts.front().c_str(), &actions, nullptr, pointers.data(), environment);
  posix_spawn_file_actions_destroy(&actions);
  close(ends[0]);
  if (error != 0) {
    close(ends[1]);
    throw std::system_error(error, std::generic_category(), "start " + program.string());
  }
  input_ = ends[1];
}

ChildProcess::~ChildProcess() {
  stop(std::chrono::milliseconds(0));
}

std::optional<int> ChildProcess::exitCode() {
  if (exitCode_) {
    return exitCode_;
  }
  int status = 0;
  const pid_t result = waitpid(process_, &status, WNOHANG);
  if (result == process_) {
    exitCode_ = WIFEXITED(status) ? WEXITSTATUS(status) : 128 + WTERMSIG(status);
  } else if (result < 0 && errno == ECHILD) {
    exitCode_ = 1;
  }
  return exitCode_;
}

void ChildProcess::askToStop() {
  if (input_ >= 0) {
    close(input_);
    input_ = -1;
  }
}

void ChildProcess::stop(std::chrono::milliseconds patience) {
  askToStop();
  const auto end = std::chrono::steady_clock::now() + patience;
  while (!exitCode() && std::chrono::steady_clock::now() < end) {
    std::this_thread::sleep_for(checkInterval);
  }
  if (!exitCode()) {
    kill(process_, SIGKILL);
    while (!exitCode()) {
      std::this_thread::sleep_for(checkInterval);
    }
  }
}

std::filesystem::path programPath() {
#ifdef __APPLE__
  std::uint32_t size = 0;
  _NSGetExecutablePath(nullptr, &size);
  std::string path(size, '\0');
  if (_NSGetExecutablePath(path.data(), &size) != 0) {
    throw std::runtime_error("find own program");
  }
  return std::filesystem::canonical(path.c_str());
#else
  return std::filesystem::read_symlink("/proc/self/exe");
#endif
}

void waitUntilParentStops() {
  char byte;
  while (true) {
    const ssize_t size = read(STDIN_FILENO, &byte, 1);
    if (size == 0 || (size < 0 && errno != EINTR)) {
      return;
    }
  }
}

#endif

}
