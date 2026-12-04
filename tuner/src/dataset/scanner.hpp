#pragma once
#include <filesystem>
#include <string>
#include <vector>

namespace dataset {

struct ScannedFile {
  std::filesystem::path path;
  std::string language;  // "typescript", "cpp", "javascript", etc.
};

std::vector<ScannedFile> scan(
  const std::filesystem::path& root,
  const std::vector<std::string>& extensions = {}
);

}  // namespace dataset
