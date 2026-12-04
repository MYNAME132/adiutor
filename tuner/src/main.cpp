#include <filesystem>
#include <iostream>
#include <string>
#include <vector>

#include "dataset/scanner.hpp"
#include "dataset/formatter.hpp"
#include "dataset/writer.hpp"
#include "training/config.hpp"
#include "training/trainer.hpp"
#include "eval/runner.hpp"
#include "eval/diff.hpp"

namespace fs = std::filesystem;

// ---------------------------------------------------------------------------
// Tiny argument parser
// ---------------------------------------------------------------------------
struct Args {
  std::string get(const std::string& flag, const std::string& def = "") const {
    for (size_t i = 0; i + 1 < tokens.size(); ++i)
      if (tokens[i] == flag) return tokens[i + 1];
    return def;
  }
  bool has(const std::string& flag) const {
    for (const auto& t : tokens)
      if (t == flag) return true;
    return false;
  }
  std::vector<std::string> tokens;
};

// ---------------------------------------------------------------------------
// Subcommand: dataset
//   tuner dataset --dir <path> --out <file> [--ext .ts,.cpp]
// ---------------------------------------------------------------------------
int cmdDataset(const Args& args) {
  const std::string dir = args.get("--dir");
  const std::string out = args.get("--out", "training.txt");

  if (dir.empty()) {
    std::cerr << "Usage: tuner dataset --dir <project-dir> [--out training.txt]\n";
    return 1;
  }

  std::cout << "[dataset] Scanning " << dir << " ...\n";
  const auto files = dataset::scan(fs::path(dir));
  std::cout << "[dataset] Found " << files.size() << " source files\n";

  std::vector<dataset::TrainingPair> allPairs;
  size_t processed = 0;
  for (const auto& file : files) {
    try {
      auto pairs = dataset::extractPairs(file);
      for (auto& p : pairs) allPairs.push_back(std::move(p));
    } catch (const std::exception& e) {
      std::cerr << "[dataset] Skipping " << file.path << ": " << e.what() << "\n";
    }
    ++processed;
    if (processed % 500 == 0) {
      std::cout << "[dataset] " << processed << "/" << files.size()
                << " files processed, " << allPairs.size() << " pairs so far\n" << std::flush;
    }
  }
  std::cout << "[dataset] Extracted " << allPairs.size() << " instruction-response pairs\n";

  if (allPairs.empty()) {
    std::cerr << "[dataset] No pairs found — make sure your code has comments above functions\n";
    return 1;
  }

  const auto stats = dataset::writeDataset(allPairs, fs::path(out));
  std::cout << "[dataset] Written " << stats.pairCount << " pairs ("
            << stats.byteCount / 1024 << " KB) to " << out << "\n";
  return 0;
}

// ---------------------------------------------------------------------------
// Subcommand: train
//   tuner train --config config.json
//   tuner train --init   (write a default config.json and exit)
// ---------------------------------------------------------------------------
int cmdTrain(const Args& args) {
  if (args.has("--init")) {
    training::saveDefaultConfig(fs::path("config.json"));
    std::cout << "[train] Default config written to config.json — fill in \"model\" path and run again\n";
    return 0;
  }

  const std::string cfgPath = args.get("--config", "config.json");
  try {
    const training::Config cfg = training::loadConfig(fs::path(cfgPath));
    std::cout << "[train] Model:   " << cfg.modelPath  << "\n"
              << "[train] Data:    " << cfg.dataPath   << "\n"
              << "[train] Adapter: " << cfg.outputAdapter << "\n"
              << "[train] LoRA r=" << cfg.loraR << " alpha=" << cfg.loraAlpha
              << " lr=" << cfg.learningRate << " epochs=" << cfg.epochs << "\n"
              << "[train] Starting — this will take a while on CPU...\n\n";

    return training::runTraining(cfg) ? 0 : 1;
  } catch (const std::exception& e) {
    std::cerr << "[train] Error: " << e.what() << "\n";
    return 1;
  }
}

// ---------------------------------------------------------------------------
// Subcommand: merge
//   tuner merge --model base.gguf --lora adapter.bin --out merged.gguf
// ---------------------------------------------------------------------------
int cmdMerge(const Args& args) {
  const std::string model   = args.get("--model");
  const std::string lora    = args.get("--lora");
  const std::string output  = args.get("--out");

  if (model.empty() || lora.empty() || output.empty()) {
    std::cerr << "Usage: tuner merge --model base.gguf --lora adapter.bin --out merged.gguf\n";
    return 1;
  }

  std::cout << "[merge] Merging " << lora << " into " << model << " -> " << output << "\n";
  return training::mergeAdapter(fs::path(model), fs::path(lora), fs::path(output)) ? 0 : 1;
}

// ---------------------------------------------------------------------------
// Subcommand: eval
//   tuner eval --model model.gguf --prompts test-prompts.txt [--before base.gguf]
// ---------------------------------------------------------------------------
int cmdEval(const Args& args) {
  const std::string model   = args.get("--model");
  const std::string prompts = args.get("--prompts");
  const std::string base    = args.get("--before");  // optional: compare mode

  if (model.empty() || prompts.empty()) {
    std::cerr << "Usage: tuner eval --model model.gguf --prompts prompts.txt [--before base.gguf]\n";
    return 1;
  }

  try {
    if (!base.empty()) {
      std::cout << "[eval] Running base model...\n";
      const auto beforeResults = eval::runFile(fs::path(base), fs::path(prompts));
      std::cout << "[eval] Running fine-tuned model...\n";
      const auto afterResults  = eval::runFile(fs::path(model), fs::path(prompts));
      eval::printComparison(beforeResults, afterResults);
    } else {
      const auto results = eval::runFile(fs::path(model), fs::path(prompts));
      for (const auto& r : results) {
        std::cout << "\n--- Prompt ---\n" << r.prompt
                  << "\n--- Response ---\n" << r.response
                  << "\n[" << r.tokensPerSec << " tok/s]\n";
      }
    }
  } catch (const std::exception& e) {
    std::cerr << "[eval] Error: " << e.what() << "\n";
    return 1;
  }
  return 0;
}

// ---------------------------------------------------------------------------
// Entry point
// ---------------------------------------------------------------------------
int main(int argc, char** argv) {
  if (argc < 2) {
    std::cout << "tuner — LLM fine-tuning toolkit\n\n"
              << "  tuner dataset  --dir <path> --out training.txt\n"
              << "  tuner train    --config config.json  (or --init to generate config)\n"
              << "  tuner merge    --model base.gguf --lora adapter.bin --out merged.gguf\n"
              << "  tuner eval     --model model.gguf --prompts prompts.txt [--before base.gguf]\n";
    return 0;
  }

  Args args;
  for (int i = 2; i < argc; ++i) args.tokens.push_back(argv[i]);

  const std::string sub = argv[1];
  if (sub == "dataset") return cmdDataset(args);
  if (sub == "train")   return cmdTrain(args);
  if (sub == "merge")   return cmdMerge(args);
  if (sub == "eval")    return cmdEval(args);

  std::cerr << "Unknown subcommand: " << sub << "\n";
  return 1;
}
