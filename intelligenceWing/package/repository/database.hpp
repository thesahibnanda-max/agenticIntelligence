#pragma once

#include <sqlite3.h>

#include <cstdint>
#include <filesystem>
#include <functional>
#include <memory>
#include <stdexcept>
#include <string>
#include <string_view>

namespace intelligence::repository {

class DatabaseError : public std::runtime_error {
 public:
  using std::runtime_error::runtime_error;
};

class Statement {
 public:
  Statement(sqlite3* database, std::string_view query);

  Statement& bind(std::int64_t value);
  Statement& bind(std::string_view value);
  Statement& bindBytes(std::string_view value);
  bool next();
  void run();
  void reset();

  std::int64_t number(int column) const;
  std::string text(int column) const;

 private:
  void check(int code) const;

  struct Close {
    void operator()(sqlite3_stmt* statement) const { sqlite3_finalize(statement); }
  };

  sqlite3* database_;
  std::unique_ptr<sqlite3_stmt, Close> statement_;
  int position_ = 0;
};

class Database {
 public:
  enum class Mode { readOnly, readWrite, create };

  Database(const std::filesystem::path& path, Mode mode);

  void run(const char* queries);
  Statement prepare(std::string_view query) const;
  void inTransaction(const std::function<void()>& work);
  void loadExtension(const std::filesystem::path& path, const char* entryPoint);

 private:
  struct Close {
    void operator()(sqlite3* database) const { sqlite3_close_v2(database); }
  };

  std::unique_ptr<sqlite3, Close> database_;
};

}
