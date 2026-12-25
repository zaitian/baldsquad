package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

func (h *Handler) MarkProgress(c *gin.Context) {
	user := currentUser(c)
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, chapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	var req struct {
		Completed *bool `json:"completed"`
	}
	if !bindJSON(c, &req) {
		return
	}
	completed := true
	if req.Completed != nil {
		completed = *req.Completed
	}
	var progress models.Progress
	wasCompleted := false
	err = h.DB.Where("user_id = ? AND chapter_id = ?", user.ID, chapter.ID).First(&progress).Error
	if isNotFound(err) {
		progress = models.Progress{UserID: user.ID, ChapterID: chapter.ID, Completed: completed}
		if err := h.DB.Create(&progress).Error; err != nil {
			fail(c, http.StatusInternalServerError, "保存学习进度失败")
			return
		}
	} else if err != nil {
		fail(c, http.StatusInternalServerError, "保存学习进度失败")
		return
	} else {
		wasCompleted = progress.Completed
		if err := h.DB.Model(&progress).Updates(map[string]any{"completed": completed, "updated_at": time.Now()}).Error; err != nil {
			fail(c, http.StatusInternalServerError, "保存学习进度失败")
			return
		}
	}
	if completed && !wasCompleted {
		h.emitWebhook("chapter.completed", gin.H{
			"user_id":       user.ID,
			"username":      user.Username,
			"chapter_id":    chapter.ID,
			"chapter_title": chapter.Title,
			"course_id":     chapter.CourseID,
		})
		h.emitCourseCompletedIfDone(user, chapter.CourseID)
	}
	c.JSON(http.StatusOK, gin.H{"chapter_id": chapter.ID, "completed": completed})
}

// emitCourseCompletedIfDone fires course.completed when the user has completed
// every published chapter of the course.
func (h *Handler) emitCourseCompletedIfDone(user *models.User, courseID uint) {
	var total int64
	h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", courseID, "published").Count(&total)
	if total == 0 {
		return
	}
	var done int64
	h.DB.Table("progresses").
		Joins("JOIN chapters ON chapters.id = progresses.chapter_id").
		Where("progresses.user_id = ? AND progresses.completed = ? AND chapters.course_id = ? AND chapters.status = ?", user.ID, true, courseID, "published").
		Count(&done)
	if done < total {
		return
	}
	var course models.Course
	if err := h.DB.First(&course, courseID).Error; err != nil {
		return
	}
	h.emitWebhook("course.completed", gin.H{
		"user_id":      user.ID,
		"username":     user.Username,
		"course_id":    course.ID,
		"course_title": course.Title,
		"course_slug":  course.Slug,
	})
}

