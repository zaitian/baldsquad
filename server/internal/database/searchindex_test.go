package database_test

import (
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/models"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg := &config.Config{
		AppEnv:         "test",
		DBPath:         filepath.Join(t.TempDir(), "test.db"),
		JWTSecret:      "test-secret-key",
		ContentDir:     "content",
		UploadDir:      "uploads",
		UploadMaxMB:    5,
		AdminUser:      "admin",
		AdminPass:      "admin123456",
		RunConcurrency: 1,
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func searchRefIDs(t *testing.T, db *gorm.DB, kind, match string) []uint {
	t.Helper()
	var ids []uint
	err := db.Raw("SELECT CAST(ref_id AS INTEGER) AS id FROM search_index WHERE search_index MATCH ? AND kind = ? ORDER BY rank", match, kind).Scan(&ids).Error
	if err != nil {
		t.Fatalf("fts query %q: %v", match, err)
	}
	return ids
}

func TestSearchIndexTriggers(t *testing.T) {
	db := openTestDB(t)
	category := models.Category{Name: "后端", Slug: "backend"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	course := models.Course{CategoryID: category.ID, Title: "Go 语言入门", Slug: "go-intro", Summary: "从零学习 Go", Status: "published"}
	if err := db.Create(&course).Error; err != nil {
		t.Fatalf("create course: %v", err)
	}
	chapter := models.Chapter{CourseID: course.ID, Title: "基础语法", Slug: "basics", Content: "在 Go 中使用 var 声明变量。", Status: "published"}
	if err := db.Create(&chapter).Error; err != nil {
		t.Fatalf("create chapter: %v", err)
	}

	// 中文两字词通过逐字分词后的短语查询命中
	if ids := searchRefIDs(t, db, "chapter", `"变 量"`); len(ids) != 1 || ids[0] != chapter.ID {
		t.Fatalf("expected chapter match for 变量, got %v", ids)
	}
	// ASCII 前缀查询命中
	if ids := searchRefIDs(t, db, "course", `"go"*`); len(ids) != 1 || ids[0] != course.ID {
		t.Fatalf("expected course match for go, got %v", ids)
	}

	// 更新章节正文后索引同步刷新
	db.Model(&chapter).Update("content", "使用 const 声明常量。")
	if ids := searchRefIDs(t, db, "chapter", `"变 量"`); len(ids) != 0 {
		t.Fatalf("expected stale keyword to be removed, got %v", ids)
	}
	if ids := searchRefIDs(t, db, "chapter", `"常 量"`); len(ids) != 1 {
		t.Fatalf("expected updated content to be indexed, got %v", ids)
	}

	// 删除章节后索引行也被清理
	db.Delete(&models.Chapter{}, chapter.ID)
	if ids := searchRefIDs(t, db, "chapter", `"常 量"`); len(ids) != 0 {
		t.Fatalf("expected deleted chapter to be removed from index, got %v", ids)
	}

	// 重建索引后行数与内容表一致
	if err := database.RebuildSearchIndex(db); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	var count int64
	db.Raw("SELECT COUNT(*) FROM search_index").Scan(&count)
	if count != 1 {
		t.Fatalf("expected 1 indexed row after rebuild, got %d", count)
	}
}
