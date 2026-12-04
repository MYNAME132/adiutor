# syntax=docker/dockerfile:1.4
# ── Stage 1: build ───────────────────────────────────────────────────────────
FROM nvidia/cuda:12.4.1-devel-ubuntu22.04 AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
      cmake g++ git ninja-build ca-certificates ccache \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# the linker looks for libcuda.so.1 (versioned); the devel image only ships
# the unversioned stub — create the symlink so the build links successfully.
# the real libcuda.so.1 is injected at runtime by the NVIDIA container runtime.
RUN ln -s /usr/local/cuda/lib64/stubs/libcuda.so /usr/local/cuda/lib64/stubs/libcuda.so.1
ENV LIBRARY_PATH=/usr/local/cuda/lib64/stubs

COPY CMakeLists.txt ./
COPY src/ ./src/

# _deps is cached in Docker's build cache across runs.
# llama.cpp (the slow CUDA compile) only rebuilds when CMakeLists.txt changes.
# Changing src/ only recompiles your own code (~seconds).
RUN --mount=type=cache,target=/root/.ccache \
    --mount=type=cache,target=/app/build/_deps \
    cmake -B build \
      -DCMAKE_BUILD_TYPE=Release \
      -DGGML_CUDA=ON \
      -DCMAKE_CUDA_COMPILER_LAUNCHER=ccache \
      -DCMAKE_EXE_LINKER_FLAGS="-Wl,-rpath-link,/usr/local/cuda/lib64/stubs" \
      -DCMAKE_SHARED_LINKER_FLAGS="-Wl,-rpath-link,/usr/local/cuda/lib64/stubs" \
      -G Ninja && \
    cmake --build build --target embedder -j2 && \
    cp /app/build/_deps/llama-build/ggml/src/libggml.so /app/build/ && \
    cp /app/build/_deps/llama-build/src/libllama.so /app/build/

# ── Stage 2: runtime ──────────────────────────────────────────────────────────
FROM nvidia/cuda:12.4.1-runtime-ubuntu22.04

RUN apt-get update && apt-get install -y --no-install-recommends \
      libstdc++6 libgomp1 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/build/embedder ./
COPY --from=builder /app/build/libembed.so ./
COPY --from=builder /app/build/libserver_lib.so ./
COPY --from=builder /app/build/libggml.so ./
COPY --from=builder /app/build/libllama.so ./

# shared libraries live alongside the binary
ENV LD_LIBRARY_PATH=/app

# /models → bind-mount your GGUF files here
VOLUME ["/models"]

ENTRYPOINT ["/app/embedder"]
CMD ["--model", "/models/nomic-embed-text-v1.5.Q8_0.gguf", "--port", "3300"]
