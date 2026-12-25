#!/usr/bin/env bash
# 构建在线代码运行器的每语言沙箱镜像。
# 用法：./build.sh [语言...]，不传参数时构建全部语言。
# 可通过环境变量 RUNNER_IMAGE_PREFIX 覆盖镜像前缀（默认 baldsquad-runner-），
# 通过 BASE_IMAGE 覆盖基础镜像（例如使用国内镜像加速）。
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREFIX="${RUNNER_IMAGE_PREFIX:-baldsquad-runner-}"

if [ "$#" -eq 0 ]; then
  LANGS=(javascript python go java c cpp php ruby rust kotlin csharp)
else
  LANGS=("$@")
fi

for lang in "${LANGS[@]}"; do
  if [ ! -f "${SCRIPT_DIR}/${lang}/Dockerfile" ]; then
    echo "未知语言: ${lang}" >&2
    exit 1
  fi
  echo "==> 构建 ${PREFIX}${lang}:latest"
  BUILD_ARGS=()
  if [ -n "${BASE_IMAGE:-}" ]; then
    BUILD_ARGS+=(--build-arg "BASE_IMAGE=${BASE_IMAGE}")
  fi
  if [ -n "${KOTLIN_VERSION:-}" ]; then
    BUILD_ARGS+=(--build-arg "KOTLIN_VERSION=${KOTLIN_VERSION}")
  fi
  if [ -n "${KOTLIN_DOWNLOAD_URL:-}" ]; then
    BUILD_ARGS+=(--build-arg "KOTLIN_DOWNLOAD_URL=${KOTLIN_DOWNLOAD_URL}")
  fi
  docker build "${BUILD_ARGS[@]}" -t "${PREFIX}${lang}:latest" "${SCRIPT_DIR}/${lang}"
done

echo "全部镜像构建完成。"
