# syntax=docker/dockerfile:1
#
# The reading service for Talk: llama.cpp's own HTTP server with the Qwen2.5
# 7B Instruct model (Q4_K_M), which reads a heard sentence as things to add.
# Only the compose profile `read` builds it (deploy/compose.yml).
#
# Why the upstream image and not a build from source: this is the exact
# binary the reading was measured on (peak 3.6 GB, about 3 s a sentence on 8
# threads). llama.cpp is MIT; the image is published by its maker, ggml-org,
# from github.com/ggml-org/llama.cpp, build b13709 (commit
# 4d2408eae12dd2c937c6ee5d3325f2fcbcd9b009, per its labels). It is pinned by
# digest. It runs as root by default; compose runs it as nobody.
#
# The model is Qwen's own GGUF (Apache 2.0) from Qwen/Qwen2.5-7B-Instruct-GGUF
# at one fixed commit, two files, each checked by its sha256: a changed file
# fails the build. It is baked into this image, so the service needs no
# network at start and the app never fetches it. About 4.7 GB.
#
# Bump each pin with its digest, commit or hash.

# ggml-org/llama.cpp:server, build b13709 (the index digest; amd64 and arm64).
FROM ghcr.io/ggml-org/llama.cpp:server@sha256:0bdbfe8a95b3dfb83830697b688eaf14dbd2ca890eab3eb88626d7d42e28d1e9

# The model, read-only for everyone. --chmod on ADD keeps it one layer (a
# later chmod would copy 4.7 GB again).
ADD --checksum=sha256:dfce12e3862a5283ccfb88221b48480e58745165de856439950d0f22590580db --chmod=0444 \
    https://huggingface.co/Qwen/Qwen2.5-7B-Instruct-GGUF/resolve/bb5d59e06d9551d752d08b292a50eb208b07ab1f/qwen2.5-7b-instruct-q4_k_m-00001-of-00002.gguf \
    /models/qwen2.5-7b-instruct-q4_k_m-00001-of-00002.gguf
ADD --checksum=sha256:539cf93f78e887edea1c04e2d7d8cdaca9d01dae9c9025bcb8accbe29df3d72a --chmod=0444 \
    https://huggingface.co/Qwen/Qwen2.5-7B-Instruct-GGUF/resolve/bb5d59e06d9551d752d08b292a50eb208b07ab1f/qwen2.5-7b-instruct-q4_k_m-00002-of-00002.gguf \
    /models/qwen2.5-7b-instruct-q4_k_m-00002-of-00002.gguf

# The entrypoint is the image's own, /app/llama-server; compose gives the
# flags. It loads the second file from the first.
