#include "preprocessor.hpp"
#include <iostream>

namespace embed {

std::string Preprocessor::prepare(const EmbedRequest& req) const {
  std::string prepared = req.task_prefix + req.content;
  std::cout << "[preprocessor] task_prefix=\"" << req.task_prefix
            << "\" content_len=" << req.content.size()
            << " total_len=" << prepared.size() << "\n";
  return prepared;
}

} // namespace embed
