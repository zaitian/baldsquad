package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/middleware"
)

type apiScopeDoc struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Default     bool   `json:"default"`
}

type webhookEventDoc struct {
	Event       string `json:"event"`
	Description string `json:"description"`
}

var apiScopeDocs = []apiScopeDoc{
	{middleware.ScopeRead, "读取公开内容与个人数据（GET / HEAD 请求）", true},
	{middleware.ScopeLearningWrite, "写入学习行为：学习进度、收藏、笔记、测验提交、站内通知与头像", false},
	{middleware.ScopeCommentWrite, "发表与删除评论", false},
	{middleware.ScopeRunWrite, "在线运行代码（POST /api/run）", false},
	{middleware.ScopeManage, "访问管理后台接口（/api/admin/**），实际权限仍受账号角色限制", false},
}

var webhookEventDocs = []webhookEventDoc{
	{"user.registered", "新用户注册成功"},
	{"comment.created", "发表评论（含回复）"},
	{"comment.replied", "回复他人评论"},
	{"chapter.published", "章节发布（审核通过或管理员直接发布）"},
	{"chapter.completed", "用户完成章节学习"},
	{"course.completed", "用户完成课程全部已发布章节"},
	{"quiz.submitted", "登录用户提交随堂测验"},
}

// PublicDocs exposes API scope and webhook metadata so the developer docs page
// and the admin UI stay in sync with the backend configuration.
func (h *Handler) PublicDocs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"scopes":         apiScopeDocs,
		"webhook_events": webhookEventDocs,
		"webhook_retry": gin.H{
			"max_attempts":       h.webhookMaxAttempts(),
			"retry_base_seconds": int(h.webhookRetryBase().Seconds()),
			"retry_max_seconds":  int(h.webhookRetryMax().Seconds()),
			"timeout_seconds":    int(h.webhookTimeout().Seconds()),
		},
	})
}
