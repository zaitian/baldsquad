// Command dbmigrate copies all data from a SQLite database to PostgreSQL and
// resets PostgreSQL sequences. It creates/migrates the target schema first and
// keeps existing PostgreSQL rows untouched, so it can be re-run safely.
//
// Usage:
//
//	SQLITE_PATH=data/baldsquad.db DATABASE_URL=postgres://... go run ./cmd/dbmigrate
package main

import (
	"log"
	"os"
	"sort"
	"strings"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
)

func envDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	sqlitePath := envDefault("SQLITE_PATH", "data/baldsquad.db")
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		log.Fatal("请设置目标 PostgreSQL 连接串 DATABASE_URL")
	}
	if _, err := os.Stat(sqlitePath); err != nil {
		log.Fatalf("找不到 SQLite 数据库文件 %s：%v", sqlitePath, err)
	}

	src, err := database.Open(&config.Config{
		DBDriver: "sqlite", DBPath: sqlitePath, JWTSecret: "migration", ContentDir: "content", UploadDir: "uploads",
	})
	if err != nil {
		log.Fatalf("打开 SQLite 失败: %v", err)
	}
	dst, err := database.Open(&config.Config{
		DBDriver: "postgres", DatabaseURL: dsn, JWTSecret: "migration", ContentDir: "content", UploadDir: "uploads",
	})
	if err != nil {
		log.Fatalf("打开 PostgreSQL 失败: %v", err)
	}

	counts, err := database.CopyAll(src, dst)
	if err != nil {
		log.Fatalf("迁移失败: %v", err)
	}
	tables := make([]string, 0, len(counts))
	for table := range counts {
		tables = append(tables, table)
	}
	sort.Strings(tables)
	log.Printf("迁移完成，共 %d 张表：", len(tables))
	for _, table := range tables {
		log.Printf("  %-24s %d 行", table, counts[table])
	}
}
