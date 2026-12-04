#pragma once
#include <string>

struct llama_model;
struct llama_context;

namespace embed {

class Runner {
public:
  Runner(llama_model* model, llama_context* ctx);
  int run(const std::string& text);

private:
  llama_model*   model_;
  llama_context* ctx_;
};

} // namespace embed
