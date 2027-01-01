# Mira · 弥光相册 — single-binary Go server with embedded React frontend.
# (No "# syntax=" directive on purpose: the build works fully offline with the
#  stock Dockerfile frontend bundled in BuildKit.)

ARG NODE_IMAGE=node:22-alpine
ARG GO_IMAGE=golang:1.26-alpine
ARG RUNTIME_IMAGE=alpine:3.22

# ---------------------------------------------------------------------------
# Stage 1 — build the web UI
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS web

ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /src/web

COPY web/package.json web/package-lock.json ./
RUN npm config set registry "${NPM_REGISTRY}" \
    && npm ci --no-audit --no-fund

COPY web/ ./
RUN npm run build

# ---------------------------------------------------------------------------
# Stage 2 — compile the Go binary (static, CGO disabled)
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build

ARG GOPROXY=https://proxy.golang.org,direct
# Filled in by BuildKit (buildx): the web UI and Go toolchain run on the host
# platform, and the static binary is cross-compiled for the target platform.
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /src

ENV CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} GOPROXY=${GOPROXY} GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/web/dist ./internal/web/dist

RUN go build -trimpath -ldflags="-s -w" -o /out/mira ./cmd/mira

# ---------------------------------------------------------------------------
# Stage 3 — tiny runtime image
# ---------------------------------------------------------------------------
FROM ${RUNTIME_IMAGE}

RUN apk add --no-cache ca-certificates tzdata tini su-exec \
    && addgroup -g 1000 -S mira \
    && adduser -u 1000 -S -G mira -h /home/mira -s /sbin/nologin mira \
    && mkdir -p /data/cache/thumb /data/cache/preview /photos /app \
    && chown -R mira:mira /data /photos

COPY --from=build /out/mira /usr/local/bin/mira
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

ENV TZ=Asia/Shanghai \
    PORT=8080 \
    DATA_DIR=/data \
    PHOTOS_DIR=/photos \
    DEFAULT_LIBRARY_NAME=我的照片 \
    THUMB_SIZE=640 \
    PREVIEW_SIZE=1600 \
    JPEG_QUALITY=82 \
    SCAN_WORKERS=2 \
    WALL_INTERVAL_SEC=120 \
    MAX_UPLOAD_MB=100 \
    MAX_IMAGE_MB=150 \
    MIRA_DISCOVERY_PORT=47899 \
    GOMEMLIMIT=128MiB

WORKDIR /app
EXPOSE 8080 47899/udp
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=4s --start-period=8s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/health" || exit 1

ENTRYPOINT ["/sbin/tini", "--", "/usr/local/bin/entrypoint.sh"]
