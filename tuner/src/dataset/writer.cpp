#include "writer.hpp"
#include "formatter.hpp"
#include <fstream>
#include <stdexcept>

namespace dataset {

WriteStats writeDataset(
  const std::vector<TrainingPair>& pairs,
  const std::filesystem::path& outputPath
) {
  std::ofstream out(outputPath);
  if (!out) throw std::runtime_error("Cannot open output file: " + outputPath.string());

  WriteStats stats{};
  for (const auto& pair : pairs) {
    const std::string formatted = formatChatML(pair);
    out << formatted << "\n";
    stats.pairCount++;
    stats.byteCount += formatted.size();
  }

  return stats;
}

}  // namespace dataset
