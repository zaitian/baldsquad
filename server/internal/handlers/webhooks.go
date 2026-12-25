package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

func isAllowedWebhookEvent(event string) bool {
	for _, e := range webhookEventDocs {
		if e.Event == event {
			return true
		}
	}
	return false
}

func webhookRow(hook *models.Webhook) gin.H {
	return gin.H{
		"id":               hook.ID,
		"url":              hook.URL,
		"secret":           hook.Secret,
		"events":           splitTags(hook.Events),
		"active":           hook.Active,
		"last_status":      hook.LastStatus,
		"last_delivery_at": hook.LastDeliveryAt,
		"created_at":       hook.CreatedAt,
	}
}

func webhookDeliveryRow(delivery *models.WebhookDelivery) gin.H {
	return gin.H{
		"id":              delivery.ID,
		"webhook_id":      delivery.WebhookID,
		"event":           delivery.Event,
		"url":             delivery.URL,
		"status":          delivery.Status,
		"attempts":        delivery.Attempts,
		"max_attempts":    delivery.MaxAttempts,
		"response_status": delivery.ResponseStatus,
		"error":           delivery.Error,
		"duration_ms":     delivery.DurationMS,
		"next_retry_at":   delivery.NextRetryAt,
		"delivered_at":    delivery.DeliveredAt,
		"created_at":      delivery.CreatedAt,
		"payload_preview": truncateRunes(delivery.Payload, 150),
	}
}

func (h *Handler) webhookMaxAttempts() int {
	if h.Cfg != nil && h.Cfg.WebhookMaxAttempts > 0 {
		return h.Cfg.WebhookMaxAttempts
	}
	return 5
}

func (h *Handler) webhookRetryBase() time.Duration {
	if h.Cfg != nil && h.Cfg.WebhookRetryBase > 0 {
		return h.Cfg.WebhookRetryBase
	}
	return 30 * time.Second
}

func (h *Handler) webhookRetryMax() time.Duration {
	if h.Cfg != nil && h.Cfg.WebhookRetryMax > 0 {
		return h.Cfg.WebhookRetryMax
	}
	return 30 * time.Minute
}

func (h *Handler) webhookTimeout() time.Duration {
	if h.Cfg != nil && h.Cfg.WebhookTimeout > 0 {
		return h.Cfg.WebhookTimeout
	}
	return 5 * time.Second
}

func (h *Handler) webhookPollInterval() time.Duration {
	if h.Cfg != nil && h.Cfg.WebhookPollInterval > 0 {
		return h.Cfg.WebhookPollInterval
	}
	return 5 * time.Second
}

// webhookBackoff returns the delay before the next attempt after the given attempt count,
// using exponential backoff capped at webhookRetryMax.
func (h *Handler) webhookBackoff(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := h.webhookRetryBase()
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= h.webhookRetryMax() {
			return h.webhookRetryMax()
		}
	}
	if max := h.webhookRetryMax(); delay > max {
		return max
	}
	return delay
}

func validWebhookURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func normalizeWebhookEvents(events []string) ([]string, bool) {
	seen := map[string]bool{}
	out := make([]string, 0, len(events))
	for _, e := range events {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if !isAllowedWebhookEvent(e) {
			return nil, false
		}
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	return out, true
}

func randomWebhookSecret() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf)
}

