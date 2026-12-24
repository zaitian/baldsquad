package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/middleware"
	"baldsquad/server/internal/models"
)

func isAdminUser(user *models.User) bool {
	return user != nil && user.Role == "admin"
}

// canAccessCourse reports whether the user may manage the given course.
// Admins can manage every course; teachers/assistants only their own courses.
func canAccessCourse(user *models.User, course *models.Course) bool {
	if user == nil || course == nil {
		return false
	}
	if user.Role == "admin" {
		return true
	}
	return middleware.IsStaffRole(user.Role) && course.OwnerID != nil && *course.OwnerID == user.ID
}

func (h *Handler) requireCourseAccess(c *gin.Context, course *models.Course) bool {
	if canAccessCourse(currentUser(c), course) {
		return true
	}
	fail(c, http.StatusForbidden, "无权管理该课程")
	return false
}

// requireChapterAccess loads the chapter's course and checks content permission.
func (h *Handler) requireChapterAccess(c *gin.Context, chapter *models.Chapter) (*models.Course, bool) {
	var course models.Course
	if err := h.DB.First(&course, chapter.CourseID).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return nil, false
	}
	if !h.requireCourseAccess(c, &course) {
		return nil, false
	}
	return &course, true
}

// resolveOwnerID validates an optional course owner assignment.
func (h *Handler) resolveOwnerID(raw *uint) (*uint, string) {
	if raw == nil || *raw == 0 {
		return nil, ""
	}
	var user models.User
	if err := h.DB.First(&user, *raw).Error; err != nil {
		return nil, "归属教师不存在"
	}
	if !middleware.IsStaffRole(user.Role) || user.Status != "active" {
		return nil, "归属教师必须是启用状态的教师、助教或管理员"
	}
	id := user.ID
	return &id, ""
}

// AdminListTeachers lists staff accounts that can own courses.
func (h *Handler) AdminListTeachers(c *gin.Context) {
	var users []models.User
	h.DB.Select("id", "username", "role").Where("role IN ? AND status = ?", []string{"teacher", "assistant", "admin"}, "active").
		Order("id asc").Find(&users)
	items := make([]gin.H, 0, len(users))
	for _, u := range users {
		items = append(items, gin.H{"id": u.ID, "username": u.Username, "role": u.Role})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// AdminReviewChapters lists chapters awaiting admin review (status=review).
func (h *Handler) AdminReviewChapters(c *gin.Context) {
	var chapters []models.Chapter
	h.DB.Where("status = ?", "review").Order("updated_at desc, id desc").Find(&chapters)
	items := make([]gin.H, 0, len(chapters))
	for _, ch := range chapters {
		var course models.Course
		_ = h.DB.Preload("Owner").First(&course, ch.CourseID).Error
		var quizCount int64
		h.DB.Model(&models.Quiz{}).Where("chapter_id = ?", ch.ID).Count(&quizCount)
		ownerID := any(nil)
		ownerName := ""
		if course.OwnerID != nil {
			ownerID = *course.OwnerID
		}
		if course.Owner != nil {
			ownerName = course.Owner.Username
		}
		items = append(items, gin.H{
			"id":            ch.ID,
			"title":         ch.Title,
			"slug":          ch.Slug,
			"summary":       ch.Summary,
			"status":        ch.Status,
			"course_id":     course.ID,
			"course_title":  course.Title,
			"course_slug":   course.Slug,
			"owner_id":      ownerID,
			"owner_name":    ownerName,
			"quiz_count":    quizCount,
			"review_note":   ch.ReviewNote,
			"reviewed_by":   ch.ReviewedBy,
			"reviewed_at":   ch.ReviewedAt,
			"updated_at":    ch.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": len(items)})
}

type reviewDecisionRequest struct {
	Note string `json:"note"`
}

// AdminApproveChapter publishes a chapter awaiting review.
func (h *Handler) AdminApproveChapter(c *gin.Context) {
	operator := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	var req reviewDecisionRequest
	if c.Request.ContentLength > 0 && !bindJSON(c, &req) {
		return
	}
	note, msg := validatePlainText(req.Note, "审核说明", 200, true)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	now := time.Now()
	operatorName := ""
	var operatorID *uint
	if operator != nil {
		operatorName = operator.Username
		operatorID = &operator.ID
	}
	if err := h.DB.Model(&chapter).Updates(map[string]any{
		"status":      "published",
		"review_note": note,
		"reviewed_by": operatorName,
		"reviewed_at": now,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "审核通过失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, operator, "审核通过"); err != nil {
		slog.Warn("记录审核通过版本失败", "chapter_id", chapter.ID, "error", err)
	}
	h.emitWebhook("chapter.published", gin.H{
		"chapter_id": chapter.ID,
		"title":      chapter.Title,
		"slug":       chapter.Slug,
		"course_id":  chapter.CourseID,
		"operator":   gin.H{"id": operatorID, "username": operatorName},
	})
	c.JSON(http.StatusOK, gin.H{"chapter": gin.H{"id": chapter.ID, "status": "published", "review_note": note, "reviewed_by": operatorName, "reviewed_at": now}})
}

// AdminRejectChapter returns a chapter awaiting review back to draft with a note.
func (h *Handler) AdminRejectChapter(c *gin.Context) {
	operator := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	var req reviewDecisionRequest
	if c.Request.ContentLength > 0 && !bindJSON(c, &req) {
		return
	}
	if strings.TrimSpace(req.Note) == "" {
		req.Note = "请根据审核意见修改后重新提交"
	}
	note, msg := validatePlainText(req.Note, "审核意见", 200, false)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	now := time.Now()
	operatorName := ""
	if operator != nil {
		operatorName = operator.Username
	}
	if err := h.DB.Model(&chapter).Updates(map[string]any{
		"status":      "draft",
		"review_note": note,
		"reviewed_by": operatorName,
		"reviewed_at": now,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "退回审核失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, operator, "审核退回"); err != nil {
		slog.Warn("记录审核退回版本失败", "chapter_id", chapter.ID, "error", err)
	}
	c.JSON(http.StatusOK, gin.H{"chapter": gin.H{"id": chapter.ID, "status": "draft", "review_note": note, "reviewed_by": operatorName, "reviewed_at": now}})
}
