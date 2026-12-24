package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

func deleteCourse(db *gorm.DB, course models.Course) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var chapterIDs []uint
		tx.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Pluck("id", &chapterIDs)
		if len(chapterIDs) > 0 {
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.Quiz{}).Error; err != nil {
				return err
			}
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.ChapterVersion{}).Error; err != nil {
				return err
			}
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.Progress{}).Error; err != nil {
				return err
			}
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.Note{}).Error; err != nil {
				return err
			}
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.Comment{}).Error; err != nil {
				return err
			}
			if err := tx.Where("chapter_id IN ?", chapterIDs).Delete(&models.QuizAttempt{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("course_id = ?", course.ID).Delete(&models.Favorite{}).Error; err != nil {
			return err
		}
		if err := tx.Where("course_id = ?", course.ID).Delete(&models.Chapter{}).Error; err != nil {
			return err
		}
		return tx.Delete(&course).Error
	})
}

func deleteChapter(db *gorm.DB, chapter models.Chapter) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Quiz{}).Error; err != nil {
			return err
		}
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.ChapterVersion{}).Error; err != nil {
			return err
		}
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Progress{}).Error; err != nil {
			return err
		}
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Note{}).Error; err != nil {
			return err
		}
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&chapter).Error
	})
}

func (h *Handler) AdminBatchCourses(c *gin.Context) {
	var req struct {
		IDs    []uint `json:"ids"`
		Action string `json:"action"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		badRequest(c, "请选择要操作的课程")
		return
	}
	if len(req.IDs) > 100 {
		badRequest(c, "一次最多操作 100 门课程")
		return
	}
	affected := 0
	switch req.Action {
	case "publish", "draft":
		status := "published"
		if req.Action == "draft" {
			status = "draft"
		}
		res := h.DB.Model(&models.Course{}).Where("id IN ?", req.IDs).Update("status", status)
		if res.Error != nil {
			fail(c, http.StatusInternalServerError, "批量更新课程失败")
			return
		}
		affected = int(res.RowsAffected)
	case "delete":
		var courses []models.Course
		if err := h.DB.Where("id IN ?", req.IDs).Find(&courses).Error; err != nil {
			fail(c, http.StatusInternalServerError, "批量删除课程失败")
			return
		}
		for _, course := range courses {
			if err := deleteCourse(h.DB, course); err != nil {
				fail(c, http.StatusInternalServerError, "批量删除课程失败")
				return
			}
			affected++
		}
	default:
		badRequest(c, "不支持的批量操作")
		return
	}
	c.JSON(http.StatusOK, gin.H{"action": req.Action, "affected": affected})
}

func (h *Handler) AdminBatchChapters(c *gin.Context) {
	var req struct {
		IDs    []uint `json:"ids"`
		Action string `json:"action"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		badRequest(c, "请选择要操作的章节")
		return
	}
	if len(req.IDs) > 200 {
		badRequest(c, "一次最多操作 200 个章节")
		return
	}
	affected := 0
	switch req.Action {
	case "publish", "review", "draft":
		res := h.DB.Model(&models.Chapter{}).Where("id IN ?", req.IDs).Update("status", req.Action)
		if res.Error != nil {
			fail(c, http.StatusInternalServerError, "批量更新章节失败")
			return
		}
		affected = int(res.RowsAffected)
	case "delete":
		var chapters []models.Chapter
		if err := h.DB.Where("id IN ?", req.IDs).Find(&chapters).Error; err != nil {
			fail(c, http.StatusInternalServerError, "批量删除章节失败")
			return
		}
		for _, chapter := range chapters {
			if err := deleteChapter(h.DB, chapter); err != nil {
				fail(c, http.StatusInternalServerError, "批量删除章节失败")
				return
			}
			affected++
		}
	default:
		badRequest(c, "不支持的批量操作")
		return
	}
	c.JSON(http.StatusOK, gin.H{"action": req.Action, "affected": affected})
}
