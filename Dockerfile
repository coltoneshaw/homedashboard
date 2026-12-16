# syntax=docker/dockerfile:1
#
# One image: the Go binary with the frontend embedded, on distroless.
#
# Every base is pinned by digest, so "which toolchain built this" is
# answerable months later. Bump a tag and its digest together:
#   docker pull <image:tag> && docker inspect --format '{{index .RepoDigests 0}}' <image:tag>

# The build stages run natively on the build host via --platform=$BUILDPLATFORM.
# On an arm64 Mac building for amd64 that skips qemu emulation of the Go
# compiler (~5x slower) and the Node build (~3x). Go cross-compiles from
# TARGETOS/TARGETARCH, and Node emits plain JS, so neither cares.
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS web
WORKDIR /src/web
# Node 26 no longer bundles corepack; install the pinned version.
RUN npm install -g corepack@0.37.0 && corepack enable
# Manifests first, so a source-only change does not reinstall dependencies.
COPY web/package.json web/yarn.lock web/.yarnrc.yml ./
RUN --mount=type=cache,target=/root/.yarn/berry/cache \
    yarn install --immutable
COPY web/ ./
COPY internal/httpapi/webui/.keep /src/internal/httpapi/webui/.keep
# The quantity cases are shared with the Go tests; the type-check reads them.
COPY internal/quantity/testdata/cases.json /src/internal/quantity/testdata/cases.json
RUN yarn build

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
# Only what the compiler reads, so a web-only change does not invalidate this.
COPY cmd/ cmd/
COPY internal/ internal/
# The bundle is embedded, so it has to be in place before the compile.
COPY --from=web /src/internal/httpapi/webui/ internal/httpapi/webui/
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    test -f internal/httpapi/webui/index.html \
    && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
       -ldflags "-s -w -X main.version=${VERSION}" \
       -o /out/ ./cmd/...

# distroless/static: no shell, no package manager, CA certs and tzdata only,
# and runs as uid 65532. The binary health-checks itself (`homedashboard
# healthcheck`) because there is no curl or wget to do it.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/homedashboard /out/homedashboard-migrate /usr/local/bin/
ENV LISTEN_ADDR=0.0.0.0:8080 \
    LOG_FORMAT=json
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
    CMD ["/usr/local/bin/homedashboard", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/homedashboard"]
CMD ["serve"]
