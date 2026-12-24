package database

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/models"
)

func Open(cfg *config.Config) (*gorm.DB, error) {
	if dir := filepath.Dir(cfg.DBPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	gormLogger := logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
		SlowThreshold:             500 * time.Millisecond,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
	})
	registerSearchFunctions()
	db, err := gorm.Open(sqlite.Open(cfg.DBPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.AutoMigrate(
		&models.User{}, &models.Category{}, &models.Course{}, &models.Chapter{},
		&models.Quiz{}, &models.ChapterVersion{}, &models.Progress{}, &models.Favorite{}, &models.Note{},
		&models.Comment{}, &models.Notification{}, &models.QuizAttempt{}, &models.RunRecord{}, &models.AdminLog{},
		&models.AnalyticsEvent{}, &models.LearningPath{}, &models.LearningPathCourse{}, &models.WrongQuestion{},
	); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	if err := ensureSearchIndex(db); err != nil {
		// Search falls back to LIKE queries when the FTS5 index is unavailable.
		slog.Warn("初始化全文检索索引失败，搜索将使用降级模式", "error", err)
	}
	return db, nil
}
