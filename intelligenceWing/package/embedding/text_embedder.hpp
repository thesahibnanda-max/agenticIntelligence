#pragma once

#include <filesystem>
#include <memory>
#include <string>
#include <vector>

struct llama_model;
struct llama_context;
struct llama_batch_ext;

namespace intelligence::embedding {

class TextEmbedder {
 public:
  TextEmbedder(const std::filesystem::path& model, unsigned threads);

  std::vector<float> embed(const std::string& text);

 private:
  struct CloseModel {
    void operator()(llama_model* model) const;
  };
  struct CloseContext {
    void operator()(llama_context* context) const;
  };
  struct CloseBatch {
    void operator()(llama_batch_ext* batch) const;
  };

  std::unique_ptr<llama_model, CloseModel> model_;
  std::unique_ptr<llama_context, CloseContext> context_;
  std::unique_ptr<llama_batch_ext, CloseBatch> batch_;
};

}
