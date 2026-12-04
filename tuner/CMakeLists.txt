cmake_minimum_required(VERSION 3.20)
project(tuner CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

include(FetchContent)

# nlohmann/json — header-only, for config.json and API response parsing
FetchContent_Declare(
  nlohmann_json
  GIT_REPOSITORY https://github.com/nlohmann/json.git
  GIT_TAG        v3.11.3
  GIT_SHALLOW    TRUE
)
FetchContent_MakeAvailable(nlohmann_json)

# libcurl — used by the evaluator to call Ollama's REST API
find_package(CURL REQUIRED)

set(SOURCES
  src/main.cpp
  src/dataset/scanner.cpp
  src/dataset/formatter.cpp
  src/dataset/writer.cpp
  src/training/config.cpp
  src/training/trainer.cpp
  src/eval/runner.cpp
  src/eval/diff.cpp
)

add_executable(tuner ${SOURCES})

target_include_directories(tuner PRIVATE src)

target_link_libraries(tuner PRIVATE
  nlohmann_json::nlohmann_json
  CURL::libcurl
)

if(CMAKE_BUILD_TYPE STREQUAL "Release")
  target_compile_options(tuner PRIVATE -O3 -march=native)
endif()
