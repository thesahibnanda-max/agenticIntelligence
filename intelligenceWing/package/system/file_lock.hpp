#pragma once

#include <filesystem>

namespace intelligence::system {

class FileLock {
 public:
  explicit FileLock(const std::filesystem::path& path);
  ~FileLock();
  FileLock(const FileLock&) = delete;
  FileLock& operator=(const FileLock&) = delete;

  void tryAgain();
  bool isHeld() const { return held_; }

 private:
#ifdef _WIN32
  void* file_ = nullptr;
#else
  int file_ = -1;
#endif
  bool held_ = false;
};

}
