#include "server/server.hpp"
#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <unistd.h>
#include <iostream>
#include <stdexcept>
#include <string>
#include <nlohmann/json.hpp>

using json = nlohmann::json;

namespace server {

Server::Server(int port, embed::Embedder& embedder)
  : port_(port), embedder_(embedder) {}

void Server::run() {
  int server_fd = socket(AF_INET, SOCK_STREAM, 0);
  if (server_fd < 0) {
    throw std::runtime_error("socket() failed");
  }

  int opt = 1;
  setsockopt(server_fd, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));

  sockaddr_in addr{};
  addr.sin_family      = AF_INET;
  addr.sin_addr.s_addr = INADDR_ANY;
  addr.sin_port        = htons(static_cast<uint16_t>(port_));

  if (bind(server_fd, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) < 0) {
    throw std::runtime_error("bind() failed on port " + std::to_string(port_));
  }

  listen(server_fd, 4);
  std::cout << "[server] listening on port " << port_ << "\n";

  while (true) {
    int client_fd = accept(server_fd, nullptr, nullptr);
    if (client_fd < 0) {
      continue;
    }
    std::cout << "[server] client connected\n";
    handle(client_fd);
    close(client_fd);
    std::cout << "[server] client disconnected\n";
  }
}

void Server::handle(int fd) {
  std::string buf;
  char        tmp[4096];

  while (true) {
    ssize_t n = read(fd, tmp, sizeof(tmp));
    if (n <= 0) {
      break;
    }
    buf.append(tmp, static_cast<size_t>(n));

    size_t pos;
    while ((pos = buf.find('\n')) != std::string::npos) {
      std::string line = buf.substr(0, pos);
      buf.erase(0, pos + 1);

      if (line.empty()) {
        continue;
      }

      std::string out;
      try {
        auto req_json = json::parse(line);

        embed::EmbedRequest req;
        req.content = req_json.at("text").get<std::string>();

        if (req_json.contains("task_prefix")) {
          req.task_prefix = req_json.at("task_prefix").get<std::string>();
        }

        std::cout << "[server] embed request — task_prefix=\"" << req.task_prefix << "\"\n";

        auto embedding = embedder_.embed(req);

        json resp;
        resp["embedding"] = embedding;
        out = resp.dump() + "\n";
      } catch (const std::exception& e) {
        std::cout << "[server] error handling request: " << e.what() << "\n";
        json err;
        err["error"] = e.what();
        out = err.dump() + "\n";
      }

      write(fd, out.data(), out.size());
    }
  }
}

} // namespace server
