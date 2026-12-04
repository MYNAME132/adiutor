# ── Stage 1: build ──────────────────────────────────────────────────────────
FROM ubuntu:24.04 AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
      cmake g++ git ninja-build ca-certificates libcurl4-openssl-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY CMakeLists.txt ./
COPY src/ ./src/
RUN cmake -B build -DCMAKE_BUILD_TYPE=Release -G Ninja
RUN cmake --build build --target tuner -j$(nproc)

# ── Stage 2: runtime ─────────────────────────────────────────────────────────
FROM ubuntu:24.04

RUN apt-get update && apt-get install -y --no-install-recommends \
      libstdc++6 libgomp1 libcurl4 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/build/tuner ./tuner

# /projects  → bind-mounted read-only (your source code for dataset building)
# /models    → bind-mounted (raw GGUF files for training + eval)
# /data      → named volume (training.txt, adapter.bin, merged models)
VOLUME ["/projects", "/models", "/data"]

ENTRYPOINT ["/app/tuner"]
