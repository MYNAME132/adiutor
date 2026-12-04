#pragma once
#include <vector>

struct llama_context;

namespace embed {

class Pooler {
public:
  std::vector<float> pool(llama_context* ctx, int n_embd) const;
};

} // namespace embed
