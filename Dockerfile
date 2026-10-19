# syntax=docker/dockerfile:1

# ---------- 1. 构建前端（在构建机原生架构上运行，产物与架构无关）----------
FROM --platform=$BUILDPLATFORM node:22-alpine AS web
# 国内可设为 https://registry.npmmirror.com
ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund --registry="$NPM_REGISTRY"
COPY web/ ./
# 产物输出到 /src/internal/webui/dist
RUN npm run build

# ---------- 2. 交叉编译 Go（无 CGO，无需目标架构模拟）----------
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
# 国内可设为 https://goproxy.cn,direct
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=$GOPROXY GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/navpage ./cmd/navpage \
 && mkdir -p /out/data /out/tmp

# ---------- 3. 运行镜像：scratch + CA 证书 ----------
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=1000:1000 /out/data /data
COPY --from=build --chown=1000:1000 /out/tmp /tmp
COPY --from=build /out/navpage /navpage

ENV PORT=3000 \
    DATA_DIR=/data \
    TZ=Asia/Shanghai \
    GOMEMLIMIT=48MiB

USER 1000:1000
EXPOSE 3000
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/navpage", "healthcheck"]
ENTRYPOINT ["/navpage"]
CMD ["serve"]
