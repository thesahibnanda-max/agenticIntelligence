#include "system/file_lock.hpp"

#include <system_error>

#ifdef _WIN32
#include <windows.h>
#else
#include <fcntl.h>
#include <sys/file.h>
#include <unistd.h>

#include <cerrno>
#endif

namespace intelligence::system {

#ifdef _WIN32

FileLock::FileLock(const std::filesystem::path& path) {
  file_ = CreateFileW(path.c_str(), GENERIC_READ | GENERIC_WRITE, FILE_SHARE_READ | FILE_SHARE_WRITE, nullptr, OPEN_ALWAYS, FILE_ATTRIBUTE_NORMAL, nullptr);
  if (file_ == INVALID_HANDLE_VALUE) {
    throw std::system_error(static_cast<int>(GetLastError()), std::system_category(), "open lock file");
  }
  tryAgain();
}

void FileLock::tryAgain() {
  OVERLAPPED position{};
  held_ = held_ || LockFileEx(file_, LOCKFILE_EXCLUSIVE_LOCK | LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &position) != 0;
}

FileLock::~FileLock() {
  CloseHandle(file_);
}

#else

FileLock::FileLock(const std::filesystem::path& path) {
  file_ = open(path.c_str(), O_RDWR | O_CREAT | O_CLOEXEC, 0600);
  if (file_ < 0) {
    throw std::system_error(errno, std::generic_category(), "open lock file");
  }
  tryAgain();
}

void FileLock::tryAgain() {
  held_ = held_ || flock(file_, LOCK_EX | LOCK_NB) == 0;
}

FileLock::~FileLock() {
  close(file_);
}

#endif

}
