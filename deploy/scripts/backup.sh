#!/usr/bin/env bash
# SQLite 在线备份脚本：使用 sqlite3 的 .backup 命令做一致性备份，并清理超过保留天数的旧备份。
# 用法示例：
#   DB_PATH=./server/data/baldsquad.db BACKUP_DIR=./backups RETENTION_DAYS=14 ./deploy/scripts/backup.sh
set -euo pipefail

DB_PATH="${DB_PATH:-./server/data/baldsquad.db}"
BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"

if [ ! -f "$DB_PATH" ]; then
  echo "database not found: $DB_PATH" >&2
  exit 1
fi

mkdir -p "$BACKUP_DIR"
stamp="$(date +%Y%m%d-%H%M%S)"
dest="$BACKUP_DIR/baldsquad-$stamp.db"

if command -v sqlite3 >/dev/null 2>&1; then
  sqlite3 "$DB_PATH" ".backup '$dest'"
  integrity="$(sqlite3 "$dest" 'PRAGMA integrity_check;')"
  if [ "$integrity" != "ok" ]; then
    echo "backup integrity check failed: $integrity" >&2
    rm -f "$dest"
    exit 1
  fi
else
  echo "warning: sqlite3 CLI not found, falling back to file copy (run from a quiet period)" >&2
  cp "$DB_PATH" "$dest"
  for suffix in -wal -shm; do
    if [ -f "$DB_PATH$suffix" ]; then
      cp "$DB_PATH$suffix" "$dest$suffix"
    fi
  done
fi

find "$BACKUP_DIR" -maxdepth 1 -type f -name 'baldsquad-*.db*' -mtime +"$RETENTION_DAYS" -delete
echo "backup written: $dest (retention: ${RETENTION_DAYS} days)"
