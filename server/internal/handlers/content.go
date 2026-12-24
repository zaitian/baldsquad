package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

func (h *Handler) Home(c *gin.Context) {
	categories, categoryRows := h.categoryRows()
	_ = categories

	var courses []models.Course
	h.DB.Preload("Category").Where("status = ?", "published").
		Order("sort asc, id asc").Limit(8).Find(&courses)
	courseRows := make([]gin.H, 0, len(courses))
	for _, course := range courses {
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "published").Count(&count)
		courseRows = append(courseRows, courseCard(course, count))
	}

	var stats struct {
		Courses  int64 `json:"courses"`
		Chapters int64 `json:"chapters"`
		Users    int64 `json:"users"`
		Comments int64 `json:"comments"`
	}
	h.DB.Model(&models.Course{}).Where("status = ?", "published").Count(&stats.Courses)
	h.DB.Model(&models.Chapter{}).Where("status = ?", "published").Count(&stats.Chapters)
	h.DB.Model(&models.User{}).Where("status = ?", "active").Count(&stats.Users)
	h.DB.Model(&models.Comment{}).Where("status = ?", "visible").Count(&stats.Comments)

	c.JSON(http.StatusOK, gin.H{
		"categories": categoryRows,
		"courses":    courseRows,
		"stats":      stats,
	})
}

func (h *Handler) categoryRows() ([]models.Category, []gin.H) {
	var categories []models.Category
	h.DB.Order("sort asc, id asc").Find(&categories)
	rows := make([]gin.H, 0, len(categories))
	for _, cat := range categories {
		var count int64
		h.DB.Model(&models.Course{}).Where("category_id = ? AND status = ?", cat.ID, "published").Count(&count)
		if count == 0 {
			continue
		}
		rows = append(rows, gin.H{
			"id":           cat.ID,
			"name":         cat.Name,
			"slug":         cat.Slug,
			"icon":         cat.Icon,
			"description":  cat.Description,
			"sort":         cat.Sort,
			"course_count": count,
		})
	}
	return categories, rows
}

