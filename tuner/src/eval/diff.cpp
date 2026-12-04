#include "diff.hpp"
#include <iomanip>
#include <iostream>
#include <sstream>

namespace eval {

namespace {

const int COL_WIDTH = 55;

std::string truncate(const std::string& s, size_t maxLen) {
  if (s.size() <= maxLen) return s;
  return s.substr(0, maxLen - 3) + "...";
}

void printDivider() {
  std::cout << std::string(COL_WIDTH * 2 + 3, '-') << "\n";
}

void printRow(const std::string& left, const std::string& right) {
  std::cout << std::left
            << std::setw(COL_WIDTH) << truncate(left, COL_WIDTH)
            << " | "
            << truncate(right, COL_WIDTH)
            << "\n";
}

// Split text into lines for columnar display.
std::vector<std::string> splitLines(const std::string& s) {
  std::vector<std::string> lines;
  std::istringstream ss(s);
  std::string line;
  while (std::getline(ss, line)) lines.push_back(line);
  return lines;
}

}  // namespace

void printComparison(
  const std::vector<EvalResult>& before,
  const std::vector<EvalResult>& after
) {
  if (before.size() != after.size()) {
    std::cerr << "[eval] before/after result counts differ — cannot compare\n";
    return;
  }

  for (size_t i = 0; i < before.size(); ++i) {
    std::cout << "\n=== Prompt " << (i + 1) << " ===\n";
    std::cout << before[i].prompt.substr(0, 120) << "\n\n";

    printDivider();
    printRow("  BASE MODEL", "  FINE-TUNED");
    printDivider();

    const auto bLines = splitLines(before[i].response);
    const auto aLines = splitLines(after[i].response);
    const size_t maxLines = std::max(bLines.size(), aLines.size());

    for (size_t j = 0; j < maxLines; ++j) {
      const std::string& l = j < bLines.size() ? bLines[j] : "";
      const std::string& r = j < aLines.size() ? aLines[j] : "";
      printRow(l, r);
    }

    printDivider();
    std::cout << "  base: "    << std::fixed << std::setprecision(1) << before[i].tokensPerSec << " tok/s"
              << "   fine-tuned: " << after[i].tokensPerSec << " tok/s\n";
  }
}

}  // namespace eval
