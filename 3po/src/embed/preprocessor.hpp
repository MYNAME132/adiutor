#pragma once
#include <string>

namespace embed {

struct EmbedRequest {
  std::string content;
  std::string task_prefix = "search_document: ";
};

class Preprocessor {
public:
  std::string prepare(const EmbedRequest& req) const;
};

} // namespace embed