func signWebhook(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (h *Handler) AdminListWebhooks(c *gin.Context) {
	var hooks []models.Webhook
	if err := h.DB.Order("id desc").Find(&hooks).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询 Webhook 失败")
		return
	}
	items := make([]gin.H, 0, len(hooks))
	for i := range hooks {
		row := webhookRow(&hooks[i])
		var pending int64
		h.DB.Model(&models.WebhookDelivery{}).
			Where("webhook_id = ? AND status = ?", hooks[i].ID, "pending").
			Count(&pending)
		row["pending_deliveries"] = pending
		items = append(items, row)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminCreateWebhook(c *gin.Context) {
	var req struct {
		URL    string   `json:"url"`
		Secret string   `json:"secret"`
		Events []string `json:"events"`
		Active *bool    `json:"active"`
	}
	if !bindJSON(c, &req) {
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if !validWebhookURL(req.URL) {
		badRequest(c, "Webhook 地址必须是合法的 http/https URL")
		return
	}
	events, ok := normalizeWebhookEvents(req.Events)
	if !ok {
		badRequest(c, "包含不支持的订阅事件")
		return
	}
	if len(events) == 0 {
		badRequest(c, "至少选择一个订阅事件")
		return
	}
	secret := strings.TrimSpace(req.Secret)
	if secret == "" {
		secret = randomWebhookSecret()
	}
	hook := models.Webhook{
		URL:    req.URL,
		Secret: secret,
		Events: strings.Join(events, ","),
		Active: true,
	}
	if req.Active != nil {
		hook.Active = *req.Active
	}
	if err := h.DB.Create(&hook).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建 Webhook 失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"webhook": webhookRow(&hook)})
}

func (h *Handler) AdminUpdateWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, "Webhook 不存在")
			return
		}
		fail(c, http.StatusInternalServerError, "查询 Webhook 失败")
		return
	}
	var req struct {
		URL    string   `json:"url"`
		Secret string   `json:"secret"`
		Events []string `json:"events"`
		Active *bool    `json:"active"`
	}
	if !bindJSON(c, &req) {
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if !validWebhookURL(req.URL) {
		badRequest(c, "Webhook 地址必须是合法的 http/https URL")
		return
	}
	events, ok := normalizeWebhookEvents(req.Events)
	if !ok {
		badRequest(c, "包含不支持的订阅事件")
		return
	}
	if len(events) == 0 {
		badRequest(c, "至少选择一个订阅事件")
		return
	}
	hook.URL = req.URL
	hook.Events = strings.Join(events, ",")
	if s := strings.TrimSpace(req.Secret); s != "" {
		hook.Secret = s
	}
	if req.Active != nil {
		hook.Active = *req.Active
	}
	if err := h.DB.Save(&hook).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新 Webhook 失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"webhook": webhookRow(&hook)})
}

func (h *Handler) AdminDeleteWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	if err := h.DB.Where("webhook_id = ?", uint(id)).Delete(&models.WebhookDelivery{}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "删除 Webhook 投递日志失败")
		return
	}
	if err := h.DB.Delete(&models.Webhook{}, uint(id)).Error; err != nil {
		fail(c, http.StatusInternalServerError, "删除 Webhook 失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminTestWebhook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, "Webhook 不存在")
			return
		}
		fail(c, http.StatusInternalServerError, "查询 Webhook 失败")
		return
	}
	body, err := json.Marshal(gin.H{
		"event":     "test",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      gin.H{"message": "这是一条测试消息"},
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "构造测试消息失败")
		return
	}
	now := time.Now()
	delivery := models.WebhookDelivery{
		WebhookID: hook.ID, Event: "test", URL: hook.URL, Payload: string(body),
		Status: "pending", MaxAttempts: 1, NextRetryAt: &now,
	}
	if err := h.DB.Create(&delivery).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建测试投递失败")
		return
	}
	h.attemptWebhookDelivery(delivery.ID)
	h.DB.First(&delivery, delivery.ID)
	c.JSON(http.StatusOK, gin.H{
		"status":   delivery.ResponseStatus,
		"delivered": delivery.Status == "success",
		"error":     delivery.Error,
		"delivery":  webhookDeliveryRow(&delivery),
	})
}

