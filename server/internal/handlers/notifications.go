package handlers

import (
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

const (
	notificationTypeReply   = "reply"
	notificationTypeMention = "mention"
	notificationTypeAudit   = "audit"
)

var mentionPattern = regexp.MustCompile(`@([\p{L}\p{N}_-]{2,32})`)

type notificationInput struct {
	UserID    uint
	Type      string
	ActorID   *uint
	ActorName string
	CommentID *uint
	ChapterID *uint
	CourseID  *uint
	Title     string
	Content   string
	Link      string
}

func (h *Handler) createNotification(in notificationInput) {
	if in.UserID == 0 {
		return
	}
	n := models.Notification{
		UserID:    in.UserID,
		Type:      in.Type,
		ActorID:   in.ActorID,
		ActorName: in.ActorName,
		CommentID: in.CommentID,
		ChapterID: in.ChapterID,
		CourseID:  in.CourseID,
		Title:     in.Title,
		Content:   in.Content,
		Link:      in.Link,
	}
	if err := h.DB.Create(&n).Error; err != nil {
		slog.Warn("创建站内通知失败", "type", in.Type, "user_id", in.UserID, "error", err)
	}
}

// commentLink builds the frontend link to the chapter page and anchors the comment.
func (h *Handler) commentLink(chapterID, commentID uint) string {
	var chapter models.Chapter
	if err := h.DB.Select("id", "course_id", "slug").First(&chapter, chapterID).Error; err != nil {
		return ""
	}
	var course models.Course
	if err := h.DB.Select("id", "slug").First(&course, chapter.CourseID).Error; err != nil {
		return ""
	}
	return "/learn/" + course.Slug + "/" + chapter.Slug + "#comment-" + strconv.FormatUint(uint64(commentID), 10)
}

func extractMentions(content string) []string {
	matches := mentionPattern.FindAllStringSubmatch(content, -1)
	seen := map[string]bool{}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		name := strings.Trim(m[1], "_-")
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

func notificationRow(n *models.Notification) gin.H {
	return gin.H{
		"id":         n.ID,
		"type":       n.Type,
		"actor_id":   n.ActorID,
		"actor_name": n.ActorName,
		"comment_id": n.CommentID,
		"chapter_id": n.ChapterID,
		"course_id":  n.CourseID,
		"title":      n.Title,
		"content":    n.Content,
		"link":       n.Link,
		"read":       n.ReadAt != nil,
		"read_at":    n.ReadAt,
		"created_at": n.CreatedAt,
	}
}

func (h *Handler) unreadNotificationCount(userID uint) int64 {
	var count int64
	h.DB.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&count)
	return count
}

// ListNotifications returns the current user's in-site notifications.
func (h *Handler) ListNotifications(c *gin.Context) {
	user := currentUser(c)
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.Notification{}).Where("user_id = ?", user.ID)
	if c.Query("unread") == "1" || c.Query("unread") == "true" {
		query = query.Where("read_at IS NULL")
	}
	var total int64
	query.Count(&total)
	var items []models.Notification
	query.Order("created_at desc, id desc").Offset(offset).Limit(pageSize).Find(&items)
	rows := make([]gin.H, 0, len(items))
	for i := range items {
		rows = append(rows, notificationRow(&items[i]))
	}
	c.JSON(http.StatusOK, gin.H{
		"items":        rows,
		"total":        total,
		"page":         page,
		"page_size":    pageSize,
		"unread_count": h.unreadNotificationCount(user.ID),
	})
}

// UnreadNotificationCount returns the number of unread notifications for the current user.
func (h *Handler) UnreadNotificationCount(c *gin.Context) {
	user := currentUser(c)
	c.JSON(http.StatusOK, gin.H{"count": h.unreadNotificationCount(user.ID)})
}

// ReadNotification marks a single notification as read.
func (h *Handler) ReadNotification(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "消息 ID 不正确")
		return
	}
	var notification models.Notification
	if err := h.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&notification).Error; err != nil {
		fail(c, http.StatusNotFound, "消息不存在")
		return
	}
	if notification.ReadAt == nil {
		now := time.Now()
		if err := h.DB.Model(&notification).Update("read_at", now).Error; err != nil {
			fail(c, http.StatusInternalServerError, "更新消息状态失败")
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"read": true, "unread_count": h.unreadNotificationCount(user.ID)})
}

// ReadAllNotifications marks all notifications of the current user as read.
func (h *Handler) ReadAllNotifications(c *gin.Context) {
	user := currentUser(c)
	now := time.Now()
	res := h.DB.Model(&models.Notification{}).
		Where("user_id = ? AND read_at IS NULL", user.ID).
		Update("read_at", now)
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, "更新消息状态失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": res.RowsAffected, "unread_count": 0})
}

// DeleteNotification removes one of the current user's notifications.
func (h *Handler) DeleteNotification(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "消息 ID 不正确")
		return
	}
	res := h.DB.Where("id = ? AND user_id = ?", id, user.ID).Delete(&models.Notification{})
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, "删除消息失败")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "消息不存在")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true, "unread_count": h.unreadNotificationCount(user.ID)})
}
