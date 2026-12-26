#include "embedding/text_embedder.hpp"

#include <llama.h>

#include <cmath>
#include <mutex>
#include <stdexcept>

namespace intelligence::embedding {

namespace {

constexpr int maxTokens = 512;

void prepareLibrary() {
  static std::once_flag once;
  std::call_once(once, [] {
    llama_log_set([](ggml_log_level, const char*, void*) {}, nullptr);
    llama_backend_init();
  });
}

}

void TextEmbedder::CloseModel::operator()(llama_model* model) const {
  llama_model_free(model);
}

void TextEmbedder::CloseContext::operator()(llama_context* context) const {
  llama_free(context);
}

void TextEmbedder::CloseBatch::operator()(llama_batch_ext* batch) const {
  llama_batch_ext_free(batch);
}

TextEmbedder::TextEmbedder(const std::filesystem::path& model, unsigned threads) {
  prepareLibrary();
  const std::u8string path = model.u8string();
  model_.reset(llama_model_load_from_file(reinterpret_cast<const char*>(path.c_str()), llama_model_default_params()));
  if (!model_) {
    throw std::runtime_error("load language model");
  }
  auto params = llama_context_default_params();
  params.embeddings = true;
  params.n_ctx = maxTokens;
  params.n_batch = maxTokens;
  params.n_ubatch = maxTokens;
  params.n_threads = static_cast<int>(threads);
  params.n_threads_batch = static_cast<int>(threads);
  context_.reset(llama_init_from_model(model_.get(), params));
  if (!context_) {
    throw std::runtime_error("start language model");
  }
  batch_.reset(llama_batch_ext_init(context_.get()));
  if (!batch_) {
    throw std::runtime_error("prepare language model");
  }
}

std::vector<float> TextEmbedder::embed(const std::string& text) {
  const llama_vocab* vocabulary = llama_model_get_vocab(model_.get());
  std::vector<llama_token> tokens(text.size() + 16);
  int count = llama_tokenize(vocabulary, text.data(), static_cast<int>(text.size()), tokens.data(), static_cast<int>(tokens.size()), true, false);
  if (count <= 0) {
    throw std::runtime_error("read text for language model");
  }
  count = std::min(count, maxTokens);
  llama_memory_clear(llama_get_memory(context_.get()), true);
  llama_batch_ext_clear(batch_.get());
  for (llama_pos position = 0; position < count; ++position) {
    const int index = llama_batch_ext_add_token(batch_.get(), 0, tokens[static_cast<std::size_t>(position)]);
    if (index < 0 || !llama_batch_ext_set_pos(batch_.get(), index, &position) || !llama_batch_ext_set_output_embd(batch_.get(), index, true)) {
      throw std::runtime_error("fill language model batch");
    }
  }
  if (llama_process(context_.get(), LLAMA_PROCESS_TYPE_ENCODE, batch_.get()) != 0) {
    throw std::runtime_error("run language model");
  }
  const float* values = llama_get_embeddings_seq(context_.get(), 0);
  if (values == nullptr) {
    throw std::runtime_error("read language model result");
  }
  std::vector<float> vector(values, values + llama_model_n_embd(model_.get()));
  float length = 0;
  for (const float value : vector) {
    length += value * value;
  }
  length = std::sqrt(length);
  if (!(length > 0)) {
    throw std::runtime_error("language model gave an empty result");
  }
  for (float& value : vector) {
    value /= length;
  }
  return vector;
}

}
