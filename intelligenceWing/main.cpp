#include <cstdio>
#include <cstdlib>
#include <exception>
#include <string>

#include "app/app.hpp"
#include "files/files.hpp"
#include "system/log.hpp"

int main(int count, char** arguments) {
  const std::string command = count > 1 ? arguments[1] : "";
  int code = 1;
  try {
    if (command == "version") {
      std::puts(INTELLIGENCE_VERSION);
      return 0;
    }
    if (command == "licences") {
      const auto text = intelligence::files::licences();
      std::fwrite(text.data(), 1, text.size(), stdout);
      return 0;
    }
    code = intelligence::app::App().run(command);
  } catch (const std::exception& error) {
    intelligence::system::log(error.what());
  }
  std::fflush(nullptr);
  std::_Exit(code);
}