func (h *Handler) AdminListWebhookDeliveries(c *gin.Context) {
	webhookID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, uint(webhookID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, "Webhook 不存在")
			return
		}
		fail(c, http.StatusInternalServerError, "查询 Webhook 失败")
		return
	}
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.WebhookDelivery{}).Where("webhook_id = ?", uint(webhookID))
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		if status != "pending" && status != "success" && status != "failed" {
			badRequest(c, "投递状态不正确")
			return
		}
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询投递日志失败")
		return
	}
	var deliveries []models.WebhookDelivery
	if err := query.Order("id desc").Offset(offset).Limit(pageSize).Find(&deliveries).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询投递日志失败")
		return
	}
	items := make([]gin.H, 0, len(deliveries))
	for i := range deliveries {
		items = append(items, webhookDeliveryRow(&deliveries[i]))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) AdminRetryWebhookDelivery(c *gin.Context) {
	webhookID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	deliveryID, err := strconv.ParseUint(c.Param("did"), 10, 64)
	if err != nil {
		badRequest(c, "参数不正确")
		return
	}
	var delivery models.WebhookDelivery
	if err := h.DB.First(&delivery, uint(deliveryID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, http.StatusNotFound, "投递记录不存在")
			return
		}
		fail(c, http.StatusInternalServerError, "查询投递记录失败")
		return
	}
	if delivery.WebhookID != uint(webhookID) {
		fail(c, http.StatusNotFound, "投递记录不存在")
		return
	}
	if delivery.Status == "success" {
		badRequest(c, "该投递已成功送达，无需重试")
		return
	}
	now := time.Now()
	if err := h.DB.Model(&delivery).Updates(map[string]any{
		"status":          "pending",
		"attempts":        0,
		"response_status": 0,
		"error":           "",
		"delivered_at":    nil,
		"next_retry_at":   now,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "重置投递状态失败")
		return
	}
	h.attemptWebhookDelivery(delivery.ID)
	h.DB.First(&delivery, delivery.ID)
	c.JSON(http.StatusOK, gin.H{
		"delivery":  webhookDeliveryRow(&delivery),
		"delivered": delivery.Status == "success",
	})
}

// emitChapterPublished fires chapter.published when a chapter becomes publicly available.
func (h *Handler) emitChapterPublished(chapter *models.Chapter, operator *models.User) {
	var operatorID *uint
	username := ""
	if operator != nil {
		operatorID = &operator.ID
		username = operator.Username
	}
	h.emitWebhook("chapter.published", gin.H{
		"chapter_id": chapter.ID,
		"title":      chapter.Title,
		"slug":       chapter.Slug,
		"course_id":  chapter.CourseID,
		"operator":   gin.H{"id": operatorID, "username": username},
	})
}

// emitWebhook asynchronously delivers an event to every subscribed active webhook,
// persisting a delivery record (with retry support) for each subscription.
func (h *Handler) emitWebhook(event string, payload gin.H) {
	body, err := json.Marshal(gin.H{
		"event":     event,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      payload,
	})
	if err != nil {
		slog.Warn("序列化 webhook 消息失败", "event", event, "error", err)
		return
	}
	var hooks []models.Webhook
	if err := h.DB.Where("active = ?", true).Find(&hooks).Error; err != nil {
		slog.Warn("查询订阅 webhook 失败", "event", event, "error", err)
		return
	}
	now := time.Now()
	for i := range hooks {
		subscribed := false
		for _, e := range splitTags(hooks[i].Events) {
			if e == event {
				subscribed = true
				break
			}
		}
		if !subscribed {
			continue
		}
		h.dispatchWebhook(hooks[i], event, string(body), now)
	}
}

// dispatchWebhook stores a pending delivery record and attempts the first delivery asynchronously.
func (h *Handler) dispatchWebhook(hook models.Webhook, event, body string, now time.Time) {
	delivery := models.WebhookDelivery{
		WebhookID:   hook.ID,
		Event:       event,
		URL:         hook.URL,
		Payload:     body,
		Status:      "pending",
		MaxAttempts: h.webhookMaxAttempts(),
		NextRetryAt: &now,
	}
	if err := h.DB.Create(&delivery).Error; err != nil {
		slog.Warn("创建 webhook 投递记录失败", "webhook_id", hook.ID, "event", event, "error", err)
		return
	}
	id := delivery.ID
	go h.attemptWebhookDelivery(id)
}

