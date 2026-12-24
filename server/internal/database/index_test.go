package database_test

import (
	"testing"
)

func TestSearchPerformanceIndexesCreated(t *testing.T) {
	db := openTestDB(t)
	var names []string
	if err := db.Raw("SELECT name FROM sqlite_master WHERE type = 'index'").Scan(&names).Error; err != nil {
		t.Fatalf("list indexes: %v", err)
	}
	have := map[string]bool{}
	for _, name := range names {
		have[name] = true
	}
	expected := []string{
		"idx_course_status_sort",
		"idx_chapter_course_status",
		"idx_comment_chapter_status",
		"idx_progress_chapter",
		"idx_progress_completed",
		"idx_notification_user_read",
		"idx_path_status_sort",
	}
	for _, name := range expected {
		if !have[name] {
			t.Errorf("expected index %q to exist, got %v", name, names)
		}
	}
}
