package database

import (
	"database/sql/driver"
	"fmt"
	"log/slog"
	"sync"

	gosqlite "github.com/glebarez/go-sqlite"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/searchtext"
)

var registerSearchFuncOnce sync.Once

// registerSearchFunctions exposes bs_segment() to SQLite so the FTS5 triggers
// can split CJK text into single-character tokens before indexing.
func registerSearchFunctions() {
	registerSearchFuncOnce.Do(func() {
		err := gosqlite.RegisterDeterministicScalarFunction("bs_segment", 1, func(_ *gosqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) == 0 || args[0] == nil {
				return "", nil
			}
			switch v := args[0].(type) {
			case string:
				return searchtext.Segment(v), nil
			case []byte:
				return searchtext.Segment(string(v)), nil
			default:
				return searchtext.Segment(fmt.Sprintf("%v", v)), nil
			}
		})
		if err != nil {
			slog.Error("注册全文检索分词函数失败", "error", err)
		}
	})
}

const searchIndexSchema = `
CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5(
	title,
	summary,
	body,
	kind UNINDEXED,
	ref_id UNINDEXED,
	tokenize='unicode61'
)`

var searchIndexTriggers = []string{
	`CREATE TRIGGER IF NOT EXISTS search_index_chapters_ai AFTER INSERT ON chapters BEGIN
		INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
		VALUES (NEW.id * 2, bs_segment(COALESCE(NEW.title, '')), bs_segment(COALESCE(NEW.summary, '')), bs_segment(COALESCE(NEW.content, '')), 'chapter', NEW.id);
	END`,
	`CREATE TRIGGER IF NOT EXISTS search_index_chapters_au AFTER UPDATE OF title, summary, content ON chapters BEGIN
		DELETE FROM search_index WHERE rowid = OLD.id * 2;
		INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
		VALUES (NEW.id * 2, bs_segment(COALESCE(NEW.title, '')), bs_segment(COALESCE(NEW.summary, '')), bs_segment(COALESCE(NEW.content, '')), 'chapter', NEW.id);
	END`,
	`CREATE TRIGGER IF NOT EXISTS search_index_chapters_ad AFTER DELETE ON chapters BEGIN
		DELETE FROM search_index WHERE rowid = OLD.id * 2;
	END`,
	`CREATE TRIGGER IF NOT EXISTS search_index_courses_ai AFTER INSERT ON courses BEGIN
		INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
		VALUES (NEW.id * 2 + 1, bs_segment(COALESCE(NEW.title, '')), bs_segment(COALESCE(NEW.summary, '') || ' ' || COALESCE(NEW.tags, '')), '', 'course', NEW.id);
	END`,
	`CREATE TRIGGER IF NOT EXISTS search_index_courses_au AFTER UPDATE OF title, summary, tags ON courses BEGIN
		DELETE FROM search_index WHERE rowid = OLD.id * 2 + 1;
		INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
		VALUES (NEW.id * 2 + 1, bs_segment(COALESCE(NEW.title, '')), bs_segment(COALESCE(NEW.summary, '') || ' ' || COALESCE(NEW.tags, '')), '', 'course', NEW.id);
	END`,
	`CREATE TRIGGER IF NOT EXISTS search_index_courses_ad AFTER DELETE ON courses BEGIN
		DELETE FROM search_index WHERE rowid = OLD.id * 2 + 1;
	END`,
}

// ensureSearchIndex creates the FTS5 virtual table and its maintenance triggers,
// then rebuilds the index when it drifted out of sync with the content tables
// (for example a database created before full-text search existed).
func ensureSearchIndex(db *gorm.DB) error {
	if err := db.Exec(searchIndexSchema).Error; err != nil {
		return fmt.Errorf("create search index: %w", err)
	}
	for _, stmt := range searchIndexTriggers {
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("create search index trigger: %w", err)
		}
	}
	var indexCount int64
	if err := db.Raw("SELECT COUNT(*) FROM search_index").Scan(&indexCount).Error; err != nil {
		return fmt.Errorf("count search index: %w", err)
	}
	var chapters, courses int64
	db.Model(&models.Chapter{}).Count(&chapters)
	db.Model(&models.Course{}).Count(&courses)
	if indexCount != chapters+courses {
		return RebuildSearchIndex(db)
	}
	return nil
}

// RebuildSearchIndex drops and repopulates the full-text index from courses and chapters.
func RebuildSearchIndex(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM search_index").Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
			SELECT id * 2 + 1, bs_segment(COALESCE(title, '')), bs_segment(COALESCE(summary, '') || ' ' || COALESCE(tags, '')), '', 'course', id
			FROM courses`).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO search_index(rowid, title, summary, body, kind, ref_id)
			SELECT id * 2, bs_segment(COALESCE(title, '')), bs_segment(COALESCE(summary, '')), bs_segment(COALESCE(content, '')), 'chapter', id
			FROM chapters`).Error
	})
}
