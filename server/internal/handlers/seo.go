package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

type sitemapChapterRow struct {
	CourseSlug  string    `gorm:"column:course_slug"`
	ChapterSlug string    `gorm:"column:chapter_slug"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// Sitemap returns public page URLs with lastmod timestamps for sitemap.xml.
func (h *Handler) Sitemap(c *gin.Context) {
	if cached, ok := h.cache.Get("sitemap"); ok {
		c.JSON(http.StatusOK, cached)
		return
	}

	items := make([]gin.H, 0, 64)
	var latest time.Time
	noteLatest := func(t time.Time) {
		if t.After(latest) {
			latest = t
		}
	}

	var courses []models.Course
	h.DB.Select("id", "slug", "category_id", "updated_at").Where("status = ?", "published").
		Order("sort asc, id asc").Find(&courses)
	for _, course := range courses {
		noteLatest(course.UpdatedAt)
		items = append(items, gin.H{"path": "/course/" + course.Slug, "lastmod": course.UpdatedAt})
	}

	var chapters []sitemapChapterRow
	h.DB.Raw(`SELECT courses.slug AS course_slug, chapters.slug AS chapter_slug, chapters.updated_at AS updated_at
		FROM chapters JOIN courses ON courses.id = chapters.course_id
		WHERE chapters.status = ? AND courses.status = ?
		ORDER BY courses.sort ASC, chapters.sort ASC, chapters.id ASC`, "published", "published").Scan(&chapters)
	for _, ch := range chapters {
		noteLatest(ch.UpdatedAt)
		items = append(items, gin.H{"path": "/learn/" + ch.CourseSlug + "/" + ch.ChapterSlug, "lastmod": ch.UpdatedAt})
	}

	var categories []models.Category
	h.DB.Select("id", "slug").Order("sort asc, id asc").Find(&categories)
	courseCounts := map[uint]int64{}
	type categoryCount struct {
		CategoryID uint
		Count      int64
	}
	var counts []categoryCount
	h.DB.Model(&models.Course{}).Select("category_id, COUNT(*) AS count").
		Where("status = ?", "published").Group("category_id").Scan(&counts)
	for _, row := range counts {
		courseCounts[row.CategoryID] = row.Count
	}
	for _, cat := range categories {
		if courseCounts[cat.ID] == 0 {
			continue
		}
		items = append(items, gin.H{"path": "/category/" + cat.Slug})
	}

	var paths []models.LearningPath
	h.DB.Select("id", "slug", "updated_at").Where("status = ?", "published").
		Order("sort asc, id asc").Find(&paths)
	for _, p := range paths {
		noteLatest(p.UpdatedAt)
		items = append(items, gin.H{"path": "/path/" + p.Slug, "lastmod": p.UpdatedAt})
	}

	staticPages := []gin.H{
		{"path": "/", "lastmod": latest},
		{"path": "/courses"},
		{"path": "/paths"},
		{"path": "/developers"},
	}
	items = append(staticPages, items...)

	payload := gin.H{"items": items}
	h.cache.SetWithTTL("sitemap", payload, 10*time.Minute)
	c.JSON(http.StatusOK, payload)
}
