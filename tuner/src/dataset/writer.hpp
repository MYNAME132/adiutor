#pragma once
#include <filesystem>
#include <vector>
#include "formatter.hpp"

namespace dataset {

struct WriteStats {
  size_t fileCount;
  size_t pairCount;
  size_t byteCount;
};

WriteStats writeDataset(
  const std::vector<TrainingPair>& pairs,
  const std::filesystem::path& outputPath
);

}  // namespace dataset
