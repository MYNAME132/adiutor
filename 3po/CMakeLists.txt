cmake_minimum_required(VERSION 3.20)
project(embedder CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

include(FetchContent)

# llama.cpp — pass -DGGML_CUDA=ON at cmake invocation for GPU builds
FetchContent_Declare(
  llama
  GIT_REPOSITORY https://github.com/ggerganov/llama.cpp.git
  GIT_TAG        b3447
  GIT_SHALLOW    TRUE
)
set(LLAMA_BUILD_TESTS    OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_EXAMPLES OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_SERVER   OFF CACHE BOOL "" FORCE)
set(LLAMA_CURL           OFF CACHE BOOL "" FORCE)
FetchContent_MakeAvailable(llama)

# nlohmann/json — same version as tuner
FetchContent_Declare(
  nlohmann_json
  GIT_REPOSITORY https://github.com/nlohmann/json.git
  GIT_TAG        v3.11.3
  GIT_SHALLOW    TRUE
)
FetchContent_MakeAvailable(nlohmann_json)

# ── embed: all llama.cpp interaction ──────────────────────────────────────────
add_library(embed
  src/embed/preprocessor.cpp
  src/embed/runner.cpp
  src/embed/pooler.cpp
  src/embed/normalizer.cpp
  src/embed/embedder.cpp
)
target_include_directories(embed PUBLIC src)
target_link_libraries(embed PRIVATE llama)

# ── server_lib: TCP + JSON protocol ───────────────────────────────────────────
add_library(server_lib
  src/server/server.cpp
)
target_include_directories(server_lib PUBLIC src)
target_link_libraries(server_lib PRIVATE embed nlohmann_json::nlohmann_json)

# ── embedder binary ───────────────────────────────────────────────────────────
add_executable(embedder src/main.cpp)
target_link_libraries(embedder PRIVATE embed server_lib)

if(CMAKE_BUILD_TYPE STREQUAL "Release")
  target_compile_options(embedder PRIVATE -O3)
endif()
