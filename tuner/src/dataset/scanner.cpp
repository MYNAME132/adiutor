#include "scanner.hpp"
#include <algorithm>
#include <unordered_map>

namespace dataset {

namespace {

const std::unordered_map<std::string, std::string> EXT_TO_LANG = {
  {".ts",   "typescript"},
  {".tsx",  "typescript"},
  {".js",   "javascript"},
  {".jsx",  "javascript"},
  {".cpp",  "cpp"},
  {".cxx",  "cpp"},
  {".cc",   "cpp"},
  {".c",    "c"},
  {".hpp",  "cpp"},
  {".h",    "cpp"},
  {".rs",   "rust"},
  {".go",   "go"},
  {".py",   "python"},
};

bool shouldSkipDir(const std::string& name) {
  static const std::vector<std::string> SKIP = {
    "node_modules", ".git", "dist", "build", ".cache", "__pycache__", "target"
  };
  return std::find(SKIP.begin(), SKIP.end(), name) != SKIP.end();
}

}  // namespace

std::vector<ScannedFile> scan(
  const std::filesystem::path& root,
  const std::vector<std::string>& extensions
) {
  std::vector<ScannedFile> results;

  auto iter = std::filesystem::recursive_directory_iterator(
    root,
    std::filesystem::directory_options::skip_permission_denied
  );

  for (auto it = std::filesystem::begin(iter); it != std::filesystem::end(iter); ++it) {
    if (it->is_directory() && shouldSkipDir(it->path().filename().string())) {
      it.disable_recursion_pending();
      continue;
    }
    if (!it->is_regular_file()) continue;

    const auto ext = it->path().extension().string();
    auto langIt = EXT_TO_LANG.find(ext);
    if (langIt == EXT_TO_LANG.end()) continue;

    if (!extensions.empty()) {
      if (std::find(extensions.begin(), extensions.end(), ext) == extensions.end()) continue;
    }

    results.push_back({it->path(), langIt->second});
  }

  return results;
}

}  // namespace dataset
