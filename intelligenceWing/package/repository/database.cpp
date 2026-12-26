#include "repository/database.hpp"

namespace intelligence::repository {

namespace {

constexpr int busyTimeoutMs = 10000;

}

Statement::Statement(sqlite3* database, std::string_view query) : database_(database) {
  sqlite3_stmt* statement = nullptr;
  const int code = sqlite3_prepare_v2(database, query.data(), static_cast<int>(query.size()), &statement, nullptr);
  statement_.reset(statement);
  check(code);
}

void Statement::check(int code) const {
  if (code != SQLITE_OK && code != SQLITE_ROW && code != SQLITE_DONE) {
    throw DatabaseError(std::string("database: ") + sqlite3_errmsg(database_));
  }
}

Statement& Statement::bind(std::int64_t value) {
  check(sqlite3_bind_int64(statement_.get(), ++position_, value));
  return *this;
}

Statement& Statement::bind(std::string_view value) {
  check(sqlite3_bind_text64(statement_.get(), ++position_, value.empty() ? "" : value.data(), value.size(), SQLITE_TRANSIENT, SQLITE_UTF8));
  return *this;
}

Statement& Statement::bindBytes(std::string_view value) {
  check(sqlite3_bind_blob64(statement_.get(), ++position_, value.empty() ? "" : value.data(), value.size(), SQLITE_TRANSIENT));
  return *this;
}

bool Statement::next() {
  const int code = sqlite3_step(statement_.get());
  check(code);
  return code == SQLITE_ROW;
}

void Statement::run() {
  while (next()) {
  }
  reset();
}

void Statement::reset() {
  sqlite3_reset(statement_.get());
  sqlite3_clear_bindings(statement_.get());
  position_ = 0;
}

std::int64_t Statement::number(int column) const {
  return sqlite3_column_int64(statement_.get(), column);
}

std::string Statement::text(int column) const {
  const void* data = sqlite3_column_blob(statement_.get(), column);
  const int size = sqlite3_column_bytes(statement_.get(), column);
  return data == nullptr ? std::string() : std::string(static_cast<const char*>(data), static_cast<std::size_t>(size));
}

Database::Database(const std::filesystem::path& path, Mode mode) {
  const std::u8string utf8Path = path.u8string();
  const int access = mode == Mode::readOnly ? SQLITE_OPEN_READONLY : mode == Mode::readWrite ? SQLITE_OPEN_READWRITE : SQLITE_OPEN_READWRITE | SQLITE_OPEN_CREATE;
  sqlite3* database = nullptr;
  const int code = sqlite3_open_v2(reinterpret_cast<const char*>(utf8Path.c_str()), &database, access | SQLITE_OPEN_FULLMUTEX, nullptr);
  database_.reset(database);
  if (code != SQLITE_OK) {
    throw DatabaseError("open database " + path.string() + ": " + (database == nullptr ? "out of memory" : sqlite3_errmsg(database)));
  }
  sqlite3_busy_timeout(database, busyTimeoutMs);
}

void Database::run(const char* queries) {
  if (sqlite3_exec(database_.get(), queries, nullptr, nullptr, nullptr) != SQLITE_OK) {
    throw DatabaseError(std::string("database: ") + sqlite3_errmsg(database_.get()));
  }
}

Statement Database::prepare(std::string_view query) const {
  return Statement(database_.get(), query);
}

void Database::inTransaction(const std::function<void()>& work) {
  run("BEGIN IMMEDIATE");
  try {
    work();
    run("COMMIT");
  } catch (...) {
    sqlite3_exec(database_.get(), "ROLLBACK", nullptr, nullptr, nullptr);
    throw;
  }
}

void Database::loadExtension(const std::filesystem::path& path, const char* entryPoint) {
  sqlite3_db_config(database_.get(), SQLITE_DBCONFIG_ENABLE_LOAD_EXTENSION, 1, nullptr);
  const std::u8string utf8Path = path.u8string();
  char* message = nullptr;
  const int code = sqlite3_load_extension(database_.get(), reinterpret_cast<const char*>(utf8Path.c_str()), entryPoint, &message);
  const std::string problem = message == nullptr ? "" : message;
  sqlite3_free(message);
  sqlite3_db_config(database_.get(), SQLITE_DBCONFIG_ENABLE_LOAD_EXTENSION, 0, nullptr);
  if (code != SQLITE_OK) {
    throw DatabaseError("load extension: " + problem);
  }
}

}
