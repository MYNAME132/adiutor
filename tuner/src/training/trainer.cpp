#include "trainer.hpp"
#include <array>
#include <cstdio>
#include <iostream>
#include <sstream>
#include <stdexcept>

namespace training {

namespace {

// Run a command, streaming its stdout/stderr to the terminal.
// Returns the process exit code.
int runStreamed(const std::string& cmd) {
  std::cout << "[tuner] $ " << cmd << "\n" << std::flush;

  FILE* pipe = popen(cmd.c_str(), "r");
  if (!pipe) throw std::runtime_error("Failed to launch: " + cmd);

  std::array<char, 256> buf;
  while (fgets(buf.data(), buf.size(), pipe)) {
    std::cout << buf.data() << std::flush;
  }

  return pclose(pipe);
}

std::string quoted(const std::filesystem::path& p) {
  return "\"" + p.string() + "\"";
}

}  // namespace

bool runTraining(const Config& cfg) {
  // Build the llama-finetune command line.
  // Docs: https://github.com/ggerganov/llama.cpp/tree/master/examples/finetune
  std::ostringstream cmd;
  cmd << quoted(cfg.llamaFinetunebin)
      << " --model-base "    << quoted(cfg.modelPath)
      << " --lora-out "      << quoted(cfg.outputAdapter)
      << " --train-data "    << quoted(cfg.dataPath)
      << " --lora-r "        << cfg.loraR
      << " --lora-alpha "    << cfg.loraAlpha
      << " --batch "         << cfg.batchSize
      << " --epochs "        << cfg.epochs
      << " --learning-rate " << cfg.learningRate
      << " --threads "       << cfg.threads;

  if (!cfg.useGpu) {
    cmd << " --n-gpu-layers 0";
  }

  const int rc = runStreamed(cmd.str());
  if (rc != 0) {
    std::cerr << "[tuner] llama-finetune exited with code " << rc << "\n";
    return false;
  }
  return true;
}

bool mergeAdapter(
  const std::filesystem::path& modelPath,
  const std::filesystem::path& adapterPath,
  const std::filesystem::path& outputPath
) {
  // llama-export-lora merges adapter back into the base model weights.
  std::ostringstream cmd;
  cmd << "llama-export-lora"
      << " --model "   << quoted(modelPath)
      << " --lora "    << quoted(adapterPath)
      << " --output "  << quoted(outputPath);

  const int rc = runStreamed(cmd.str());
  if (rc != 0) {
    std::cerr << "[tuner] llama-export-lora exited with code " << rc << "\n";
    return false;
  }
  return true;
}

}  // namespace training