func (h *Handler) ListCategories(c *gin.Context) {
	_, rows := h.categoryRows()
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

func (h *Handler) ListCourses(c *gin.Context) {
	page, pageSize, offset := pageParams(c, 12)
	query := h.DB.Model(&models.Course{}).Where("status = ?", "published")
	if category := strings.TrimSpace(c.Query("category")); category != "" {
		query = query.Where("category_id IN (SELECT id FROM categories WHERE slug = ?)", category)
	}
	if level := strings.TrimSpace(c.Query("level")); level != "" {
		query = query.Where("level = ?", level)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("(title LIKE ? ESCAPE '\\' OR summary LIKE ? ESCAPE '\\' OR tags LIKE ? ESCAPE '\\')", like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询课程失败")
		return
	}
	var courses []models.Course
	if err := query.Preload("Category").Order("sort asc, id asc").Offset(offset).Limit(pageSize).Find(&courses).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询课程失败")
		return
	}
	items := make([]gin.H, 0, len(courses))
	for _, course := range courses {
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "published").Count(&count)
		items = append(items, courseCard(course, count))
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *Handler) GetCourse(c *gin.Context) {
	slug := c.Param("slug")
	var course models.Course
	if err := h.DB.Preload("Category").Where("slug = ? AND status = ?", slug, "published").First(&course).Error; err != nil {
		if isNotFound(err) {
			fail(c, http.StatusNotFound, "课程不存在或尚未发布")
			return
		}
		fail(c, http.StatusInternalServerError, "查询课程失败")
		return
	}
	var chapters []models.Chapter
	h.DB.Where("course_id = ? AND status = ?", course.ID, "published").Order("sort asc, id asc").Find(&chapters)

	user := currentUser(c)
	completed := map[uint]bool{}
	isFavorite := false
	if user != nil {
		var progresses []models.Progress
		h.DB.Where("user_id = ? AND completed = ?", user.ID, true).Find(&progresses)
		for _, p := range progresses {
			completed[p.ChapterID] = true
		}
		var favCount int64
		h.DB.Model(&models.Favorite{}).Where("user_id = ? AND course_id = ?", user.ID, course.ID).Count(&favCount)
		isFavorite = favCount > 0
	}

	chapterRows := make([]gin.H, 0, len(chapters))
	completedCount := 0
	for _, ch := range chapters {
		if completed[ch.ID] {
			completedCount++
		}
		chapterRows = append(chapterRows, gin.H{
			"id":         ch.ID,
			"title":      ch.Title,
			"slug":       ch.Slug,
			"summary":    ch.Summary,
			"sort":       ch.Sort,
			"completed":  completed[ch.ID],
			"updated_at": ch.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"course":           courseCard(course, int64(len(chapters))),
		"chapters":         chapterRows,
		"is_favorite":      isFavorite,
		"completed_count":  completedCount,
		"first_chapter_id": firstChapterID(chapters),
	})
}

func firstChapterID(chapters []models.Chapter) uint {
	if len(chapters) == 0 {
		return 0
	}
	return chapters[0].ID
}

func (h *Handler) GetChapter(c *gin.Context) {
	courseSlug := c.Param("slug")
	chapterSlug := c.Param("chapterSlug")

	var course models.Course
	if err := h.DB.Preload("Category").Where("slug = ? AND status = ?", courseSlug, "published").First(&course).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在或尚未发布")
		return
	}
	var chapter models.Chapter
	if err := h.DB.Where("course_id = ? AND slug = ? AND status = ?", course.ID, chapterSlug, "published").First(&chapter).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在或尚未发布")
		return
	}

	var chapters []models.Chapter
	h.DB.Where("course_id = ? AND status = ?", course.ID, "published").Order("sort asc, id asc").Find(&chapters)

	user := currentUser(c)
	completed := map[uint]bool{}
	if user != nil {
		var progresses []models.Progress
		h.DB.Where("user_id = ? AND completed = ?", user.ID, true).Find(&progresses)
		for _, p := range progresses {
			completed[p.ChapterID] = true
		}
	}

	var prev, next gin.H
	chapterRows := make([]gin.H, 0, len(chapters))
	for i, ch := range chapters {
		chapterRows = append(chapterRows, gin.H{
			"id":        ch.ID,
			"title":     ch.Title,
			"slug":      ch.Slug,
			"summary":   ch.Summary,
			"sort":      ch.Sort,
			"completed": completed[ch.ID],
		})
		if ch.ID == chapter.ID {
			if i > 0 {
				prev = gin.H{"title": chapters[i-1].Title, "slug": chapters[i-1].Slug}
			}
			if i < len(chapters)-1 {
				next = gin.H{"title": chapters[i+1].Title, "slug": chapters[i+1].Slug}
			}
		}
	}

	var quizzes []models.Quiz
	h.DB.Where("chapter_id = ?", chapter.ID).Order("sort asc, id asc").Find(&quizzes)
	quizRows := make([]gin.H, 0, len(quizzes))
	for _, q := range quizzes {
		quizRows = append(quizRows, gin.H{
			"id":       q.ID,
			"question": q.Question,
			"options":  quizOptions(q),
			"sort":     q.Sort,
		})
	}

	comments := h.commentRows(chapter.ID, false)

	state := gin.H{"completed": completed[chapter.ID], "favorite": false, "note": ""}
	quizStats := gin.H{"attempts": int64(0), "best_score": 0, "latest_score": 0, "records": []gin.H{}}
	if user != nil {
		var favCount int64
		h.DB.Model(&models.Favorite{}).Where("user_id = ? AND course_id = ?", user.ID, course.ID).Count(&favCount)
		state["favorite"] = favCount > 0
		var note models.Note
		if err := h.DB.Where("user_id = ? AND chapter_id = ?", user.ID, chapter.ID).First(&note).Error; err == nil {
			state["note"] = note.Content
		}

		var attemptsCount int64
		h.DB.Model(&models.AnalyticsEvent{}).
			Where("type = ? AND user_id = ? AND ref_id = ?", eventQuizSubmit, user.ID, chapter.ID).
			Count(&attemptsCount)
		var bestScore int64
		h.DB.Model(&models.AnalyticsEvent{}).
			Where("type = ? AND user_id = ? AND ref_id = ?", eventQuizSubmit, user.ID, chapter.ID).
			Select("COALESCE(MAX(value), 0)").Scan(&bestScore)
		var events []models.AnalyticsEvent
		h.DB.Where("type = ? AND user_id = ? AND ref_id = ?", eventQuizSubmit, user.ID, chapter.ID).
			Order("created_at desc, id desc").Limit(5).Find(&events)
		records := make([]gin.H, 0, len(events))
		latest := 0
		for i, ev := range events {
			if i == 0 {
				latest = int(ev.Value)
			}
			records = append(records, gin.H{"score": ev.Value, "created_at": ev.CreatedAt})
		}
		quizStats = gin.H{
			"attempts":     attemptsCount,
			"best_score":   int(bestScore),
			"latest_score": latest,
			"records":      records,
		}
	}

	recommended := make([]gin.H, 0)
	var related []models.Course
	h.DB.Preload("Category").
		Where("category_id = ? AND status = ? AND id <> ?", course.CategoryID, "published", course.ID).
		Order("sort asc, id asc").Limit(4).Find(&related)
	for _, rc := range related {
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", rc.ID, "published").Count(&count)
		recommended = append(recommended, courseCard(rc, count))
	}

	c.JSON(http.StatusOK, gin.H{
		"course":              courseCard(course, int64(len(chapters))),
		"chapter":             gin.H{"id": chapter.ID, "title": chapter.Title, "slug": chapter.Slug, "summary": chapter.Summary, "content": chapter.Content, "sort": chapter.Sort, "updated_at": chapter.UpdatedAt},
		"chapters":            chapterRows,
		"prev":                prev,
		"next":                next,
		"quizzes":             quizRows,
		"comments":            comments,
		"state":               state,
		"quiz_stats":          quizStats,
		"path_positions":      h.chapterPathPositions(course.ID, chapter.ID),
		"recommended_courses": recommended,
	})
}

