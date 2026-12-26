#include "normalization/normalization.hpp"

#include <algorithm>
#include <array>
#include <vector>

#include "utils/text_utils.hpp"

namespace intelligence::normalization {

namespace {

constexpr std::size_t maxNameBytes = 80;
constexpr std::size_t maxGoalBytes = 300;
constexpr std::size_t maxCommandBytes = 20000;

bool isAnyOf(std::string_view value, std::initializer_list<std::string_view> options) {
  return std::find(options.begin(), options.end(), value) != options.end();
}

std::vector<std::vector<std::string>> simpleCommands(std::string_view text) {
  std::vector<std::vector<std::string>> commands(1);
  std::string word;
  bool hasWord = false;
  char quote = 0;
  const auto finishWord = [&] {
    if (hasWord) {
      commands.back().push_back(word);
    }
    word.clear();
    hasWord = false;
  };
  const auto finishCommand = [&] {
    finishWord();
    if (!commands.back().empty()) {
      commands.emplace_back();
    }
  };
  for (std::size_t i = 0; i < text.size(); ++i) {
    const char character = text[i];
    if (quote != 0) {
      if (character == quote) {
        quote = 0;
      } else if (character == '\\' && quote == '"' && i + 1 < text.size()) {
        word += text[++i];
      } else {
        word += character;
      }
      continue;
    }
    switch (character) {
      case '\'':
      case '"':
        quote = character;
        hasWord = true;
        break;
      case '\\':
        if (i + 1 < text.size() && text[i + 1] != '\n') {
          word += text[i + 1];
          hasWord = true;
        }
        ++i;
        break;
      case ' ':
      case '\t':
        finishWord();
        break;
      case '\n':
      case ';':
      case '&':
      case '|':
      case '(':
      case ')':
        finishCommand();
        break;
      default:
        word += character;
        hasWord = true;
    }
  }
  finishCommand();
  if (commands.back().empty()) {
    commands.pop_back();
  }
  return commands;
}

bool isAssignment(std::string_view word) {
  const std::size_t equals = word.find('=');
  if (equals == std::string_view::npos || equals == 0) {
    return false;
  }
  return std::all_of(word.begin(), word.begin() + static_cast<std::ptrdiff_t>(equals), [](char character) {
    return (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9') || character == '_';
  });
}

bool isPlainWord(std::string_view word) {
  return !word.empty() && word.size() <= 30 && std::all_of(word.begin(), word.end(), [](char character) {
    return (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9') || character == '-' || character == '_' || character == ':' || character == '.';
  });
}

std::string baseName(std::string_view path) {
  const std::size_t slash = path.find_last_of("/\\");
  return std::string(slash == std::string_view::npos ? path : path.substr(slash + 1));
}

std::string nameOfCommand(const std::vector<std::string>& words) {
  std::size_t start = 0;
  while (start < words.size() && (isAssignment(words[start]) || isAnyOf(words[start], {"sudo", "time", "env", "command", "exec", "nohup", "then", "do", "else", "{", "!", "if", "while"}))) {
    ++start;
  }
  if (start >= words.size()) {
    return "";
  }
  const std::string name = baseName(words[start]);
  if (!isPlainWord(name) || isAnyOf(name, {"cd", "echo", "export", "set", "source", "for", "done", "fi", "}", "pwd", "true", "sleep", "mkdir", "printf"})) {
    return "";
  }
  if (isAnyOf(name, {"go", "git", "npm", "pnpm", "yarn", "bun", "docker", "cargo", "kubectl", "gh", "make", "brew", "pip", "uv", "poetry", "dotnet", "mvn", "gradle", "terraform", "aws", "gcloud", "npx", "bundle", "rails", "composer", "swift", "zig", "deno"})) {
    for (std::size_t i = start + 1; i < words.size(); ++i) {
      if (words[i].rfind('-', 0) == 0) {
        continue;
      }
      if (words[i].find('/') == std::string::npos && isPlainWord(words[i])) {
        return name + " " + words[i];
      }
      break;
    }
  }
  return name;
}

}

std::string text(std::string_view value) {
  return utils::trim(value);
}

std::string modelName(std::string_view name) {
  std::string value = utils::lower(utils::trim(name));
  if (!value.empty() && value.front() == '<') {
    return "";
  }
  if (!value.empty() && value.back() == ']') {
    value = utils::trim(std::string_view(value).substr(0, value.find('[')));
  }
  if (const std::size_t start = value.rfind("claude-"); start != std::string::npos && start > 0) {
    value = value.substr(start);
  }
  value = value.substr(0, value.find('@'));
  const auto isNumber = [](std::string_view part) { return !part.empty() && std::all_of(part.begin(), part.end(), [](char digit) { return digit >= '0' && digit <= '9'; }); };
  while (true) {
    const std::size_t dash = value.rfind('-');
    if (dash == std::string::npos || dash == 0) {
      return value;
    }
    const std::string_view ending = std::string_view(value).substr(dash + 1);
    const bool isDate = ending.size() == 8 && isNumber(ending);
    bool isRelease = false;
    if (ending.size() > 1 && ending.front() == 'v') {
      const auto parts = utils::split(ending.substr(1), ':');
      isRelease = std::all_of(parts.begin(), parts.end(), isNumber);
    }
    if (ending != "latest" && !isDate && !isRelease) {
      return value;
    }
    value.resize(dash);
  }
}

std::string commandName(std::string_view command) {
  const auto commands = simpleCommands(command.substr(0, maxCommandBytes));
  std::string fallback;
  for (const auto& words : commands) {
    if (const std::string name = nameOfCommand(words); !name.empty()) {
      return utils::shorten(name, maxNameBytes);
    }
    if (fallback.empty() && !words.empty() && isPlainWord(words.front()) && !isAssignment(words.front())) {
      fallback = words.front();
    }
  }
  return utils::shorten(fallback, maxNameBytes);
}

std::string callName(std::string_view type, std::string_view tool, const utils::Json& input) {
  std::string detail;
  if (type == "CLI_CALL") {
    detail = commandName(utils::textField(input, "command"));
  } else if (type == "SUBAGENT_CALL") {
    detail = utils::trim(utils::textField(input, "subagent_type"));
  } else if (type == "SKILL_CALL") {
    detail = utils::trim(utils::textField(input, "skill"));
  }
  const std::string name = utils::trim(tool);
  return utils::shorten(detail.empty() ? name : name + " " + detail, maxNameBytes);
}

std::string goal(std::string_view value) {
  std::string cleaned;
  for (const char character : utils::trim(value)) {
    const bool isSpace = character == ' ' || (character >= '\t' && character <= '\r');
    if (!isSpace) {
      cleaned += character;
    } else if (!cleaned.empty() && cleaned.back() != ' ') {
      cleaned += ' ';
    }
  }
  return utils::shorten(cleaned, maxGoalBytes);
}

std::uint64_t inputHash(std::string_view tool, const utils::Json& input, std::string_view workingDirectory) {
  const std::string command = utils::textField(input, "command");
  const std::string content = command.empty() ? utils::toText(input) : command + "\n" + std::string(workingDirectory);
  return utils::hashOf(content, utils::hashOf(tool));
}

std::uint64_t changedFileHash(std::string_view type, const utils::Json& input) {
  if (type != "FILE_WRITE") {
    return 0;
  }
  std::string path = utils::textField(input, "file_path");
  if (path.empty()) {
    path = utils::textField(input, "notebook_path");
  }
  return path.empty() ? 0 : utils::hashOf(path);
}

}
