package database

import (
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

// SeedDefaultPaths creates two demo learning paths when no path exists yet.
func SeedDefaultPaths(db *gorm.DB) {
	var count int64
	db.Model(&models.LearningPath{}).Count(&count)
	if count > 0 {
		return
	}
	defaults := []struct {
		slug, title, summary, cover, level string
		courses                            []string
	}{
		{
			slug: "frontend-engineer", title: "前端工程师入门",
			summary: "从 HTML、CSS 基础到 JavaScript、TypeScript 与 Vue 3，循序渐进构建前端开发能力。",
			cover:   "🧭", level: "beginner",
			courses: []string{"html", "css", "javascript", "typescript", "vue3"},
		},
		{
			slug: "go-backend", title: "Go 后端工程师入门",
			summary: "从 Go 语言、Git、Linux 到 Gin Web、MySQL、Redis 与 Docker，掌握后端开发完整路径。",
			cover:   "🛠️", level: "intermediate",
			courses: []string{"go", "git", "linux", "gin", "mysql", "redis", "docker"},
		},
	}
	for i, item := range defaults {
		path := models.LearningPath{
			Title: item.title, Slug: item.slug, Summary: item.summary,
			Cover: item.cover, Level: item.level, Status: "published", Sort: i + 1,
		}
		if err := db.Create(&path).Error; err != nil {
			continue
		}
		sortNo := 0
		for _, courseSlug := range item.courses {
			var course models.Course
			if err := db.Where("slug = ?", courseSlug).First(&course).Error; err != nil {
				continue
			}
			sortNo++
			db.Create(&models.LearningPathCourse{PathID: path.ID, CourseID: course.ID, Sort: sortNo})
		}
	}
}
