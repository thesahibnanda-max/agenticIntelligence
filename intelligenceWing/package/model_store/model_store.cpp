#include "model_store/model_store.hpp"

#include <system_error>

#include "system/log.hpp"
#include "utils/file_utils.hpp"
#include "utils/text_utils.hpp"

namespace intelligence::model_store {

void ModelStore::save(const SaveParams& params) {
  std::filesystem::create_directories(folder_);
  const auto files = repository_.modelFiles(params.name);
  const std::int64_t version = files.empty() ? 1 : files.front().version + 1;
  const std::string file = params.name + "-" + std::to_string(version) + ".model";
  utils::writeFileSafely(folder_ / file, params.content);
  repository_.saveModelFile({params.name, version, file, utils::hashOf(params.content), params.trainedSteps, params.checks});
  for (const auto& old : repository_.removeOldModelFiles(params.name)) {
    std::error_code ignored;
    std::filesystem::remove(folder_ / old, ignored);
  }
}

std::optional<repository::ModelFile> ModelStore::latest(const std::string& name) {
  const auto files = repository_.modelFiles(name);
  return files.empty() ? std::nullopt : std::optional(files.front());
}

bool ModelStore::open(const std::string& name, const std::function<void(const std::string&)>& use) {
  for (const auto& file : repository_.modelFiles(name)) {
    try {
      const std::string content = utils::readFile(folder_ / file.file);
      if (utils::hashOf(content) != file.hash) {
        throw std::runtime_error("file was changed or damaged");
      }
      use(content);
      return true;
    } catch (const std::exception& error) {
      system::log("model " + file.file + " can't be used: " + error.what());
    }
  }
  return false;
}

}
