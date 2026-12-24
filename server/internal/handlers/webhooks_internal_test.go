package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/models"
)

func newWebhookTestHandler(t *testing.T, cfg *config.Config) (*Handler, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if cfg.AppEnv == "" {
		cfg.AppEnv = "test"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(t.TempDir(), "webhook.db")
	}
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "test-secret-key"
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return NewHandler(db, cfg), db
}

func createRetryDelivery(t *testing.T, h *Handler, hook models.Webhook, maxAttempts int, nextRetry time.Time) models.WebhookDelivery {
	t.Helper()
	body, _ := json.Marshal(gin.H{"event": "test", "data": gin.H{"message": "retry"}})
	delivery := models.WebhookDelivery{
		WebhookID:   hook.ID,
		Event:       "test",
		URL:         hook.URL,
		Payload:     string(body),
		Status:      "pending",
		MaxAttempts: maxAttempts,
		NextRetryAt: &nextRetry,
	}
	if err := h.DB.Create(&delivery).Error; err != nil {
		t.Fatalf("create delivery: %v", err)
	}
	return delivery
}

func loadDelivery(t *testing.T, h *Handler, id uint) models.WebhookDelivery {
	t.Helper()
	var delivery models.WebhookDelivery
	if err := h.DB.First(&delivery, id).Error; err != nil {
		t.Fatalf("load delivery: %v", err)
	}
	return delivery
}

func TestWebhookBackoff(t *testing.T) {
	h := &Handler{Cfg: &config.Config{
		WebhookRetryBase: 10 * time.Second,
		WebhookRetryMax:  60 * time.Second,
	}}
	cases := map[int]time.Duration{
		1: 10 * time.Second,
		2: 20 * time.Second,
		3: 40 * time.Second,
		4: 60 * time.Second,
		5: 60 * time.Second,
	}
	for attempts, want := range cases {
		if got := h.webhookBackoff(attempts); got != want {
			t.Fatalf("backoff(%d) = %v, want %v", attempts, got, want)
		}
	}
	// 未配置时回退到默认值
	defaults := &Handler{Cfg: &config.Config{}}
	if got := defaults.webhookBackoff(1); got != 30*time.Second {
		t.Fatalf("default backoff = %v, want 30s", got)
	}
}

func TestWebhookDeliveryRetryAndFail(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.Config{
		WebhookRetryBase: 10 * time.Second,
		WebhookRetryMax:  60 * time.Second,
		WebhookMaxAttempts: 3,
	}
	h, db := newWebhookTestHandler(t, cfg)
	hook := models.Webhook{URL: server.URL, Secret: "s", Events: "test", Active: true}
	if err := db.Create(&hook).Error; err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	delivery := createRetryDelivery(t, h, hook, 3, time.Now())

	h.attemptWebhookDelivery(delivery.ID)
	got := loadDelivery(t, h, delivery.ID)
	if got.Status != "pending" || got.Attempts != 1 || got.ResponseStatus != 500 {
		t.Fatalf("unexpected first attempt: %+v", got)
	}
	if got.NextRetryAt == nil || time.Until(*got.NextRetryAt) < 8*time.Second {
		t.Fatalf("expected retry about 10s later, got %v", got.NextRetryAt)
	}
	if got.Error == "" {
		t.Fatalf("expected error message recorded")
	}

	h.attemptWebhookDelivery(delivery.ID)
	got = loadDelivery(t, h, delivery.ID)
	if got.Status != "pending" || got.Attempts != 2 {
		t.Fatalf("unexpected second attempt: %+v", got)
	}
	if got.NextRetryAt == nil || time.Until(*got.NextRetryAt) < 18*time.Second {
		t.Fatalf("expected retry about 20s later, got %v", got.NextRetryAt)
	}

	h.attemptWebhookDelivery(delivery.ID)
	got = loadDelivery(t, h, delivery.ID)
	if got.Status != "failed" || got.Attempts != 3 || got.NextRetryAt != nil {
		t.Fatalf("expected failed after max attempts: %+v", got)
	}
	if atomic.LoadInt32(&hits) != 3 {
		t.Fatalf("expected 3 request attempts, got %d", hits)
	}

	var updated models.Webhook
	if err := db.First(&updated, hook.ID).Error; err != nil {
		t.Fatalf("load webhook: %v", err)
	}
	if updated.LastStatus != 500 || updated.LastDeliveryAt == nil {
		t.Fatalf("webhook delivery metadata not updated: %+v", updated)
	}

	// 停用后不再尝试投递
	if err := db.Model(&updated).Update("active", false).Error; err != nil {
		t.Fatalf("disable webhook: %v", err)
	}
	inactive := createRetryDelivery(t, h, hook, 3, time.Now())
	h.attemptWebhookDelivery(inactive.ID)
	gotInactive := loadDelivery(t, h, inactive.ID)
	if gotInactive.Status != "failed" || gotInactive.NextRetryAt != nil {
		t.Fatalf("inactive webhook should fail delivery: %+v", gotInactive)
	}
	if atomic.LoadInt32(&hits) != 3 {
		t.Fatalf("inactive webhook should not send request, hits=%d", hits)
	}
}

func TestWebhookDeliverySuccessOnRetry(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		WebhookRetryBase:   time.Second,
		WebhookRetryMax:    10 * time.Second,
		WebhookMaxAttempts: 3,
	}
	h, db := newWebhookTestHandler(t, cfg)
	hook := models.Webhook{URL: server.URL, Secret: "s", Events: "test", Active: true}
	if err := db.Create(&hook).Error; err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	delivery := createRetryDelivery(t, h, hook, 3, time.Now())

	h.attemptWebhookDelivery(delivery.ID)
	got := loadDelivery(t, h, delivery.ID)
	if got.Status != "pending" || got.Attempts != 1 {
		t.Fatalf("expected pending after first failure: %+v", got)
	}

	h.attemptWebhookDelivery(delivery.ID)
	got = loadDelivery(t, h, delivery.ID)
	if got.Status != "success" || got.Attempts != 2 || got.ResponseStatus != 200 {
		t.Fatalf("expected success on second attempt: %+v", got)
	}
	if got.DeliveredAt == nil || got.NextRetryAt != nil || got.Error != "" {
		t.Fatalf("unexpected successful delivery fields: %+v", got)
	}
}

func TestWebhookWorkerProcessesDueDeliveries(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	h, db := newWebhookTestHandler(t, &config.Config{WebhookMaxAttempts: 3})
	hook := models.Webhook{URL: server.URL, Secret: "s", Events: "test", Active: true}
	if err := db.Create(&hook).Error; err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	due := createRetryDelivery(t, h, hook, 3, time.Now().Add(-time.Minute))
	future := createRetryDelivery(t, h, hook, 3, time.Now().Add(time.Hour))

	h.processDueWebhookDeliveries()

	gotDue := loadDelivery(t, h, due.ID)
	if gotDue.Status != "success" || gotDue.Attempts != 1 {
		t.Fatalf("due delivery should be delivered: %+v", gotDue)
	}
	gotFuture := loadDelivery(t, h, future.ID)
	if gotFuture.Status != "pending" || gotFuture.Attempts != 0 {
		t.Fatalf("future delivery should not be processed: %+v", gotFuture)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected exactly 1 request, got %d", hits)
	}
}