func (h *Handler) ToggleFavorite(c *gin.Context) {
	user := currentUser(c)
	courseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.First(&course, courseID).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	var fav models.Favorite
	err = h.DB.Where("user_id = ? AND course_id = ?", user.ID, course.ID).First(&fav).Error
	favorite := false
	if isNotFound(err) {
		if err := h.DB.Create(&models.Favorite{UserID: user.ID, CourseID: course.ID}).Error; err != nil {
			fail(c, http.StatusInternalServerError, "收藏失败")
			return
		}
		favorite = true
	} else if err == nil {
		if err := h.DB.Delete(&fav).Error; err != nil {
			fail(c, http.StatusInternalServerError, "取消收藏失败")
			return
		}
	} else {
		fail(c, http.StatusInternalServerError, "操作失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"favorite": favorite})
}

type noteRequest struct {
	Content string `json:"content"`
}

func (h *Handler) GetNote(c *gin.Context) {
	user := currentUser(c)
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var note models.Note
	if err := h.DB.Where("user_id = ? AND chapter_id = ?", user.ID, chapterID).First(&note).Error; err != nil && !isNotFound(err) {
		fail(c, http.StatusInternalServerError, "读取笔记失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"content": note.Content, "updated_at": note.UpdatedAt})
}

func (h *Handler) SaveNote(c *gin.Context) {
	user := currentUser(c)
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var req noteRequest
	if !bindJSON(c, &req) {
		return
	}
	content, msg := validatePlainText(req.Content, "笔记内容", 20000, true)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, chapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	var note models.Note
	err = h.DB.Where("user_id = ? AND chapter_id = ?", user.ID, chapter.ID).First(&note).Error
	if isNotFound(err) {
		note = models.Note{UserID: user.ID, ChapterID: chapter.ID, Content: content}
		if err := h.DB.Create(&note).Error; err != nil {
			fail(c, http.StatusInternalServerError, "保存笔记失败")
			return
		}
	} else if err != nil {
		fail(c, http.StatusInternalServerError, "保存笔记失败")
		return
	} else {
		if err := h.DB.Model(&note).Updates(map[string]any{"content": content, "updated_at": time.Now()}).Error; err != nil {
			fail(c, http.StatusInternalServerError, "保存笔记失败")
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"content": content, "updated_at": time.Now()})
}

func (h *Handler) MyLearning(c *gin.Context) {
	user := currentUser(c)

	progressRows := make([]gin.H, 0)
	var progresses []models.Progress
	h.DB.Where("user_id = ? AND completed = ?", user.ID, true).Order("updated_at desc").Limit(100).Find(&progresses)
	for _, p := range progresses {
		var chapter models.Chapter
		if err := h.DB.First(&chapter, p.ChapterID).Error; err != nil {
			continue
		}
		var course models.Course
		if err := h.DB.First(&course, chapter.CourseID).Error; err != nil {
			continue
		}
		progressRows = append(progressRows, gin.H{
			"chapter_id":    chapter.ID,
			"chapter_title": chapter.Title,
			"chapter_slug":  chapter.Slug,
			"course_title":  course.Title,
			"course_slug":   course.Slug,
			"updated_at":    p.UpdatedAt,
		})
	}

	favoriteRows := make([]gin.H, 0)
	var favorites []models.Favorite
	h.DB.Where("user_id = ?", user.ID).Order("created_at desc").Find(&favorites)
	for _, fav := range favorites {
		var course models.Course
		if err := h.DB.Preload("Category").First(&course, fav.CourseID).Error; err != nil {
			continue
		}
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "published").Count(&count)
		favoriteRows = append(favoriteRows, courseCard(course, count))
	}

	noteRows := make([]gin.H, 0)
	var notes []models.Note
	h.DB.Where("user_id = ? AND content <> ''", user.ID).Order("updated_at desc").Limit(100).Find(&notes)
	for _, note := range notes {
		var chapter models.Chapter
		if err := h.DB.First(&chapter, note.ChapterID).Error; err != nil {
			continue
		}
		var course models.Course
		if err := h.DB.First(&course, chapter.CourseID).Error; err != nil {
			continue
		}
		noteRows = append(noteRows, gin.H{
			"id":            note.ID,
			"chapter_id":    chapter.ID,
			"chapter_title": chapter.Title,
			"chapter_slug":  chapter.Slug,
			"course_title":  course.Title,
			"course_slug":   course.Slug,
			"content":       truncateRunes(note.Content, 200),
			"updated_at":    note.UpdatedAt,
		})
	}

	var quizTotal, quizCorrect int64
	h.DB.Model(&models.QuizAttempt{}).Where("user_id = ?", user.ID).Count(&quizTotal)
	h.DB.Model(&models.QuizAttempt{}).Where("user_id = ? AND correct = ?", user.ID, true).Count(&quizCorrect)
	var wrongCount int64
	h.DB.Model(&models.WrongQuestion{}).Where("user_id = ?", user.ID).Count(&wrongCount)

	c.JSON(http.StatusOK, gin.H{
		"progress":  progressRows,
		"favorites": favoriteRows,
		"notes":     noteRows,
		"stats": gin.H{
			"completed":     len(progressRows),
			"favorites":     len(favoriteRows),
			"notes":         len(noteRows),
			"quiz_total":    quizTotal,
			"quiz_correct":  quizCorrect,
			"wrong_count":   wrongCount,
		},
	})
}

func truncateRunes(s string, n int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= n {
		return string(runes)
	}
	return string(runes[:n]) + "..."
}
