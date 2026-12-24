#!/usr/bin/env bash
# 把 SQLite 数据库中的数据迁移到 PostgreSQL。
# 用法：
#   DATABASE_URL='postgres://baldsquad:baldsquad@127.0.0.1:5432/baldsquad?sslmode=disable' \
#     SQLITE_PATH=../server/data/baldsquad.db ./deploy/scripts/migrate-to-postgres.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_DIR="$(cd "${SCRIPT_DIR}/../../server" && pwd)"
SQLITE_PATH="${SQLITE_PATH:-${SERVER_DIR}/data/baldsquad.db}"

if [ -z "${DATABASE_URL:-}" ]; then
  echo "请设置目标 PostgreSQL 连接串 DATABASE_URL" >&2
  exit 1
fi

cd "${SERVER_DIR}"
SQLITE_PATH="${SQLITE_PATH}" DATABASE_URL="${DATABASE_URL}" go run ./cmd/dbmigrate
