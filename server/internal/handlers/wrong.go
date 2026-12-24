package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

// recordWrongQuestions maintains the wrong-question book after a quiz submission:
// wrong answers are collected, correct answers remove the question from the book.
func recordWrongQuestions(db *gorm.DB, userID uint, quiz models.Quiz, correct bool) {
	if correct {
		db.Where("user_id = ? AND quiz_id = ?", userID, quiz.ID).Delete(&models.WrongQuestion{})
		return
	}
	var existing models.WrongQuestion
	err := db.Where("user_id = ? AND quiz_id = ?", userID, quiz.ID).First(&existing).Error
	if isNotFound(err) {
		db.Create(&models.WrongQuestion{UserID: userID, QuizID: quiz.ID, WrongCount: 1})
	} else if err == nil {
		db.Model(&existing).Updates(map[string]any{
			"wrong_count": existing.WrongCount + 1,
			"updated_at":  time.Now(),
		})
	}
}

func (h *Handler) ListWrongQuestions(c *gin.Context) {
	user := currentUser(c)
	var rows []models.WrongQuestion
	h.DB.Where("user_id = ?", user.ID).Order("updated_at desc, id desc").Find(&rows)
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		var quiz models.Quiz
		if err := h.DB.First(&quiz, row.QuizID).Error; err != nil {
			continue
		}
		item := gin.H{
			"id":          row.ID,
			"quiz_id":     quiz.ID,
			"question":    quiz.Question,
			"options":     quizOptions(quiz),
			"wrong_count": row.WrongCount,
			"updated_at":  row.UpdatedAt,
		}
		var chapter models.Chapter
		if err := h.DB.First(&chapter, quiz.ChapterID).Error; err == nil {
			item["chapter_id"] = chapter.ID
			item["chapter_title"] = chapter.Title
			item["chapter_slug"] = chapter.Slug
			var course models.Course
			if err := h.DB.First(&course, chapter.CourseID).Error; err == nil {
				item["course_id"] = course.ID
				item["course_title"] = course.Title
				item["course_slug"] = course.Slug
			}
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) DeleteWrongQuestion(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "错题 ID 不正确")
		return
	}
	res := h.DB.Where("id = ? AND user_id = ?", id, user.ID).Delete(&models.WrongQuestion{})
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, "移除错题失败")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "错题不存在")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
