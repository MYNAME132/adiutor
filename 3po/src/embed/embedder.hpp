#pragma once
#include <memory>
#include <string>
#include <vector>
#include "preprocessor.hpp"
#include "runner.hpp"
#include "pooler.hpp"
#include "normalizer.hpp"

namespace embed {

class Embedder {
public:
  Embedder(const std::string& model_path, int n_gpu_layers);
  ~Embedder();

  std::vector<float> embed(const EmbedRequest& req);
  int                n_embd() const;

private:
  llama_model*            model_;
  llama_context*          ctx_;
  int                     n_embd_;
  Preprocessor            preprocessor_;
  std::unique_ptr<Runner> runner_;
  Pooler                  pooler_;
  Normalizer              normalizer_;
};

} // namespace embed
