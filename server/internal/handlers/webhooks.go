package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

var allowedWebhookEvents = []string{"comment.created", "chapter.published", "user.registered"}

func isAllowedWebhookEvent(event string) bool {
	for _, allowed := range allowedWebhookEvents {
		if allowed == event {
			return true
		}
	}
	return false
}

func validWebhookURL(raw string) bool {
	if len(raw) == 0 || len(raw) > 500 {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func webhookRow(w *models.Webhook) gin.H {
	events := make([]string, 0, 3)
	for _, event := range splitTags(w.Events) {
		events = append(events, event)
	}
	return gin.H{
		"id":               w.ID,
		"url":              w.URL,
		"secret":           w.Secret,
		"events":           events,
		"active":           w.Active,
		"last_status":      w.LastStatus,
		"last_delivery_at": w.LastDeliveryAt,
		"created_at":       w.CreatedAt,
	}
}

type webhookRequest struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Secret string   `json:"secret"`
	Active *bool    `json:"active"`
}

func normalizeWebhookReq(req *webhookRequest) (events string, msg string) {
	req.URL = strings.TrimSpace(req.URL)
	if !validWebhookURL(req.URL) {
		return "", "Webhook 地址必须是有效的 http(s) URL"
	}
	seen := map[string]bool{}
	list := make([]string, 0, len(req.Events))
	for _, event := range req.Events {
		event = strings.TrimSpace(event)
		if event == "" || seen[event] {
			continue
		}
		if !isAllowedWebhookEvent(event) {
			return "", "不支持的订阅事件：" + event
		}
		seen[event] = true
		list = append(list, event)
	}
	if len(list) == 0 {
		return "", "请至少选择一个订阅事件"
	}
	if strings.TrimSpace(req.Secret) != "" {
		secret, errMsg := validatePlainText(req.Secret, "签名密钥", 128, false)
		if errMsg != "" {
			return "", errMsg
		}
		req.Secret = secret
	}
	return strings.Join(list, ","), ""
}

func (h *Handler) AdminListWebhooks(c *gin.Context) {
	var hooks []models.Webhook
	h.DB.Order("id desc").Find(&hooks)
	items := make([]gin.H, 0, len(hooks))
	for i := range hooks {
		items = append(items, webhookRow(&hooks[i]))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "events": allowedWebhookEvents})
}

func (h *Handler) AdminCreateWebhook(c *gin.Context) {
	var req webhookRequest
	if !bindJSON(c, &req) {
		return
	}
	events, msg := normalizeWebhookReq(&req)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	secret := strings.TrimSpace(req.Secret)
	if secret == "" {
		secret = randomHex(16)
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	hook := models.Webhook{URL: req.URL, Secret: secret, Events: events, Active: active}
	if err := h.DB.Create(&hook).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建 Webhook 失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"webhook": webhookRow(&hook)})
}

func (h *Handler) AdminUpdateWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "Webhook ID 不正确")
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, id).Error; err != nil {
		fail(c, http.StatusNotFound, "Webhook 不存在")
		return
	}
	var req webhookRequest
	if !bindJSON(c, &req) {
		return
	}
	events, msg := normalizeWebhookReq(&req)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	updates := map[string]any{"url": req.URL, "events": events}
	if strings.TrimSpace(req.Secret) != "" {
		updates["secret"] = req.Secret
	}
	if req.Active != nil {
		updates["active"] = *req.Active
	}
	if err := h.DB.Model(&hook).Updates(updates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新 Webhook 失败")
		return
	}
	_ = h.DB.First(&hook, hook.ID).Error
	c.JSON(http.StatusOK, gin.H{"webhook": webhookRow(&hook)})
}

func (h *Handler) AdminDeleteWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "Webhook ID 不正确")
		return
	}
	res := h.DB.Delete(&models.Webhook{}, id)
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, "删除 Webhook 失败")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "Webhook 不存在")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (h *Handler) AdminTestWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "Webhook ID 不正确")
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, id).Error; err != nil {
		fail(c, http.StatusNotFound, "Webhook 不存在")
		return
	}
	body, _ := json.Marshal(gin.H{
		"event":     "test",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      gin.H{"message": "这是一条来自 BaldSquad 的测试通知"},
	})
	status := h.deliverWebhook(hook, "test", body)
	c.JSON(http.StatusOK, gin.H{"status": status, "delivered": status >= 200 && status < 300})
}

func signWebhook(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (h *Handler) deliverWebhook(hook models.Webhook, event string, body []byte) int {
	req, err := http.NewRequest(http.MethodPost, hook.URL, bytes.NewReader(body))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "BaldSquad-Webhook/1.0")
	req.Header.Set("X-BaldSquad-Event", event)
	req.Header.Set("X-BaldSquad-Signature", signWebhook(hook.Secret, body))
	client := &http.Client{Timeout: 5 * time.Second}
	status := 0
	resp, err := client.Do(req)
	if err != nil {
		slog.Warn("webhook 发送失败", "event", event, "url", hook.URL, "error", err)
	} else {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		status = resp.StatusCode
	}
	now := time.Now()
	if err := h.DB.Model(&models.Webhook{}).Where("id = ?", hook.ID).
		Updates(map[string]any{"last_status": status, "last_delivery_at": now}).Error; err != nil {
		slog.Warn("记录 webhook 投递结果失败", "webhook_id", hook.ID, "error", err)
	}
	return status
}

// emitWebhook asynchronously posts an event payload to every subscribed active webhook.
func (h *Handler) emitWebhook(event string, payload gin.H) {
	body, err := json.Marshal(gin.H{
		"event":     event,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      payload,
	})
	if err != nil {
		return
	}
	var hooks []models.Webhook
	if err := h.DB.Where("active = ?", true).Find(&hooks).Error; err != nil {
		return
	}
	for _, hook := range hooks {
		subscribed := false
		for _, subscribedEvent := range splitTags(hook.Events) {
			if subscribedEvent == event {
				subscribed = true
				break
			}
		}
		if !subscribed {
			continue
		}
		hookCopy := hook
		go h.deliverWebhook(hookCopy, event, body)
	}
}
