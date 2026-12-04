#include "normalizer.hpp"
#include <cmath>
#include <iostream>

namespace embed {

void Normalizer::normalize(std::vector<float>& vec) const {
  float norm = 0.0f;
  for (float v : vec) {
    norm += v * v;
  }
  norm = std::sqrt(norm);

  std::cout << "[normalizer] pre-norm magnitude=" << norm << "\n";

  if (norm > 0.0f) {
    for (float& v : vec) {
      v /= norm;
    }
  }
}

} // namespace embed
