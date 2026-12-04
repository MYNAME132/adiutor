#include <iostream>
#include <stdexcept>
#include <string>
#include "embed/embedder.hpp"
#include "server/server.hpp"

int main(int argc, char** argv) {
  std::cout << std::unitbuf;

  int         port         = 3300;
  int         n_gpu_layers = 99;
  std::string model_path;

  for (int i = 1; i + 1 < argc; ++i) {
    if (std::string(argv[i]) == "--model")      { model_path   = argv[i + 1]; }
    if (std::string(argv[i]) == "--port")       { port         = std::stoi(argv[i + 1]); }
    if (std::string(argv[i]) == "--gpu-layers") { n_gpu_layers = std::stoi(argv[i + 1]); }
  }

  if (model_path.empty()) {
    std::cerr << "Usage: embedder --model <path.gguf> [--port 3300] [--gpu-layers 99]\n";
    return 1;
  }

  try {
    embed::Embedder embedder(model_path, n_gpu_layers);
    server::Server  srv(port, embedder);
    srv.run();
  } catch (const std::exception& e) {
    std::cerr << "[main] fatal: " << e.what() << "\n";
    return 1;
  }

  return 0;
}
