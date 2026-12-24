package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/handlers"
	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

type testEnv struct {
	router *gin.Engine
	db     *gorm.DB
	cfg    *config.Config
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	contentDir := filepath.Join(dir, "content")

	write := func(rel, content string) {
		full := filepath.Join(contentDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write content: %v", err)
		}
	}
	write("demo/category.yaml", "name: 演示分类\nicon: 📘\n")
	write("demo/demo/course.yaml", "title: 演示课程\nsummary: 用于测试\nlevel: beginner\n")
	write("demo/demo/01-intro.md", `---
title: 开始学习
summary: 第一章
quiz:
  - question: 1+1 等于几？
    options: ["1", "2"]
    answer: 1
    explanation: 1+1=2
---
## 第一节

欢迎学习。
`)

	cfg := &config.Config{
		AppEnv:         "test",
		DBPath:         filepath.Join(dir, "test.db"),
		JWTSecret:      "test-secret-key",
		ContentDir:     contentDir,
		UploadDir:      filepath.Join(dir, "uploads"),
		UploadMaxMB:    5,
		AdminUser:      "admin",
		AdminPass:      "admin123456",
		RunTimeout:     2 * time.Second,
		RunConcurrency: 2,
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
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash admin password: %v", err)
	}
	admin := models.User{
		Username: cfg.AdminUser, Email: "admin@test.local", PasswordHash: string(hash),
		Role: "admin", Status: "active", TokenVersion: 1,
	}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if _, err := syncer.Sync(db, contentDir); err != nil {
		t.Fatalf("sync content: %v", err)
	}
	router := gin.New()
	handlers.RegisterRoutes(router, db, cfg)
	return &testEnv{router: router, db: db, cfg: cfg}
}

func (e *testEnv) request(t *testing.T, method, path string, body any, token string) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return rec.Code, out
}

func tokenOf(t *testing.T, resp map[string]any) string {
	t.Helper()
	token, ok := resp["token"].(string)
	if !ok || token == "" {
		t.Fatalf("response missing token: %v", resp)
	}
	return token
}

func (e *testEnv) register(t *testing.T, username, password string) string {
	t.Helper()
	status, resp := e.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"username": username, "email": username + "@test.local", "password": password,
	}, "")
	if status != http.StatusOK {
		t.Fatalf("register failed: status=%d body=%v", status, resp)
	}
	return tokenOf(t, resp)
}