func (h *Handler) Search(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusOK, gin.H{"q": q, "courses": []gin.H{}, "chapters": []gin.H{}, "total": 0})
		return
	}
	like := "%" + escapeLike(q) + "%"

	var courses []models.Course
	h.DB.Preload("Category").Where("status = ? AND (title LIKE ? ESCAPE '\\' OR summary LIKE ? ESCAPE '\\' OR tags LIKE ? ESCAPE '\\')", "published", like, like, like).
		Order("sort asc, id asc").Limit(10).Find(&courses)
	courseRows := make([]gin.H, 0, len(courses))
	for _, course := range courses {
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "published").Count(&count)
		row := courseCard(course, count)
		row["category"] = gin.H{"name": course.Category.Name, "slug": course.Category.Slug}
		courseRows = append(courseRows, row)
	}

	var chapters []models.Chapter
	h.DB.Where("status = ? AND (title LIKE ? ESCAPE '\\' OR summary LIKE ? ESCAPE '\\' OR content LIKE ? ESCAPE '\\')", "published", like, like, like).
		Order("course_id asc, sort asc").Limit(30).Find(&chapters)
	courseIDs := make([]uint, 0, len(chapters))
	for _, ch := range chapters {
		courseIDs = append(courseIDs, ch.CourseID)
	}
	courseMap := map[uint]models.Course{}
	if len(courseIDs) > 0 {
		var related []models.Course
		h.DB.Where("id IN ?", courseIDs).Find(&related)
		for _, course := range related {
			courseMap[course.ID] = course
		}
	}
	chapterRows := make([]gin.H, 0, len(chapters))
	for _, ch := range chapters {
		course, exists := courseMap[ch.CourseID]
		if !exists || course.Status != "published" {
			continue
		}
		chapterRows = append(chapterRows, gin.H{
			"id":            ch.ID,
			"title":         ch.Title,
			"slug":          ch.Slug,
			"snippet":       makeSnippet(ch.Content, q, 120),
			"course_title":  course.Title,
			"course_slug":   course.Slug,
			"course_id":     course.ID,
			"updated_at":    ch.UpdatedAt,
		})
	}

	total := len(courseRows) + len(chapterRows)
	h.recordEvent(c, eventSearch, 0, int64(total), truncateRunes(q, 60), c.Query("visitor_id"))
	c.JSON(http.StatusOK, gin.H{
		"q":        q,
		"courses":  courseRows,
		"chapters": chapterRows,
		"total":    total,
	})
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
