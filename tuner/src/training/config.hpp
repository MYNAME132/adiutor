#pragma once
#include <filesystem>
#include <string>

namespace training {

struct Config {
  std::filesystem::path modelPath;
  std::filesystem::path dataPath;
  std::filesystem::path outputAdapter;
  std::filesystem::path llamaFinetunebin;  // path to the llama-finetune binary

  int   loraR         = 16;
  int   loraAlpha     = 32;
  int   batchSize     = 1;
  int   epochs        = 3;
  float learningRate  = 0.0001f;
  bool  useGpu        = false;
  int   threads       = 4;
};

Config loadConfig(const std::filesystem::path& configPath);
void   saveDefaultConfig(const std::filesystem::path& configPath);

}  // namespace training