func TestAuthLogoutAndPasswordChange(t *testing.T) {
	env := setupTestEnv(t)
	token := env.register(t, "student1", "secret123")

	status, resp := env.request(t, http.MethodGet, "/api/auth/me", nil, token)
	if status != http.StatusOK || resp["username"] != "student1" {
		t.Fatalf("unexpected me response: status=%d body=%v", status, resp)
	}

	status, _ = env.request(t, http.MethodPost, "/api/auth/logout", nil, token)
	if status != http.StatusOK {
		t.Fatalf("logout failed: %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/auth/me", nil, token)
	if status != http.StatusUnauthorized {
		t.Fatalf("old token should be invalid after logout, got %d", status)
	}

	status, resp = env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "student1", "password": "secret123",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("login failed: %d %v", status, resp)
	}
	token2 := tokenOf(t, resp)

	status, _ = env.request(t, http.MethodPost, "/api/auth/password", map[string]any{
		"old_password": "wrong-password", "new_password": "newsecret456",
	}, token2)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for wrong old password, got %d", status)
	}
	status, resp = env.request(t, http.MethodPost, "/api/auth/password", map[string]any{
		"old_password": "secret123", "new_password": "newsecret456",
	}, token2)
	if status != http.StatusOK {
		t.Fatalf("password change failed: %d %v", status, resp)
	}
	newToken := tokenOf(t, resp)
	if newToken == token2 {
		t.Fatalf("password change should rotate token")
	}
	status, _ = env.request(t, http.MethodGet, "/api/auth/me", nil, token2)
	if status != http.StatusUnauthorized {
		t.Fatalf("old token should be invalid after password change, got %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/auth/me", nil, newToken)
	if status != http.StatusOK {
		t.Fatalf("new token should be valid, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "student1", "password": "secret123",
	}, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("old password should be rejected, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "student1", "password": "newsecret456",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("new password should work, got %d", status)
	}
}

func TestLearningFlow(t *testing.T) {
	env := setupTestEnv(t)
	token := env.register(t, "learner", "secret123")

	status, courseResp := env.request(t, http.MethodGet, "/api/courses/demo", nil, "")
	if status != http.StatusOK {
		t.Fatalf("course detail: %d %v", status, courseResp)
	}
	course := courseResp["course"].(map[string]any)
	courseID := int(course["id"].(float64))

	status, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, token)
	if status != http.StatusOK {
		t.Fatalf("chapter detail: %d %v", status, chapterResp)
	}
	chapter := chapterResp["chapter"].(map[string]any)
	chapterID := int(chapter["id"].(float64))
	quizzes := chapterResp["quizzes"].([]any)
	quizID := int(quizzes[0].(map[string]any)["id"].(float64))

	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/progress", map[string]any{"completed": true}, token)
	if status != http.StatusOK {
		t.Fatalf("mark progress: %d", status)
	}
	status, learning := env.request(t, http.MethodGet, "/api/me/learning", nil, token)
	if status != http.StatusOK {
		t.Fatalf("me learning: %d %v", status, learning)
	}
	stats := learning["stats"].(map[string]any)
	if int(stats["completed"].(float64)) != 1 {
		t.Fatalf("expected 1 completed chapter, got %v", stats)
	}

	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/note", map[string]any{"content": "我的笔记"}, token)
	if status != http.StatusOK {
		t.Fatalf("save note: %d", status)
	}
	status, noteResp := env.request(t, http.MethodGet, "/api/chapters/"+itoa(chapterID)+"/note", nil, token)
	if status != http.StatusOK || noteResp["content"] != "我的笔记" {
		t.Fatalf("unexpected note: %d %v", status, noteResp)
	}

	status, quizResp := env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quizID, "answer": 1}},
	}, token)
	if status != http.StatusOK || int(quizResp["score"].(float64)) != 100 {
		t.Fatalf("unexpected quiz result: %d %v", status, quizResp)
	}

	status, commentResp := env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/comments", map[string]any{"content": "写得很清楚"}, token)
	if status != http.StatusCreated {
		t.Fatalf("create comment: %d %v", status, commentResp)
	}
	status, commentsResp := env.request(t, http.MethodGet, "/api/chapters/"+itoa(chapterID)+"/comments", nil, "")
	if status != http.StatusOK || len(commentsResp["items"].([]any)) != 1 {
		t.Fatalf("unexpected comments: %d %v", status, commentsResp)
	}

	status, _ = env.request(t, http.MethodPost, "/api/courses/"+itoa(courseID)+"/favorite", map[string]any{}, token)
	if status != http.StatusOK {
		t.Fatalf("favorite: %d", status)
	}
}

func TestAdminPermissionAndAuditLog(t *testing.T) {
	env := setupTestEnv(t)
	studentToken := env.register(t, "normaluser", "secret123")

	status, _ := env.request(t, http.MethodGet, "/api/admin/stats", nil, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not access admin api, got %d", status)
	}

	status, resp := env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "admin", "password": "admin123456",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("admin login failed: %d %v", status, resp)
	}
	adminToken := tokenOf(t, resp)

	status, _ = env.request(t, http.MethodGet, "/api/admin/stats", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("admin stats failed: %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/categories", map[string]any{
		"name": "新分类", "slug": "new-category",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("admin create category failed: %d", status)
	}
	var logs int64
	env.db.Model(&models.AdminLog{}).Count(&logs)
	if logs != 1 {
		t.Fatalf("expected 1 admin audit log, got %d", logs)
	}
	var log models.AdminLog
	if err := env.db.First(&log).Error; err != nil {
		t.Fatalf("load admin log: %v", err)
	}
	if log.Method != http.MethodPost || log.Path != "/api/admin/categories" || log.Username != "admin" {
		t.Fatalf("unexpected admin log: %+v", log)
	}
}

func TestLoginRateLimit(t *testing.T) {
	env := setupTestEnv(t)
	env.register(t, "ratelimited", "secret123")

	for i := 0; i < 5; i++ {
		status, _ := env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
			"account": "ratelimited", "password": "wrong-password",
		}, "")
		if status != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+1, status)
		}
	}
	status, _ := env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "ratelimited", "password": "secret123",
	}, "")
	if status != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after repeated failures, got %d", status)
	}
}

