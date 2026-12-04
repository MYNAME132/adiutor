#pragma once
#include <string>
#include <vector>
#include "runner.hpp"

namespace eval {

// Print a side-by-side before/after comparison to stdout.
void printComparison(
  const std::vector<EvalResult>& before,
  const std::vector<EvalResult>& after
);

}  // namespace eval
