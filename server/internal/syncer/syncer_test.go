package syncer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestSyncContentLifecycle(t *testing.T) {
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")
	writeFile(t, filepath.Join(contentDir, "frontend", "category.yaml"), "name: 前端开发\nicon: 🎨\nsort: 1\n")
	writeFile(t, filepath.Join(contentDir, "frontend", "demo", "course.yaml"), "title: 示例课程\nsummary: 演示\nlevel: beginner\ntags: [Demo, 前端]\nsort: 1\n")
	writeFile(t, filepath.Join(contentDir, "frontend", "demo", "02-second.md"), `---
title: 第二节
summary: 第二
quiz:
  - question: 1+1=?
    options: ["1", "2"]
    answer: 1
    explanation: 算术
---
第二节正文
`)
	writeFile(t, filepath.Join(contentDir, "frontend", "demo", "01-first.md"), `---
title: 第一节
order: 1
---
第一节正文
`)

	cfg := &config.Config{DBPath: filepath.Join(dir, "test.db")}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	res, err := syncer.Sync(db, contentDir)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Categories != 1 || res.Courses != 1 || res.Chapters != 2 || res.Quizzes != 1 || len(res.Errors) != 0 {
		t.Fatalf("unexpected sync result: %+v", res)
	}

	var course models.Course
	if err := db.Preload("Category").Where("slug = ?", "demo").First(&course).Error; err != nil {
		t.Fatalf("find course: %v", err)
	}
	if course.Category.Name != "前端开发" || course.Tags != "Demo,前端" {
		t.Fatalf("unexpected course: %+v", course)
	}

	var chapters []models.Chapter
	db.Where("course_id = ?", course.ID).Order("sort asc").Find(&chapters)
	if len(chapters) != 2 || chapters[0].Title != "第一节" || chapters[1].Title != "第二节" {
		t.Fatalf("unexpected chapter order: %+v", chapters)
	}
	if chapters[0].Slug != "first" || chapters[1].Slug != "second" {
		t.Fatalf("unexpected slugs: %s, %s", chapters[0].Slug, chapters[1].Slug)
	}

	// Manual chapters created in the admin panel must survive a content sync.
	manual := models.Chapter{CourseID: course.ID, Title: "手动章节", Slug: "manual", Status: "published"}
	if err := db.Create(&manual).Error; err != nil {
		t.Fatalf("create manual chapter: %v", err)
	}

	// Remove the second chapter file and re-sync; it should be pruned.
	if err := os.Remove(filepath.Join(contentDir, "frontend", "demo", "02-second.md")); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	res, err = syncer.Sync(db, contentDir)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if res.Chapters != 1 || res.Quizzes != 0 {
		t.Fatalf("expected pruned chapter, got %+v", res)
	}
	var count int64
	db.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Count(&count)
	if count != 2 {
		t.Fatalf("expected first + manual chapter to remain, got %d", count)
	}
	db.Model(&models.Chapter{}).Where("slug = ?", "second").Count(&count)
	if count != 0 {
		t.Fatalf("deleted chapter should be removed")
	}
}

func TestRepositoryContentValid(t *testing.T) {
	contentDir := filepath.Join("..", "..", "content")
	if _, err := os.Stat(contentDir); err != nil {
		t.Skipf("repository content directory not found: %v", err)
	}
	dir := t.TempDir()
	cfg := &config.Config{DBPath: filepath.Join(dir, "content.db")}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	res, err := syncer.Sync(db, contentDir)
	if err != nil {
		t.Fatalf("sync repository content: %v", err)
	}
	if len(res.Issues) != 0 {
		t.Fatalf("repository content should pass validation without issues, got: %+v", res.Issues)
	}
	if res.Courses < 10 {
		t.Fatalf("expected at least 10 courses, got %d", res.Courses)
	}
	if res.Chapters < 50 {
		t.Fatalf("expected at least 50 chapters, got %d", res.Chapters)
	}
	if res.Quizzes < res.Chapters {
		t.Fatalf("every chapter should have at least one quiz: chapters=%d quizzes=%d", res.Chapters, res.Quizzes)
	}
}

func TestSyncValidationReport(t *testing.T) {
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")
	writeFile(t, filepath.Join(contentDir, "valid", "category.yaml"), "name: 分类A\nicon: 📘\n")
	writeFile(t, filepath.Join(contentDir, "valid", "dup", "course.yaml"), "title: 校验课程\n")
	writeFile(t, filepath.Join(contentDir, "valid", "dup", "01-vars.md"), `---
title: 变量
quiz:
  - question: 非法答案
    options: ["a", "b"]
    answer: 5
    explanation: 越界
---
`+"```unknownlang run\nfoo\n```\n")
	writeFile(t, filepath.Join(contentDir, "valid", "dup", "02-vars.md"), "---\ntitle: 重复 Slug\n---\n正文\n")
	writeFile(t, filepath.Join(contentDir, "valid", "dup", "03-notitle.md"), "---\nsummary: 缺少标题\n---\n正文\n")
	writeFile(t, filepath.Join(contentDir, "invalid", "category.yaml"), "icon: ⚠️\n")

	cfg := &config.Config{DBPath: filepath.Join(dir, "test.db")}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	res, err := syncer.Sync(db, contentDir)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Categories != 1 || res.Courses != 1 || res.Chapters != 1 || res.Quizzes != 0 {
		t.Fatalf("unexpected sync result: %+v", res)
	}
	if len(res.Issues) == 0 || len(res.Errors) == 0 {
		t.Fatalf("expected validation issues and errors, got %+v", res)
	}

	expectIssue := func(severity, pathPart, msgPart string) {
		t.Helper()
		for _, issue := range res.Issues {
			if issue.Severity == severity && strings.Contains(issue.Path, pathPart) && strings.Contains(issue.Message, msgPart) {
				return
			}
		}
		t.Fatalf("missing issue severity=%s path~%s msg~%s in %+v", severity, pathPart, msgPart, res.Issues)
	}
	expectIssue("warning", "01-vars.md", "无法识别")
	expectIssue("warning", "01-vars.md", "暂不支持在线运行")
	expectIssue("error", "01-vars.md", "正确选项索引")
	expectIssue("error", "02-vars.md", "slug")
	expectIssue("error", "03-notitle.md", "title")
	expectIssue("error", "invalid/category.yaml", "name")
}

func TestSplitFrontmatter(t *testing.T) {
	fm, body := syncer.SplitFrontmatter("---\ntitle: Hi\r\n---\r\n\r\n# Body\r\n")
	if fm != "title: Hi" {
		t.Fatalf("unexpected frontmatter: %q", fm)
	}
	if body != "# Body\n" {
		t.Fatalf("unexpected body: %q", body)
	}

	fm, body = syncer.SplitFrontmatter("plain markdown")
	if fm != "" || body != "plain markdown" {
		t.Fatalf("non-frontmatter content should pass through: %q / %q", fm, body)
	}
}