func TestRunValidation(t *testing.T) {
	env := setupTestEnv(t)
	status, _ := env.request(t, http.MethodPost, "/api/run", map[string]any{"language": "cobol", "code": "DISPLAY 1"}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsupported language, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/run", map[string]any{"language": "javascript", "code": "  "}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty code, got %d", status)
	}
}

func TestHealthCheck(t *testing.T) {
	env := setupTestEnv(t)
	status, resp := env.request(t, http.MethodGet, "/api/health", nil, "")
	if status != http.StatusOK || resp["status"] != "ok" || resp["db"] != "ok" {
		t.Fatalf("unexpected health response: %d %v", status, resp)
	}
}

func TestRegisterRejectsInvalidEmail(t *testing.T) {
	env := setupTestEnv(t)
	status, resp := env.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"username": "badmail", "email": "not-an-email", "password": "secret123",
	}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid email, got %d %v", status, resp)
	}
}

func TestCommentAndNoteValidation(t *testing.T) {
	env := setupTestEnv(t)
	token := env.register(t, "validator", "secret123")
	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, token)
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	path := "/api/chapters/" + itoa(chapterID)

	for _, payload := range []string{
		"<script>alert(1)</script>",
		"<img src=x onerror=alert(1)>",
		"javascript:alert(1)",
	} {
		status, resp := env.request(t, http.MethodPost, path+"/comments", map[string]any{"content": payload}, token)
		if status != http.StatusBadRequest {
			t.Fatalf("expected 400 for payload %q, got %d %v", payload, status, resp)
		}
	}

	// Control characters are stripped and plain comparisons remain valid.
	status, resp := env.request(t, http.MethodPost, path+"/comments", map[string]any{"content": "  a < b\u200b\x00  "}, token)
	if status != http.StatusCreated {
		t.Fatalf("expected comment to be accepted: %d %v", status, resp)
	}
	comment := resp["comment"].(map[string]any)
	if comment["content"] != "a < b" {
		t.Fatalf("expected cleaned comment content, got %q", comment["content"])
	}

	status, resp = env.request(t, http.MethodPost, path+"/note", map[string]any{"content": "<iframe src=\"https://evil\"></iframe>"}, token)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for note with iframe, got %d %v", status, resp)
	}
	longNote := strings.Repeat("字", 20001)
	status, _ = env.request(t, http.MethodPost, path+"/note", map[string]any{"content": longNote}, token)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized note, got %d", status)
	}
	// Empty note clears the saved note.
	status, resp = env.request(t, http.MethodPost, path+"/note", map[string]any{"content": "   "}, token)
	if status != http.StatusOK || resp["content"] != "" {
		t.Fatalf("expected empty note to clear content: %d %v", status, resp)
	}
}

func TestAdminCourseCoverValidation(t *testing.T) {
	env := setupTestEnv(t)
	status, resp := env.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "admin", "password": "admin123456",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("admin login failed: %d %v", status, resp)
	}
	adminToken := tokenOf(t, resp)

	status, resp = env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("list categories failed: %d %v", status, resp)
	}
	categoryID := int(resp["items"].([]any)[0].(map[string]any)["id"].(float64))

	base := map[string]any{
		"category_id": categoryID, "title": "封面测试课程", "slug": "cover-test",
	}
	bad := map[string]any{}
	for k, v := range base {
		bad[k] = v
	}
	bad["cover"] = "这是一段很长的封面文字"
	status, resp = env.request(t, http.MethodPost, "/api/admin/courses", bad, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid cover, got %d %v", status, resp)
	}

	good := map[string]any{}
	for k, v := range base {
		good[k] = v
	}
	good["cover"] = "https://example.com/cover.png"
	status, resp = env.request(t, http.MethodPost, "/api/admin/courses", good, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("expected 201 for image url cover, got %d %v", status, resp)
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
