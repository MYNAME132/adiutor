#include "runner.hpp"
#include <chrono>
#include <fstream>
#include <iostream>
#include <stdexcept>
#include <curl/curl.h>
#include <nlohmann/json.hpp>

namespace eval {

namespace {

size_t writeCallback(char* ptr, size_t size, size_t nmemb, void* userdata) {
  auto* out = static_cast<std::string*>(userdata);
  out->append(ptr, size * nmemb);
  return size * nmemb;
}

std::string ollamaGenerate(
  const std::string& ollamaHost,
  const std::string& model,
  const std::string& prompt,
  int maxTokens
) {
  CURL* curl = curl_easy_init();
  if (!curl) throw std::runtime_error("Failed to init curl");

  const std::string url = ollamaHost + "/api/generate";

  nlohmann::json body = {
    {"model",   model},
    {"prompt",  prompt},
    {"stream",  false},
    {"options", {{"num_predict", maxTokens}}}
  };
  const std::string payload = body.dump();

  std::string response;
  struct curl_slist* headers = nullptr;
  headers = curl_slist_append(headers, "Content-Type: application/json");

  curl_easy_setopt(curl, CURLOPT_URL,          url.c_str());
  curl_easy_setopt(curl, CURLOPT_POSTFIELDS,   payload.c_str());
  curl_easy_setopt(curl, CURLOPT_HTTPHEADER,   headers);
  curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, writeCallback);
  curl_easy_setopt(curl, CURLOPT_WRITEDATA,    &response);
  curl_easy_setopt(curl, CURLOPT_TIMEOUT,      120L);

  CURLcode res = curl_easy_perform(curl);
  curl_slist_free_all(headers);
  curl_easy_cleanup(curl);

  if (res != CURLE_OK)
    throw std::runtime_error(std::string("curl error: ") + curl_easy_strerror(res));

  auto json = nlohmann::json::parse(response);
  return json.value("response", "");
}

}  // namespace

EvalResult runPrompt(
  const std::filesystem::path& modelPath,
  const std::string& prompt,
  int maxTokens
) {
  const char* host = std::getenv("OLLAMA_HOST");
  const std::string ollamaHost = host ? host : "http://localhost:11434";
  const std::string model = modelPath.string();

  auto t0 = std::chrono::steady_clock::now();
  std::string response = ollamaGenerate(ollamaHost, model, prompt, maxTokens);
  auto t1 = std::chrono::steady_clock::now();

  double elapsed = std::chrono::duration<double>(t1 - t0).count();
  double tps = elapsed > 0 ? static_cast<double>(response.size()) / 4.0 / elapsed : 0.0;

  return {prompt, response, tps};
}

std::vector<EvalResult> runFile(
  const std::filesystem::path& modelPath,
  const std::filesystem::path& promptsFile,
  int maxTokens
) {
  std::ifstream f(promptsFile);
  if (!f) throw std::runtime_error("Cannot open prompts file: " + promptsFile.string());

  std::vector<EvalResult> results;
  std::string line;
  while (std::getline(f, line)) {
    if (line.empty() || line[0] == '#') continue;
    std::cout << "[eval] Running: " << line.substr(0, 60) << "...\n" << std::flush;
    results.push_back(runPrompt(modelPath, line, maxTokens));
  }
  return results;
}

}  // namespace eval
