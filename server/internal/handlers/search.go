package handlers

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/searchtext"
)

type searchFilters struct {
	Type     string
	Category string
	Level    string
}

func parseSearchFilters(c *gin.Context) searchFilters {
	f := searchFilters{
		Type:     strings.ToLower(strings.TrimSpace(c.Query("type"))),
		Category: strings.TrimSpace(c.Query("category")),
		Level:    strings.ToLower(strings.TrimSpace(c.Query("level"))),
	}
	if f.Type != "course" && f.Type != "chapter" {
		f.Type = "all"
	}
	if f.Level != "beginner" && f.Level != "intermediate" && f.Level != "advanced" {
		f.Level = ""
	}
	return f
}

func (f searchFilters) payload() gin.H {
	return gin.H{"type": f.Type, "category": f.Category, "level": f.Level}
}

// Search returns matching courses and chapters ordered by FTS5 relevance. It
// uses the search_index FTS5 table with CJK-aware segmentation and falls back to
// LIKE matching when the full-text index is unavailable.
func (h *Handler) Search(c *gin.Context) {
	started := time.Now()
	q := strings.TrimSpace(c.Query("q"))
	filters := parseSearchFilters(c)
	empty := gin.H{
		"q":        q,
		"courses":  []gin.H{},
		"chapters": []gin.H{},
		"total":    0,
		"filters":  filters.payload(),
		"took_ms":  0,
	}
	if q == "" {
		c.JSON(http.StatusOK, empty)
		return
	}

	var courseIDs, chapterIDs []uint
	match := searchtext.BuildMatchQuery(q)
	if match != "" {
		if h.UseFTS {
			var err error
			courseIDs, chapterIDs, err = h.ftsSearchIDs(match, filters)
			if err != nil {
				slog.Warn("全文检索失败，降级为 LIKE 查询", "error", err, "q", q)
				courseIDs, chapterIDs = h.likeSearchIDs(q, filters)
			}
		} else {
			// PostgreSQL (or FTS disabled): fall back to case-insensitive LIKE matching.
			courseIDs, chapterIDs = h.likeSearchIDs(q, filters)
		}
	}

	courseRows := h.buildSearchCourseRows(courseIDs, q, filters)
	chapterRows := h.buildSearchChapterRows(chapterIDs, q, filters)

	total := len(courseRows) + len(chapterRows)
	h.recordEvent(c, eventSearch, 0, int64(total), truncateRunes(q, 60), c.Query("visitor_id"))
	if total > 0 {
		// Keep the cached hot keyword list fresh when a search produced results.
		h.cache.Delete("search_hot")
	}
	c.JSON(http.StatusOK, gin.H{
		"q":        q,
		"courses":  courseRows,
		"chapters": chapterRows,
		"total":    total,
		"filters":  filters.payload(),
		"took_ms":  time.Since(started).Milliseconds(),
	})
}

func (h *Handler) ftsSearchIDs(match string, filters searchFilters) (courseIDs, chapterIDs []uint, err error) {
	if filters.Type != "chapter" {
		if err = h.DB.Raw(
			"SELECT CAST(ref_id AS INTEGER) AS id FROM search_index WHERE search_index MATCH ? AND kind = 'course' ORDER BY rank LIMIT 50",
			match,
		).Scan(&courseIDs).Error; err != nil {
			return nil, nil, err
		}
	}
	if filters.Type != "course" {
		if err = h.DB.Raw(
			"SELECT CAST(ref_id AS INTEGER) AS id FROM search_index WHERE search_index MATCH ? AND kind = 'chapter' ORDER BY rank LIMIT 100",
			match,
		).Scan(&chapterIDs).Error; err != nil {
			return nil, nil, err
		}
	}
	return courseIDs, chapterIDs, nil
}

func (h *Handler) likeSearchIDs(q string, filters searchFilters) (courseIDs, chapterIDs []uint) {
	like := "%" + strings.ToLower(escapeLike(q)) + "%"
	if filters.Type != "chapter" {
		h.DB.Model(&models.Course{}).
			Where("status = ? AND (LOWER(title) LIKE ? ESCAPE '\\' OR LOWER(summary) LIKE ? ESCAPE '\\' OR LOWER(tags) LIKE ? ESCAPE '\\')", "published", like, like, like).
			Order("sort asc, id asc").Limit(50).Pluck("id", &courseIDs)
	}
	if filters.Type != "course" {
		h.DB.Model(&models.Chapter{}).
			Where("status = ? AND (LOWER(title) LIKE ? ESCAPE '\\' OR LOWER(summary) LIKE ? ESCAPE '\\' OR LOWER(content) LIKE ? ESCAPE '\\')", "published", like, like, like).
			Order("course_id asc, sort asc").Limit(100).Pluck("id", &chapterIDs)
	}
	return courseIDs, chapterIDs
}

