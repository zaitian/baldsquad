package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/runner"
)

var languageNames = []struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}{
	{"javascript", "JavaScript"},
	{"python", "Python"},
	{"go", "Go"},
}

func (h *Handler) RunLanguages(c *gin.Context) {
	available := runner.Available()
	items := make([]gin.H, 0, len(languageNames))
	for _, lang := range languageNames {
		items = append(items, gin.H{"id": lang.ID, "name": lang.Name, "available": available[lang.ID]})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) RunCode(c *gin.Context) {
	var req struct {
		Language  string `json:"language"`
		Code      string `json:"code"`
		VisitorID string `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	language := strings.ToLower(strings.TrimSpace(req.Language))
	code := req.Code
	if strings.TrimSpace(code) == "" {
		badRequest(c, "请输入要运行的代码")
		return
	}
	if len(code) > 20000 {
		badRequest(c, "代码长度不能超过 20000 字符")
		return
	}
	select {
	case h.runSem <- struct{}{}:
		defer func() { <-h.runSem }()
	default:
		fail(c, http.StatusTooManyRequests, "当前运行请求较多，请稍后再试")
		return
	}
	res, err := runner.Run(c.Request.Context(), language, code, h.Cfg.RunTimeout)
	if err != nil {
		badRequest(c, err.Error())
		return
	}
	record := models.RunRecord{
		Language:   language,
		Code:       code,
		Stdout:     res.Stdout,
		Stderr:     res.Stderr,
		Status:     res.Status,
		DurationMS: res.DurationMS,
	}
	if user := currentUser(c); user != nil {
		uid := user.ID
		record.UserID = &uid
	}
	_ = h.DB.Create(&record).Error
	h.recordEvent(c, eventRunCode, 0, res.DurationMS, language, req.VisitorID)
	c.JSON(http.StatusOK, res)
}
