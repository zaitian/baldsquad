package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

func commentRow(c *models.Comment) gin.H {
	return gin.H{
		"id":         c.ID,
		"content":    c.Content,
		"parent_id":  c.ParentID,
		"status":     c.Status,
		"created_at": c.CreatedAt,
		"user":       publicUser(c.User),
	}
}

func (h *Handler) commentRows(chapterID uint, includeHidden bool) []gin.H {
	query := h.DB.Preload("User").Where("chapter_id = ?", chapterID)
	if !includeHidden {
		query = query.Where("status = ?", "visible")
	}
	var comments []models.Comment
	query.Order("created_at asc, id asc").Find(&comments)
	rows := make([]gin.H, 0, len(comments))
	for i := range comments {
		rows = append(rows, commentRow(&comments[i]))
	}
	return rows
}

func (h *Handler) ListComments(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": h.commentRows(uint(chapterID), false)})
}

func (h *Handler) CreateComment(c *gin.Context) {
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
		Content  string `json:"content"`
		ParentID *uint  `json:"parent_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		badRequest(c, "评论内容不能为空")
		return
	}
	if len([]rune(content)) > 1000 {
		badRequest(c, "评论内容不能超过 1000 字")
		return
	}
	if req.ParentID != nil {
		var parent models.Comment
		if err := h.DB.Where("id = ? AND chapter_id = ?", *req.ParentID, chapter.ID).First(&parent).Error; err != nil {
			badRequest(c, "回复的评论不存在")
			return
		}
	}
	comment := models.Comment{
		UserID:    user.ID,
		ChapterID: chapter.ID,
		ParentID:  req.ParentID,
		Content:   content,
		Status:    "visible",
	}
	if err := h.DB.Create(&comment).Error; err != nil {
		fail(c, http.StatusInternalServerError, "发表评论失败")
		return
	}
	comment.User = *user
	c.JSON(http.StatusCreated, gin.H{"comment": commentRow(&comment)})
}

func (h *Handler) DeleteComment(c *gin.Context) {
	user := currentUser(c)
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "评论 ID 不正确")
		return
	}
	var comment models.Comment
	if err := h.DB.First(&comment, commentID).Error; err != nil {
		fail(c, http.StatusNotFound, "评论不存在")
		return
	}
	if comment.UserID != user.ID && user.Role != "admin" {
		fail(c, http.StatusForbidden, "无权删除该评论")
		return
	}
	if err := h.DB.Where("id = ? OR parent_id = ?", comment.ID, comment.ID).Delete(&models.Comment{}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "删除评论失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
