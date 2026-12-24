package database

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"baldsquad/server/internal/models"
)

// CopyAll copies every table from src (usually SQLite) into dst (usually
// PostgreSQL) in dependency order. Existing rows in dst are kept untouched
// (ON CONFLICT DO NOTHING) so the copy can be re-run safely. Sequences in
// PostgreSQL are reset afterwards so new inserts get fresh IDs.
func CopyAll(src, dst *gorm.DB) (map[string]int64, error) {
	counts := map[string]int64{}

	// Copy rows in dependency order; explicit IDs are preserved.
	if err := copyModel[models.User](src, dst, counts, "users"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Category](src, dst, counts, "categories"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Course](src, dst, counts, "courses"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Chapter](src, dst, counts, "chapters"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Quiz](src, dst, counts, "quizzes"); err != nil {
		return counts, err
	}
	if err := copyModel[models.ChapterVersion](src, dst, counts, "chapter_versions"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Progress](src, dst, counts, "progresses"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Favorite](src, dst, counts, "favorites"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Note](src, dst, counts, "notes"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Comment](src, dst, counts, "comments"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Notification](src, dst, counts, "notifications"); err != nil {
		return counts, err
	}
	if err := copyModel[models.QuizAttempt](src, dst, counts, "quiz_attempts"); err != nil {
		return counts, err
	}
	if err := copyModel[models.RunRecord](src, dst, counts, "run_records"); err != nil {
		return counts, err
	}
	if err := copyModel[models.AdminLog](src, dst, counts, "admin_logs"); err != nil {
		return counts, err
	}
	if err := copyModel[models.AnalyticsEvent](src, dst, counts, "analytics_events"); err != nil {
		return counts, err
	}
	if err := copyModel[models.LearningPath](src, dst, counts, "learning_paths"); err != nil {
		return counts, err
	}
	if err := copyModel[models.LearningPathCourse](src, dst, counts, "learning_path_courses"); err != nil {
		return counts, err
	}
	if err := copyModel[models.WrongQuestion](src, dst, counts, "wrong_questions"); err != nil {
		return counts, err
	}
	if err := copyModel[models.SiteSetting](src, dst, counts, "site_settings"); err != nil {
		return counts, err
	}
	if err := copyModel[models.APIToken](src, dst, counts, "api_tokens"); err != nil {
		return counts, err
	}
	if err := copyModel[models.Webhook](src, dst, counts, "webhooks"); err != nil {
		return counts, err
	}
	if err := copyModel[models.WebhookDelivery](src, dst, counts, "webhook_deliveries"); err != nil {
		return counts, err
	}

	for table := range counts {
		if err := resetSequence(dst, table); err != nil {
			return counts, err
		}
	}
	return counts, nil
}

func copyModel[T any](src, dst *gorm.DB, counts map[string]int64, table string) error {
	var rows []T
	if err := src.Omit(clause.Associations).Find(&rows).Error; err != nil {
		return fmt.Errorf("read %s: %w", table, err)
	}
	counts[table] = int64(len(rows))
	if len(rows) == 0 {
		return nil
	}
	if err := dst.Omit(clause.Associations).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&rows, 100).Error; err != nil {
		return fmt.Errorf("write %s: %w", table, err)
	}
	return nil
}

// resetSequence moves the PostgreSQL serial/identity sequence past the copied IDs.
func resetSequence(db *gorm.DB, table string) error {
	if db.Dialector.Name() != "postgres" {
		return nil
	}
	stmt := fmt.Sprintf(
		`SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE((SELECT MAX(id) FROM %s), 0) + 1, false)`,
		table, table,
	)
	if err := db.Exec(stmt).Error; err != nil {
		return fmt.Errorf("reset sequence %s: %w", table, err)
	}
	return nil
}
