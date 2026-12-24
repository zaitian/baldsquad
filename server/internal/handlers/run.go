package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/runner"
)

// RunLanguages lists every supported language together with runtime availability.
func (h *Handler) RunLanguages(c *gin.Context) {
	available := h.Runner.Available()
	items := make([]gin.H, 0, len(runner.SupportedLanguages))
	for _, lang := range runner.SupportedLanguages {
		items = append(items, gin.H{"id": lang.ID, "name": lang.Name, "available": available[lang.ID]})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "runner": h.Runner.Name()})
}

// RunCode queues a code run request, executes it through the configured runner
// and stores the result for statistics.
func (h *Handler) RunCode(c *gin.Context) {
	var req struct {
		Language  string `json:"language"`
		Code      string `json:"code"`
		VisitorID string `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	language := runner.NormalizeLanguage(req.Language)
	if !runner.IsSupportedLanguage(language) {
		badRequest(c, runner.ErrUnsupportedLanguage.Error())
		return
	}
	code := req.Code
	if strings.TrimSpace(code) == "" {
		badRequest(c, "请输入要运行的代码")
		return
	}
	if len(code) > 20000 {
		badRequest(c, "代码长度不能超过 20000 字符")
		return
	}

	res, err := h.RunQueue.Submit(c.Request.Context(), runner.Request{
		Language: language,
		Code:     code,
		Timeout:  h.Cfg.RunTimeout,
	})
	if err != nil {
		switch {
		case errors.Is(err, runner.ErrBusy), errors.Is(err, runner.ErrQueueTimeout):
			fail(c, http.StatusTooManyRequests, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			fail(c, http.StatusRequestTimeout, "运行已取消或超时")
		default:
			badRequest(c, err.Error())
		}
		return
	}

	record := models.RunRecord{
		Language:   language,
		Runner:     h.Runner.Name(),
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
