#include "pooler.hpp"
#include "llama.h"
#include <iostream>
#include <stdexcept>

namespace embed {

std::vector<float> Pooler::pool(llama_context* ctx, int n_embd) const {
  // prefer sequence-level mean-pooled embedding (requires pooling_type=MEAN in context params)
  const float* raw = llama_get_embeddings_seq(ctx, 0);

  if (!raw) {
    std::cout << "[pooler] seq embedding unavailable — falling back to last token\n";
    raw = llama_get_embeddings(ctx);
  }

  if (!raw) {
    throw std::runtime_error("model returned no embedding");
  }

  std::cout << "[pooler] pooled — " << n_embd << " dims\n";
  return std::vector<float>(raw, raw + n_embd);
}

} // namespace embed
