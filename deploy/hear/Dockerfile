# syntax=docker/dockerfile:1
#
# The hearing service for Talk: whisper.cpp's own HTTP server with the
# base.en model, built here from one pinned commit. Only the compose profile
# `hear` builds it (deploy/compose.yml).
#
# Why built and not pulled: the upstream image runs as root through bash and
# carries ffmpeg, SDL, cmake and git. This one is the server binary, the
# model and the C++ runtime on distroless, run as nonroot, with no shell and
# no ffmpeg (the server is started without --convert, so it decodes the WAV
# in memory and writes no temp file).
#
# Pins: the source by its full commit (v1.9.6), the model by its sha256 and a
# fixed Hugging Face revision, the bases by digest. Bump each with its pin.

# Build on Debian 12, the same glibc as the distroless runtime below.
FROM debian:12-slim@sha256:8fc23199a66929a35c183c2592c022cd5a99f07fd512fc0e1b9cee4b7329fe2c AS build
RUN apt-get update \
 && apt-get install -y --no-install-recommends build-essential cmake ca-certificates \
 && rm -rf /var/lib/apt/lists/*
# whisper.cpp v1.9.6 (the tag points at this commit).
ADD --keep-git-dir=false https://github.com/ggml-org/whisper.cpp.git#96ec4d9823e9d0211944172da35f9f29134af990 /src
WORKDIR /src
# Portable (no -march=native), static (one binary, no shared libs to copy),
# no OpenMP (distroless has no libgomp; ggml uses its own thread pool), and
# none of the optional parts: no ffmpeg, SDL or curl.
# The server's HTTP library starts one thread per host core (at least 8) and
# has no option for it, so the count is fixed here at its minimum, 8. The
# service's pids_limit in compose.hear.yml is sized for that.
RUN cmake -B build -DCMAKE_BUILD_TYPE=Release \
      -DCMAKE_CXX_FLAGS=-DCPPHTTPLIB_THREAD_POOL_COUNT=8 \
      -DGGML_NATIVE=OFF -DGGML_OPENMP=OFF -DBUILD_SHARED_LIBS=OFF \
      -DWHISPER_BUILD_SERVER=ON -DWHISPER_BUILD_TESTS=OFF \
      -DWHISPER_COMMON_FFMPEG=OFF -DWHISPER_SDL2=OFF -DWHISPER_CURL=OFF \
 && cmake --build build --target whisper-server -j "$(nproc)" \
 && cp build/bin/whisper-server /whisper-server

# The model, checked by its sha256: the build fails if the bytes differ. It is
# baked into the image because the service's network is internal and cannot
# download at start.
ADD --checksum=sha256:a03779c86df3323075f5e796cb2ce5029f00ec8869eee3fdfb897afe36c6d002 \
    https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-base.en.bin \
    /models/ggml-base.en.bin
# ADD from a URL leaves the file 0600 for root; the server runs as nonroot.
RUN chmod 0755 /models && chmod 0444 /models/ggml-base.en.bin

FROM gcr.io/distroless/cc-debian12:nonroot@sha256:9dac0a79194e45a7da0158a9c6da57b217585af0786db3845d1f0ec1a0dd182f
COPY --from=build /whisper-server /usr/local/bin/whisper-server
COPY --from=build /models /models
USER nonroot:nonroot
EXPOSE 8080
# No --convert: no ffmpeg, no temp file. Threads come from the command in
# compose.yml.
ENTRYPOINT ["/usr/local/bin/whisper-server", "-m", "/models/ggml-base.en.bin", "--host", "0.0.0.0", "--port", "8080"]
