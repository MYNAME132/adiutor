#include "embedder.hpp"
#include "llama.h"
#include <iostream>
#include <stdexcept>

namespace embed {

Embedder::Embedder(const std::string& model_path, int n_gpu_layers) {
  llama_backend_init();

  llama_model_params mparams = llama_model_default_params();
  mparams.n_gpu_layers       = n_gpu_layers;

  std::cout << "[embedder] loading model: " << model_path
            << " (gpu_layers=" << n_gpu_layers << ")\n";

  model_ = llama_load_model_from_file(model_path.c_str(), mparams);
  if (!model_) {
    throw std::runtime_error("failed to load model: " + model_path);
  }

  llama_context_params cparams = llama_context_default_params();
  cparams.n_ctx                = 512;
  cparams.embeddings           = true;
  cparams.pooling_type         = LLAMA_POOLING_TYPE_MEAN;

  ctx_ = llama_new_context_with_model(model_, cparams);
  if (!ctx_) {
    throw std::runtime_error("failed to create llama context");
  }

  n_embd_ = llama_n_embd(model_);
  runner_ = std::make_unique<Runner>(model_, ctx_);

  std::cout << "[embedder] ready — " << n_embd_ << " dims\n";
}

Embedder::~Embedder() {
  if (ctx_)   { llama_free(ctx_); }
  if (model_) { llama_free_model(model_); }
  llama_backend_free();
}

std::vector<float> Embedder::embed(const EmbedRequest& req) {
  std::string        text = preprocessor_.prepare(req);
  runner_->run(text);
  std::vector<float> vec  = pooler_.pool(ctx_, n_embd_);
  normalizer_.normalize(vec);
  return vec;
}

int Embedder::n_embd() const {
  return n_embd_;
}

} // namespace embed
