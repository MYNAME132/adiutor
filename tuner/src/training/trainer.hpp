#pragma once
#include "config.hpp"

namespace training {

// Runs llama-finetune as a subprocess and streams its output.
// Returns true on success.
bool runTraining(const Config& cfg);

// Merges the LoRA adapter into the base model using llama-export-lora.
// outputPath: where to write the merged GGUF.
bool mergeAdapter(
  const std::filesystem::path& modelPath,
  const std::filesystem::path& adapterPath,
  const std::filesystem::path& outputPath
);

}  // namespace training
