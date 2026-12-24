package database_test

import (
	"os"
	"path/filepath"
	"testing"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/models"
)

// TestPostgresCopyAndQueries verifies PostgreSQL AutoMigrate, data copy and
// fallback search queries. It only runs when TEST_POSTGRES_DSN points at a
// disposable PostgreSQL database.
func TestPostgresCopyAndQueries(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}

	srcCfg := &config.Config{
		DBDriver: "sqlite", DBPath: filepath.Join(t.TempDir(), "src.db"),
		JWTSecret: "test", ContentDir: "content", UploadDir: "uploads",
	}
	src, err := database.Open(srcCfg)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if sqlDB, err := src.DB(); err == nil {
		t.Cleanup(func() { _ = sqlDB.Close() })
	}
	cat := models.Category{Name: "后端", Slug: "pg-backend"}
	if err := src.Create(&cat).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	course := models.Course{CategoryID: cat.ID, Title: "PostgreSQL 课程", Slug: "pg-course", Status: "published"}
	if err := src.Create(&course).Error; err != nil {
		t.Fatalf("create course: %v", err)
	}
	chapter := models.Chapter{CourseID: course.ID, Title: "基础语法", Slug: "pg-intro", Content: "在 Go 中声明变量", Status: "published"}
	if err := src.Create(&chapter).Error; err != nil {
		t.Fatalf("create chapter: %v", err)
	}
	user := models.User{Username: "pg_user", PasswordHash: "hash", Role: "student", Status: "active", TokenVersion: 1}
	if err := src.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	dstCfg := &config.Config{
		DBDriver: "postgres", DatabaseURL: dsn,
		JWTSecret: "test", ContentDir: "content", UploadDir: "uploads",
	}
	dst, err := database.Open(dstCfg)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	if sqlDB, err := dst.DB(); err == nil {
		t.Cleanup(func() { _ = sqlDB.Close() })
	}
	tables := []string{
		"users", "categories", "courses", "chapters", "quizzes", "chapter_versions",
		"progresses", "favorites", "notes", "comments", "notifications", "quiz_attempts",
		"run_records", "admin_logs", "analytics_events", "learning_paths",
		"learning_path_courses", "wrong_questions", "site_settings", "api_tokens", "webhooks", "webhook_deliveries",
	}
	truncate := func() {
		for _, table := range tables {
			dst.Exec("TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE")
		}
	}
	truncate()
	t.Cleanup(truncate)

	counts, err := database.CopyAll(src, dst)
	if err != nil {
		t.Fatalf("copy: %v", err)
	}
	if counts["users"] != 1 || counts["courses"] != 1 || counts["chapters"] != 1 {
		t.Fatalf("unexpected copied counts: %v", counts)
	}

	var gotChapter models.Chapter
	if err := dst.Where("slug = ?", "pg-intro").First(&gotChapter).Error; err != nil || gotChapter.Content != "在 Go 中声明变量" {
		t.Fatalf("read copied chapter: %v %+v", err, gotChapter)
	}

	// Sequences were reset: new rows get IDs after the copied ones.
	nextCat := models.Category{Name: "新分类", Slug: "pg-new"}
	if err := dst.Create(&nextCat).Error; err != nil {
		t.Fatalf("insert after copy: %v", err)
	}
	if nextCat.ID <= cat.ID {
		t.Fatalf("expected sequence reset, got id=%d (copied id=%d)", nextCat.ID, cat.ID)
	}

	// Case-insensitive LIKE fallback (used when FTS is unavailable on PostgreSQL).
	var found int64
	if err := dst.Model(&models.Chapter{}).Where("LOWER(content) LIKE ?", "%变量%").Count(&found).Error; err != nil {
		t.Fatalf("like query: %v", err)
	}
	if found != 1 {
		t.Fatalf("expected 1 matching chapter, got %d", found)
	}
}
