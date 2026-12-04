#include "config.hpp"
#include <fstream>
#include <stdexcept>
#include <nlohmann/json.hpp>

namespace training {

Config loadConfig(const std::filesystem::path& configPath) {
  std::ifstream f(configPath);
  if (!f) throw std::runtime_error("Config not found: " + configPath.string());

  nlohmann::json j;
  f >> j;

  Config cfg;
  cfg.modelPath        = j.value("model", "");
  cfg.dataPath         = j.value("data", "training.txt");
  cfg.outputAdapter    = j.value("output_adapter", "adapter.bin");
  cfg.llamaFinetunebin = j.value("llama_finetune_bin", "llama-finetune");
  cfg.loraR            = j.value("lora_r", 16);
  cfg.loraAlpha        = j.value("lora_alpha", 32);
  cfg.batchSize        = j.value("batch_size", 1);
  cfg.epochs           = j.value("epochs", 3);
  cfg.learningRate     = j.value("learning_rate", 0.0001f);
  cfg.useGpu           = j.value("use_gpu", false);
  cfg.threads          = j.value("threads", 4);

  if (cfg.modelPath.empty())
    throw std::runtime_error("Config must specify \"model\" path");

  return cfg;
}

void saveDefaultConfig(const std::filesystem::path& configPath) {
  nlohmann::json j = {
    {"model",             ""},
    {"data",              "training.txt"},
    {"output_adapter",    "adapter.bin"},
    {"llama_finetune_bin","llama-finetune"},
    {"lora_r",            16},
    {"lora_alpha",        32},
    {"batch_size",        1},
    {"epochs",            3},
    {"learning_rate",     0.0001},
    {"use_gpu",           false},
    {"threads",           4}
  };

  std::ofstream out(configPath);
  out << j.dump(2) << "\n";
}

}  // namespace training
