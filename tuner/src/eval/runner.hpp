#pragma once
#include <filesystem>
#include <string>
#include <vector>

namespace eval {

struct EvalResult {
  std::string prompt;
  std::string response;
  double tokensPerSec;
};

EvalResult runPrompt(
  const std::filesystem::path& modelPath,
  const std::string& prompt,
  int maxTokens = 512
);

std::vector<EvalResult> runFile(
  const std::filesystem::path& modelPath,
  const std::filesystem::path& promptsFile,
  int maxTokens = 512
);

}  // namespace eval  