func (h *Handler) buildSearchCourseRows(ids []uint, q string, filters searchFilters) []gin.H {
	rows := make([]gin.H, 0, len(ids))
	if len(ids) == 0 {
		return rows
	}
	query := h.DB.Preload("Category").Where("id IN ? AND status = ?", ids, "published")
	if filters.Category != "" {
		query = query.Where("category_id IN (SELECT id FROM categories WHERE slug = ?)", filters.Category)
	}
	if filters.Level != "" {
		query = query.Where("level = ?", filters.Level)
	}
	var courses []models.Course
	if err := query.Find(&courses).Error; err != nil {
		slog.Warn("查询搜索课程失败", "error", err)
		return rows
	}
	byID := make(map[uint]models.Course, len(courses))
	for _, course := range courses {
		byID[course.ID] = course
	}
	for _, id := range ids {
		course, ok := byID[id]
		if !ok {
			continue
		}
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "published").Count(&count)
		row := courseCard(course, count)
		row["category"] = gin.H{"name": course.Category.Name, "slug": course.Category.Slug}
		row["title_highlight"] = searchtext.Highlight(course.Title, q)
		row["summary_highlight"] = searchtext.Highlight(course.Summary, q)
		rows = append(rows, row)
	}
	return rows
}

func (h *Handler) buildSearchChapterRows(ids []uint, q string, filters searchFilters) []gin.H {
	rows := make([]gin.H, 0, len(ids))
	if len(ids) == 0 {
		return rows
	}
	query := h.DB.Where("id IN ? AND status = ?", ids, "published")
	if filters.Category != "" || filters.Level != "" {
		sub := "SELECT id FROM courses WHERE status = ?"
		args := []any{"published"}
		if filters.Category != "" {
			sub += " AND category_id IN (SELECT id FROM categories WHERE slug = ?)"
			args = append(args, filters.Category)
		}
		if filters.Level != "" {
			sub += " AND level = ?"
			args = append(args, filters.Level)
		}
		query = query.Where("course_id IN ("+sub+")", args...)
	}
	var chapters []models.Chapter
	if err := query.Find(&chapters).Error; err != nil {
		slog.Warn("查询搜索章节失败", "error", err)
		return rows
	}
	byID := make(map[uint]models.Chapter, len(chapters))
	courseIDs := make([]uint, 0, len(chapters))
	for _, ch := range chapters {
		byID[ch.ID] = ch
		courseIDs = append(courseIDs, ch.CourseID)
	}
	courseMap := map[uint]models.Course{}
	if len(courseIDs) > 0 {
		var courses []models.Course
		h.DB.Where("id IN ? AND status = ?", courseIDs, "published").Find(&courses)
		for _, course := range courses {
			courseMap[course.ID] = course
		}
	}
	for _, id := range ids {
		ch, ok := byID[id]
		if !ok {
			continue
		}
		course, exists := courseMap[ch.CourseID]
		if !exists {
			continue
		}
		snippet := makeSnippet(ch.Content, q, 120)
		rows = append(rows, gin.H{
			"id":               ch.ID,
			"title":            ch.Title,
			"slug":             ch.Slug,
			"snippet":          snippet,
			"title_highlight":  searchtext.Highlight(ch.Title, q),
			"snippet_highlight": searchtext.Highlight(snippet, q),
			"course_title":     course.Title,
			"course_slug":      course.Slug,
			"course_id":        course.ID,
			"course_level":     course.Level,
			"updated_at":       ch.UpdatedAt,
		})
	}
	return rows
}

// HotSearches returns the most frequent keywords that produced results in the last 30 days.
func (h *Handler) HotSearches(c *gin.Context) {
	if cached, ok := h.cache.Get("search_hot"); ok {
		c.JSON(http.StatusOK, cached)
		return
	}
	const days = 30
	now := time.Now()
	since := eventDate(now.AddDate(0, 0, -(days - 1)))
	rows := make([]searchKeywordRow, 0)
	if err := h.DB.Model(&models.AnalyticsEvent{}).
		Select("meta AS keyword, COUNT(*) AS count").
		Where("type = ? AND meta <> '' AND value > ? AND date >= ? AND date <= ?", eventSearch, 0, since, eventDate(now)).
		Group("meta").Order("count DESC, keyword ASC").Limit(8).Scan(&rows).Error; err != nil {
		slog.Warn("查询热门搜索词失败", "error", err)
	}
	payload := gin.H{"days": days, "items": rows}
	h.cache.SetWithTTL("search_hot", payload, 5*time.Minute)
	c.JSON(http.StatusOK, payload)
}

func makeSnippet(content, keyword string, length int) string {
	plain := stripMarkdown(content)
	runes := []rune(plain)
	if len(runes) <= length {
		return plain
	}
	lowerPlain := strings.ToLower(plain)
	lowerKeyword := strings.ToLower(keyword)
	byteIdx := strings.Index(lowerPlain, lowerKeyword)
	if byteIdx < 0 {
		return string(runes[:length]) + "..."
	}
	prefixRunes := len([]rune(plain[:byteIdx]))
	start := prefixRunes - 30
	if start < 0 {
		start = 0
	}
	end := start + length
	if end > len(runes) {
		end = len(runes)
		start = end - length
		if start < 0 {
			start = 0
		}
	}
	snippet := string(runes[start:end])
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(runes) {
		snippet += "..."
	}
	return snippet
}

func stripMarkdown(content string) string {
	replacer := strings.NewReplacer(
		"\r\n", " ", "\n", " ", "#", " ", "`", "", "*", "", ">", " ", "|", " ", "-", " ", "[", "", "]", "", "(", " ", ")", " ",
	)
	return strings.Join(strings.Fields(replacer.Replace(content)), " ")
}
