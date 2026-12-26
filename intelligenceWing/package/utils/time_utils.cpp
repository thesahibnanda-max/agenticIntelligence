#include "utils/time_utils.hpp"

#include <chrono>
#include <cstdio>

namespace intelligence::utils {

namespace {

std::optional<int> number(std::string_view text, std::size_t start, std::size_t length) {
  if (start + length > text.size()) {
    return std::nullopt;
  }
  int value = 0;
  for (std::size_t i = start; i < start + length; ++i) {
    if (text[i] < '0' || text[i] > '9') {
      return std::nullopt;
    }
    value = value * 10 + (text[i] - '0');
  }
  return value;
}

bool has(std::string_view text, std::size_t position, char character) {
  return position < text.size() && text[position] == character;
}

}

std::int64_t nowMicroseconds() {
  return std::chrono::duration_cast<std::chrono::microseconds>(std::chrono::system_clock::now().time_since_epoch()).count();
}

std::optional<std::int64_t> timestampToMicroseconds(std::string_view text) {
  const auto year = number(text, 0, 4), month = number(text, 5, 2), day = number(text, 8, 2);
  const auto hour = number(text, 11, 2), minute = number(text, 14, 2), second = number(text, 17, 2);
  if (!year || !month || !day || !hour || !minute || !second) {
    return std::nullopt;
  }
  if (!has(text, 4, '-') || !has(text, 7, '-') || !(has(text, 10, 'T') || has(text, 10, 't')) || !has(text, 13, ':') || !has(text, 16, ':')) {
    return std::nullopt;
  }
  const std::chrono::year_month_day date{std::chrono::year(*year), std::chrono::month(static_cast<unsigned>(*month)), std::chrono::day(static_cast<unsigned>(*day))};
  if (!date.ok() || *hour > 23 || *minute > 59 || *second > 60) {
    return std::nullopt;
  }

  std::size_t position = 19;
  std::int64_t fraction = 0;
  if (has(text, position, '.')) {
    ++position;
    std::size_t digits = 0;
    for (; position < text.size() && text[position] >= '0' && text[position] <= '9'; ++position, ++digits) {
      if (digits < 6) {
        fraction = fraction * 10 + (text[position] - '0');
      }
    }
    if (digits == 0) {
      return std::nullopt;
    }
    for (; digits < 6; ++digits) {
      fraction *= 10;
    }
  }

  std::int64_t offsetMinutes = 0;
  if (has(text, position, 'Z') || has(text, position, 'z')) {
    ++position;
  } else if (has(text, position, '+') || has(text, position, '-')) {
    const auto offsetHour = number(text, position + 1, 2), offsetMinute = number(text, position + 4, 2);
    if (!offsetHour || !offsetMinute || *offsetHour > 23 || *offsetMinute > 59 || !has(text, position + 3, ':')) {
      return std::nullopt;
    }
    offsetMinutes = (*offsetHour * 60 + *offsetMinute) * (text[position] == '-' ? -1 : 1);
    position += 6;
  } else {
    return std::nullopt;
  }
  if (position != text.size()) {
    return std::nullopt;
  }

  const std::int64_t days = std::chrono::sys_days(date).time_since_epoch().count();
  const std::int64_t seconds = days * 86400 + *hour * 3600 + *minute * 60 + *second - offsetMinutes * 60;
  return seconds * 1'000'000 + fraction;
}

std::string microsecondsToTimestamp(std::int64_t microseconds) {
  const std::chrono::sys_time<std::chrono::microseconds> time{std::chrono::microseconds(microseconds)};
  const auto day = std::chrono::floor<std::chrono::days>(time);
  const std::chrono::year_month_day date(day);
  const std::chrono::hh_mm_ss clock(time - day);
  char text[64];
  std::snprintf(text, sizeof(text), "%04d-%02u-%02uT%02d:%02d:%02d.%06dZ", static_cast<int>(date.year()), static_cast<unsigned>(date.month()), static_cast<unsigned>(date.day()),
                static_cast<int>(clock.hours().count()), static_cast<int>(clock.minutes().count()), static_cast<int>(clock.seconds().count()), static_cast<int>(clock.subseconds().count()));
  return text;
}

}