// attemptWebhookDelivery performs a single delivery attempt and schedules a retry on failure.
func (h *Handler) attemptWebhookDelivery(deliveryID uint) {
	var delivery models.WebhookDelivery
	if err := h.DB.First(&delivery, deliveryID).Error; err != nil {
		return
	}
	var hook models.Webhook
	if err := h.DB.First(&hook, delivery.WebhookID).Error; err != nil {
		h.failWebhookDelivery(&delivery, "Webhook 不存在或已被删除")
		return
	}
	if !hook.Active {
		h.failWebhookDelivery(&delivery, "Webhook 已停用")
		return
	}
	status, errText, durationMS := h.sendWebhookRequest(hook, delivery.Event, []byte(delivery.Payload))
	now := time.Now()
	attempts := delivery.Attempts + 1
	maxAttempts := delivery.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = h.webhookMaxAttempts()
	}
	updates := map[string]any{
		"attempts":        attempts,
		"max_attempts":    maxAttempts,
		"response_status": status,
		"duration_ms":     durationMS,
		"url":             hook.URL,
	}
	if status >= 200 && status < 300 {
		updates["status"] = "success"
		updates["error"] = ""
		updates["delivered_at"] = now
		updates["next_retry_at"] = nil
	} else {
		if errText == "" {
			if status > 0 {
				errText = "HTTP " + strconv.Itoa(status)
			} else {
				errText = "请求失败"
			}
		}
		updates["error"] = truncateRunes(errText, 240)
		if attempts >= maxAttempts {
			updates["status"] = "failed"
			updates["next_retry_at"] = nil
		} else {
			updates["status"] = "pending"
			updates["next_retry_at"] = now.Add(h.webhookBackoff(attempts))
		}
	}
	if err := h.DB.Model(&models.WebhookDelivery{}).Where("id = ?", delivery.ID).Updates(updates).Error; err != nil {
		slog.Warn("更新 webhook 投递结果失败", "delivery_id", delivery.ID, "error", err)
	}
	h.DB.Model(&models.Webhook{}).Where("id = ?", hook.ID).Updates(map[string]any{
		"last_status":      status,
		"last_delivery_at": now,
	})
}

func (h *Handler) failWebhookDelivery(delivery *models.WebhookDelivery, reason string) {
	if err := h.DB.Model(&models.WebhookDelivery{}).Where("id = ?", delivery.ID).Updates(map[string]any{
		"status":        "failed",
		"error":         reason,
		"next_retry_at": nil,
	}).Error; err != nil {
		slog.Warn("标记 webhook 投递失败状态出错", "delivery_id", delivery.ID, "error", err)
	}
}

func (h *Handler) sendWebhookRequest(hook models.Webhook, event string, body []byte) (status int, errText string, durationMS int64) {
	req, err := http.NewRequest(http.MethodPost, hook.URL, bytes.NewReader(body))
	if err != nil {
		return 0, err.Error(), 0
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "BaldSquad-Webhook/1.0")
	req.Header.Set("X-BaldSquad-Event", event)
	req.Header.Set("X-BaldSquad-Signature", signWebhook(hook.Secret, body))
	client := &http.Client{Timeout: h.webhookTimeout()}
	started := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(started).Milliseconds()
	if err != nil {
		return 0, err.Error(), duration
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	return resp.StatusCode, "", duration
}

// startWebhookWorker runs the background retry loop for due webhook deliveries.
func (h *Handler) startWebhookWorker() {
	interval := h.webhookPollInterval()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			h.processDueWebhookDeliveries()
		}
	}()
}

// processDueWebhookDeliveries claims pending deliveries whose retry time has come and attempts them.
func (h *Handler) processDueWebhookDeliveries() {
	now := time.Now()
	var due []models.WebhookDelivery
	if err := h.DB.
		Where("status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", "pending", now).
		Order("id asc").Limit(20).Find(&due).Error; err != nil {
		slog.Warn("查询待重试 webhook 投递失败", "error", err)
		return
	}
	if len(due) == 0 {
		return
	}
	claimUntil := now.Add(h.webhookTimeout() + time.Minute)
	var wg sync.WaitGroup
	for i := range due {
		id := due[i].ID
		res := h.DB.Model(&models.WebhookDelivery{}).
			Where("id = ? AND status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", id, "pending", now).
			Update("next_retry_at", claimUntil)
		if res.Error != nil || res.RowsAffected == 0 {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.attemptWebhookDelivery(id)
		}()
	}
	wg.Wait()
}
