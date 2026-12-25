package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

const (
	commentsPerMinuteLimit = 6
	maxCommentTreeNodes    = 500
)

func commentRow(c *models.Comment) gin.H {
	return gin.H{
		"id":                c.ID,
		"content":           c.Content,
		"parent_id":         c.ParentID,
		"reply_to_user_id":  c.ReplyToUserID,
		"reply_to_username": c.ReplyToUsername,
		"status":            c.Status,
		"created_at":        c.CreatedAt,
		"user":              publicUser(c.User),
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

// collectCommentSubtreeIDs returns the comment id and all of its descendants.
func collectCommentSubtreeIDs(db *gorm.DB, rootID uint) []uint {
	ids := []uint{rootID}
	frontier := []uint{rootID}
	for len(frontier) > 0 && len(ids) < maxCommentTreeNodes {
		var children []uint
		if err := db.Model(&models.Comment{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			break
		}
		if len(children) == 0 {
			break
		}
		ids = append(ids, children...)
		frontier = children
	}
	return ids
}

func (h *Handler) deleteComments(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	if err := h.DB.Where("id IN ?", ids).Delete(&models.Comment{}).Error; err != nil {
		return err
	}
	// Notifications pointing at removed comments would lead to a missing anchor.
	h.DB.Where("comment_id IN ?", ids).Delete(&models.Notification{})
	return nil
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
	content, msg := validatePlainText(req.Content, "评论内容", 1000, false)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	if word := h.sensitive.Match(content); word != "" {
		badRequest(c, "评论内容包含敏感词「"+word+"」，请修改后再发表")
		return
	}

	// Frequency limit: at most commentsPerMinuteLimit comments per user per minute.
	var recentCount int64
	h.DB.Model(&models.Comment{}).
		Where("user_id = ? AND created_at >= ?", user.ID, time.Now().Add(-time.Minute)).
		Count(&recentCount)
	if recentCount >= commentsPerMinuteLimit {
		fail(c, http.StatusTooManyRequests, "评论过于频繁，请稍后再试")
		return
	}

	comment := models.Comment{
		UserID:    user.ID,
		ChapterID: chapter.ID,
		ParentID:  req.ParentID,
		Content:   content,
		Status:    "visible",
	}
	if req.ParentID != nil {
		var parent models.Comment
		if err := h.DB.Preload("User").Where("id = ? AND chapter_id = ?", *req.ParentID, chapter.ID).First(&parent).Error; err != nil || parent.Status != "visible" {
			badRequest(c, "回复的评论不存在")
			return
		}
		parentUserID := parent.UserID
		comment.ReplyToUserID = &parentUserID
		comment.ReplyToUsername = parent.User.Username
	}
	if err := h.DB.Create(&comment).Error; err != nil {
		fail(c, http.StatusInternalServerError, "发表评论失败")
		return
	}
	comment.User = *user
	h.notifyCommentCreated(user, &chapter, &comment)
	h.emitWebhook("comment.created", gin.H{
		"comment_id": comment.ID,
		"chapter_id": chapter.ID,
		"content":    truncateRunes(comment.Content, 120),
		"user":       gin.H{"id": user.ID, "username": user.Username},
		"link":       h.commentLink(chapter.ID, comment.ID),
	})
	if comment.ParentID != nil {
		var replyToID uint
		if comment.ReplyToUserID != nil {
			replyToID = *comment.ReplyToUserID
		}
		h.emitWebhook("comment.replied", gin.H{
			"comment_id": comment.ID,
			"parent_id":  *comment.ParentID,
			"chapter_id": chapter.ID,
			"content":    truncateRunes(comment.Content, 120),
			"user":       gin.H{"id": user.ID, "username": user.Username},
			"reply_to":   gin.H{"id": replyToID, "username": comment.ReplyToUsername},
			"link":       h.commentLink(chapter.ID, comment.ID),
		})
	}

	c.JSON(http.StatusCreated, gin.H{"comment": commentRow(&comment)})
}

// notifyCommentCreated sends reply / @mention notifications for a new comment.
func (h *Handler) notifyCommentCreated(user *models.User, chapter *models.Chapter, comment *models.Comment) {
	excerpt := truncateRunes(comment.Content, 60)
	link := h.commentLink(chapter.ID, comment.ID)
	actorID := user.ID
	chapterID := chapter.ID
	courseID := chapter.CourseID
	commentID := comment.ID
	notified := map[uint]bool{}

	if comment.ReplyToUserID != nil && *comment.ReplyToUserID != user.ID {
		recipient := *comment.ReplyToUserID
		notified[recipient] = true
		h.createNotification(notificationInput{
			UserID:    recipient,
			Type:      notificationTypeReply,
			ActorID:   &actorID,
			ActorName: user.Username,
			CommentID: &commentID,
			ChapterID: &chapterID,
			CourseID:  &courseID,
			Title:     "收到新回复",
			Content:   user.Username + " 回复了你的评论：" + excerpt,
			Link:      link,
		})
	}

	names := extractMentions(comment.Content)
	if len(names) == 0 {
		return
	}
	var mentioned []models.User
	h.DB.Where("username IN ? AND status = ? AND id <> ?", names, "active", user.ID).Limit(5).Find(&mentioned)
	for _, target := range mentioned {
		if notified[target.ID] {
			continue
		}
		notified[target.ID] = true
		h.createNotification(notificationInput{
			UserID:    target.ID,
			Type:      notificationTypeMention,
			ActorID:   &actorID,
			ActorName: user.Username,
			CommentID: &commentID,
			ChapterID: &chapterID,
			CourseID:  &courseID,
			Title:     "有人提到了你",
			Content:   user.Username + " 在评论中提到了你：" + excerpt,
			Link:      link,
		})
	}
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
	ids := collectCommentSubtreeIDs(h.DB, comment.ID)
	if err := h.deleteComments(ids); err != nil {
		fail(c, http.StatusInternalServerError, "删除评论失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true, "deleted_count": len(ids)})
}

// commentExcerpt returns a trimmed preview used in admin audit notifications.
func commentExcerpt(content string) string {
	return truncateRunes(strings.TrimSpace(content), 60)
}
