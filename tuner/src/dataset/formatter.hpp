#pragma once
#include <string>
#include <vector>
#include "scanner.hpp"

namespace dataset {

struct TrainingPair {
  std::string instruction;
  std::string response;
};

// Extract instruction-response pairs from a single source file.
// Looks for comment-before-function patterns.
std::vector<TrainingPair> extractPairs(const ScannedFile& file);

// Format a pair into the ChatML instruction template used by qwen2.5-coder.
std::string formatChatML(const TrainingPair& pair);

}  // namespace dataset
