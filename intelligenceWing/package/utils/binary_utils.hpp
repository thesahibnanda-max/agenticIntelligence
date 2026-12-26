#pragma once

#include <cstdint>
#include <cstring>
#include <stdexcept>
#include <string>
#include <string_view>
#include <type_traits>
#include <vector>

namespace intelligence::utils {

class BinaryWriter {
 public:
  template <typename Value>
  void write(Value value) {
    static_assert(std::is_arithmetic_v<Value>);
    data_.append(reinterpret_cast<const char*>(&value), sizeof(Value));
  }

  void write(std::string_view text) {
    write(static_cast<std::uint64_t>(text.size()));
    data_.append(text);
  }

  template <typename Value>
  void write(const std::vector<Value>& values) {
    static_assert(std::is_arithmetic_v<Value>);
    write(static_cast<std::uint64_t>(values.size()));
    data_.append(reinterpret_cast<const char*>(values.data()), values.size() * sizeof(Value));
  }

  std::string take() { return std::move(data_); }

 private:
  std::string data_;
};

class BinaryReader {
 public:
  explicit BinaryReader(std::string_view data) : data_(data) {}

  template <typename Value>
  Value read() {
    static_assert(std::is_arithmetic_v<Value>);
    Value value;
    std::memcpy(&value, take(sizeof(Value)), sizeof(Value));
    return value;
  }

  std::string readText() {
    const auto size = read<std::uint64_t>();
    const char* start = take(size);
    return std::string(start, static_cast<std::size_t>(size));
  }

  template <typename Value>
  std::vector<Value> readValues() {
    static_assert(std::is_arithmetic_v<Value>);
    const auto size = read<std::uint64_t>();
    if (size > data_.size() / sizeof(Value)) {
      throw std::runtime_error("model file is damaged");
    }
    const char* start = take(size * sizeof(Value));
    std::vector<Value> values(static_cast<std::size_t>(size));
    if (!values.empty()) {
      std::memcpy(values.data(), start, values.size() * sizeof(Value));
    }
    return values;
  }

 private:
  const char* take(std::uint64_t size) {
    if (size > data_.size() - position_) {
      throw std::runtime_error("model file is damaged");
    }
    const char* start = data_.data() + position_;
    position_ += static_cast<std::size_t>(size);
    return start;
  }

  std::string_view data_;
  std::size_t position_ = 0;
};

}
