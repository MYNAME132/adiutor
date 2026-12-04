#pragma once
#include "embed/embedder.hpp"

namespace server {

class Server {
public:
  Server(int port, embed::Embedder& embedder);
  void run();

private:
  void handle(int fd);

  int              port_;
  embed::Embedder& embedder_;
};

} // namespace server
