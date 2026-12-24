package database

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/models"
)

// allModels is the ordered list used for AutoMigrate and data migration.
var allModels = []any{
	&models.User{}, &models.Category{}, &models.Course{}, &models.Chapter{},
	&models.Quiz{}, &models.ChapterVersion{}, &models.Progress{}, &models.Favorite{}, &models.Note{},
	&models.Comment{}, &models.Notification{}, &models.QuizAttempt{}, &models.RunRecord{}, &models.AdminLog{},
	&models.AnalyticsEvent{}, &models.LearningPath{}, &models.LearningPathCourse{}, &models.WrongQuestion{},
	&models.SiteSetting{}, &models.APIToken{}, &models.Webhook{}, &models.WebhookDelivery{},
}

// IsSQLite reports whether the configured driver is SQLite.
func IsSQLite(cfg *config.Config) bool {
	driver := strings.ToLower(strings.TrimSpace(cfg.DBDriver))
	return driver == "" || driver == "sqlite"
}

func slowThreshold(cfg *config.Config) time.Duration {
	ms := cfg.SlowSQLMS
	if ms <= 0 {
		ms = 500
	}
	return time.Duration(ms) * time.Millisecond
}

func newGormLogger(cfg *config.Config) logger.Interface {
	return logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
		SlowThreshold:             slowThreshold(cfg),
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
	})
}

func Open(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	useSQLite := IsSQLite(cfg)
	if useSQLite {
		if dir := filepath.Dir(cfg.DBPath); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
		registerSearchFunctions()
		dialector = sqlite.Open(cfg.DBPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	} else {
		dialector = postgres.Open(cfg.DatabaseURL)
	}

	db, err := gorm.Open(dialector, &gorm.Config{Logger: newGormLogger(cfg)})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.AutoMigrate(allModels...); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	if useSQLite {
		if err := ensureSearchIndex(db); err != nil {
			// Search falls back to LIKE queries when the FTS5 index is unavailable.
			slog.Warn("初始化全文检索索引失败，搜索将使用降级模式", "error", err)
		}
	}
	return db, nil
}
