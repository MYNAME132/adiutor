#include "runner.hpp"
#include "llama.h"
#include <iostream>
#include <stdexcept>
#include <vector>

namespace embed {

Runner::Runner(llama_model* model, llama_context* ctx)
  : model_(model), ctx_(ctx) {}

int Runner::run(const std::string& text) {
  std::vector<llama_token> tokens(512);

  int n = llama_tokenize(
    model_,
    text.c_str(),
    static_cast<int32_t>(text.size()),
    tokens.data(),
    static_cast<int32_t>(tokens.size()),
    /*add_special=*/true,
    /*parse_special=*/false
  );

  if (n < 0) {
    throw std::runtime_error("tokenization failed: input too long for context");
  }

  tokens.resize(static_cast<size_t>(n));
  std::cout << "[runner] tokenized — " << n << " tokens\n";

  llama_kv_cache_clear(ctx_);

  llama_batch batch = llama_batch_get_one(tokens.data(), n, 0, 0);

  if (llama_decode(ctx_, batch) != 0) {
    throw std::runtime_error("llama_decode failed");
  }

  std::cout << "[runner] decode complete\n";
  return n;
}

} // namespace embed
