#!/usr/bin/env sh
# 使用 docker buildx 构建多架构镜像（linux/amd64 + linux/arm64）
#
# 用法：
#   ./scripts/buildx.sh                              # 构建双架构镜像并导出为 OCI 压缩包 build/navpage-<版本>.tar
#   IMAGE=ghcr.io/me/navpage PUSH=true ./scripts/buildx.sh   # 构建并推送到镜像仓库
#   PLATFORMS=linux/arm64 LOAD=true ./scripts/buildx.sh      # 只构建单个架构并加载到本地 docker
set -eu

cd "$(dirname "$0")/.."

IMAGE="${IMAGE:-navpage}"
VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64}"
PUSH="${PUSH:-false}"
LOAD="${LOAD:-false}"
BUILDER="${BUILDER:-navpage-builder}"

if ! docker buildx inspect "$BUILDER" >/dev/null 2>&1; then
  docker buildx create --name "$BUILDER" --driver docker-container >/dev/null
fi

if [ "$PUSH" = "true" ]; then
  OUTPUT="--push"
elif [ "$LOAD" = "true" ]; then
  OUTPUT="--load"
else
  mkdir -p build
  OUTPUT="--output type=oci,dest=build/navpage-${VERSION}.tar"
fi

echo ">> 构建 ${IMAGE}:${VERSION}  平台: ${PLATFORMS}"
# shellcheck disable=SC2086
docker buildx build \
  --builder "$BUILDER" \
  --platform "$PLATFORMS" \
  --build-arg "VERSION=${VERSION}" \
  -t "${IMAGE}:${VERSION}" \
  -t "${IMAGE}:latest" \
  $OUTPUT \
  .

echo ">> 完成"
