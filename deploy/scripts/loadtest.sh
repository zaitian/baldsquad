#!/usr/bin/env bash
# 简单压测脚本：压测首页 / 课程列表 / 课程详情 / 搜索 / 学习路径接口并输出延迟统计。
# 依赖 hey（go install github.com/rakyll/hey@latest）。
# 用法：
#   BASE_URL=http://127.0.0.1:18080 CONCURRENCY=10 REQUESTS=200 bash deploy/scripts/loadtest.sh
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:18080}"
CONCURRENCY="${CONCURRENCY:-10}"
REQUESTS="${REQUESTS:-200}"

if ! command -v hey >/dev/null 2>&1; then
  echo "未检测到 hey，请先安装：go install github.com/rakyll/hey@latest" >&2
  exit 1
fi

ENDPOINTS=(
  "/api/home"
  "/api/courses?page=1&page_size=12"
  "/api/courses/javascript"
  "/api/search?q=%E5%8F%98%E9%87%8F"
  "/api/paths"
)

for endpoint in "${ENDPOINTS[@]}"; do
  echo "==> ${BASE_URL}${endpoint}  (concurrency=${CONCURRENCY}, requests=${REQUESTS})"
  hey -n "${REQUESTS}" -c "${CONCURRENCY}" -m GET "${BASE_URL}${endpoint}" | awk '/Summary:/,0'
  echo
done
