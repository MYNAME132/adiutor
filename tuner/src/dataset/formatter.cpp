#include "formatter.hpp"
#include <fstream>
#include <regex>
#include <sstream>

namespace dataset {

namespace {

// Read the full file into a string.
std::string readFile(const std::filesystem::path& path) {
  std::ifstream f(path);
  if (!f) return {};
  return {std::istreambuf_iterator<char>(f), std::istreambuf_iterator<char>()};
}

// Strip leading // or * characters from a comment block.
std::string cleanComment(const std::string& raw) {
  std::istringstream ss(raw);
  std::string line, result;
  while (std::getline(ss, line)) {
    // Strip leading whitespace, //, *, /*
    size_t start = line.find_first_not_of(" \t/*");
    if (start != std::string::npos) {
      if (!result.empty()) result += ' ';
      result += line.substr(start);
    }
  }
  return result;
}

// Extract the function body starting at the opening brace.
std::string extractBody(const std::string& src, size_t bracePos) {
  int depth = 0;
  size_t start = bracePos;
  for (size_t i = bracePos; i < src.size(); ++i) {
    if (src[i] == '{') ++depth;
    else if (src[i] == '}') {
      --depth;
      if (depth == 0) return src.substr(start, i - start + 1);
    }
  }
  return {};
}

// Line-by-line comment+function extractor — avoids catastrophic regex backtracking.
std::vector<TrainingPair> extractFromSource(const std::string& src, const std::string& /*lang*/) {
  std::vector<TrainingPair> pairs;
  std::istringstream ss(src);
  std::vector<std::string> lines;
  std::string line;
  while (std::getline(ss, line)) lines.push_back(line);

  // Simple patterns we look for on a per-line basis
  static const std::regex COMMENT_LINE(R"(^\s*(//.+|/\*.+))");
  static const std::regex FUNC_LINE(
    R"(^\s*(export\s+)?(async\s+)?(function\s+\w+|const\s+\w+\s*=|[A-Za-z_]\w+\s+[A-Za-z_]\w+\s*\())");

  std::vector<std::string> pendingComment;

  for (size_t i = 0; i < lines.size(); ++i) {
    const std::string& l = lines[i];

    if (std::regex_search(l, COMMENT_LINE)) {
      std::string cleaned = cleanComment(l);
      if (!cleaned.empty()) pendingComment.push_back(cleaned);
      continue;
    }

    if (!pendingComment.empty() && std::regex_search(l, FUNC_LINE)) {
      std::string instruction;
      for (const auto& cl : pendingComment) {
        if (!instruction.empty()) instruction += ' ';
        instruction += cl;
      }
      if (instruction.size() >= 10) {
        // Gather the function body (up to 40 lines)
        std::string body = l + '\n';
        int depth = 0;
        for (size_t j = i; j < std::min(i + 40, lines.size()); ++j) {
          if (j > i) body += lines[j] + '\n';
          for (char c : lines[j]) {
            if (c == '{') ++depth;
            else if (c == '}') --depth;
          }
          if (depth < 0 || (depth == 0 && j > i)) break;
        }
        if (body.size() <= 3000) {
          pairs.push_back({instruction, body});
        }
      }
    }

    // Clear pending comment whenever we hit a non-comment, non-blank line
    if (!std::regex_search(l, COMMENT_LINE) && l.find_first_not_of(" \t\r") != std::string::npos) {
      pendingComment.clear();
    }
  }

  return pairs;
}

}  // namespace

std::vector<TrainingPair> extractPairs(const ScannedFile& file) {
  const std::string src = readFile(file.path);
  if (src.empty()) return {};

  // Try fine-grained comment+function extraction first.
  auto pairs = extractFromSource(src, file.language);
  if (!pairs.empty()) return pairs;

  // Fallback: use the whole file as one training example.
  // Skip files that are too large (noisy) or too small (uninformative).
  if (src.size() < 300 || src.size() > 8000) return {};

  const std::string filename = file.path.filename().string();
  TrainingPair pair;
  pair.instruction = "Here is a " + file.language + " source file named `" +
                     filename + "`. Study its structure, patterns, and style.";
  pair.response = src;
  return {pair};
}

std::string formatChatML(const TrainingPair& pair) {
  return
    "<|im_start|>user\n" +
    pair.instruction + "<|im_end|>\n"
    "<|im_start|>assistant\n" +
    pair.response + "<|im_end|>\n";
}

}  // namespace dataset
