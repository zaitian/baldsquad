package handlers_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func (e *testEnv) requestWithHeaders(t *testing.T, method, path string, body any, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = strings.NewReader(string(data))
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return rec.Code, out
}

func TestTeacherOwnershipAndReview(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	teacherToken := env.register(t, "teacher_one", "secret123")
	assistantToken := env.register(t, "assistant_two", "secret123")

	_, me := env.request(t, http.MethodGet, "/api/auth/me", nil, teacherToken)
	teacherID := int(me["id"].(float64))
	_, me2 := env.request(t, http.MethodGet, "/api/auth/me", nil, assistantToken)
	assistantID := int(me2["id"].(float64))

	status, _ := env.request(t, http.MethodPut, "/api/admin/users/"+itoa(teacherID), map[string]any{"role": "teacher"}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("set teacher role failed: %d", status)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/users/"+itoa(assistantID), map[string]any{"role": "assistant"}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("set assistant role failed: %d", status)
	}

	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))

	// 教师创建课程：自动归属自己
	status, resp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "教师课程", "slug": "teacher-course", "status": "published",
	}, teacherToken)
	if status != http.StatusCreated {
		t.Fatalf("teacher create course failed: %d %v", status, resp)
	}
	courseID := int(resp["course"].(map[string]any)["id"].(float64))
	if int(resp["course"].(map[string]any)["owner_id"].(float64)) != teacherID {
		t.Fatalf("expected course owner to be teacher, got %v", resp["course"])
	}

	// 教师不能直接发布章节；提交审核可以通过
	status, _ = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(courseID)+"/chapters", map[string]any{
		"title": "待审核章节", "slug": "review-chapter", "status": "published", "content": "正文",
	}, teacherToken)
	if status != http.StatusBadRequest {
		t.Fatalf("teacher should not publish chapter directly, got %d", status)
	}
	status, chResp := env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(courseID)+"/chapters", map[string]any{
		"title": "待审核章节", "slug": "review-chapter", "status": "review", "content": "正文", "quiz": nil,
	}, teacherToken)
	if status != http.StatusCreated {
		t.Fatalf("teacher submit chapter for review failed: %d %v", status, chResp)
	}
	chapterID := int(chResp["chapter"].(map[string]any)["id"].(float64))

	// 管理员创建另一门归属助教的课程
	status, otherResp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "助教课程", "slug": "assistant-course", "status": "draft", "owner_id": assistantID,
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("admin create assigned course failed: %d %v", status, otherResp)
	}
	otherCourseID := int(otherResp["course"].(map[string]any)["id"].(float64))

	// 列表按归属过滤；越权访问被拒绝
	status, list := env.request(t, http.MethodGet, "/api/admin/courses", nil, teacherToken)
	if status != http.StatusOK || int(list["total"].(float64)) != 1 {
		t.Fatalf("teacher should only see own courses: %d %v", status, list)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/courses/"+itoa(otherCourseID), map[string]any{
		"category_id": categoryID, "title": "越权修改", "slug": "assistant-course", "status": "draft",
	}, teacherToken)
	if status != http.StatusForbidden {
		t.Fatalf("teacher should not update other course, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(otherCourseID)+"/chapters", map[string]any{
		"title": "越权章节", "slug": "nope", "status": "draft",
	}, teacherToken)
	if status != http.StatusForbidden {
		t.Fatalf("teacher should not add chapter to other course, got %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/admin/chapters/"+itoa(chapterID), nil, assistantToken)
	if status != http.StatusForbidden {
		t.Fatalf("assistant should not access other teacher chapter, got %d", status)
	}

	// 审核队列仅管理员可见
	status, _ = env.request(t, http.MethodGet, "/api/admin/review/chapters", nil, teacherToken)
	if status != http.StatusForbidden {
		t.Fatalf("teacher should not access review queue, got %d", status)
	}
	status, review := env.request(t, http.MethodGet, "/api/admin/review/chapters", nil, adminToken)
	if status != http.StatusOK || int(review["total"].(float64)) != 1 {
		t.Fatalf("unexpected review queue: %d %v", status, review)
	}
	item := review["items"].([]any)[0].(map[string]any)
	if item["owner_name"] != "teacher_one" || int(item["id"].(float64)) != chapterID {
		t.Fatalf("unexpected review item: %v", item)
	}

	// 退回：状态回到 draft 并写入审核意见
	status, _ = env.request(t, http.MethodPost, "/api/admin/review/chapters/"+itoa(chapterID)+"/reject", map[string]any{
		"note": "请补充示例代码",
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("reject failed: %d", status)
	}
	_, chapterResp := env.request(t, http.MethodGet, "/api/admin/chapters/"+itoa(chapterID), nil, teacherToken)
	chapterData := chapterResp["chapter"].(map[string]any)
	if chapterData["status"] != "draft" || chapterData["review_note"] != "请补充示例代码" {
		t.Fatalf("unexpected chapter after reject: %v", chapterData)
	}

	// 教师重新提交审核 → 管理员通过 → 前台可见
	status, _ = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "待审核章节", "slug": "review-chapter", "summary": "补充后", "content": "正文与示例", "status": "review",
	}, teacherToken)
	if status != http.StatusOK {
		t.Fatalf("teacher resubmit failed: %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/review/chapters/"+itoa(chapterID)+"/approve", map[string]any{"note": "内容合格"}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("approve failed: %d", status)
	}
	status, pubResp := env.request(t, http.MethodGet, "/api/courses/teacher-course/chapters/review-chapter", nil, "")
	if status != http.StatusOK {
		t.Fatalf("approved chapter should be public: %d %v", status, pubResp)
	}

	// 教师再次保存已发布章节（未指定状态）会重新进入审核流程
	status, resp = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "待审核章节", "slug": "review-chapter", "summary": "再次修改", "content": "更新内容",
	}, teacherToken)
	if status != http.StatusOK || resp["chapter"].(map[string]any)["status"] != "review" {
		t.Fatalf("expected resubmission to review, got %d %v", status, resp)
	}
	// 教师依然不能显式指定 published
	status, _ = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "待审核章节", "slug": "review-chapter", "content": "更新内容", "status": "published",
	}, teacherToken)
	if status != http.StatusBadRequest {
		t.Fatalf("teacher explicit publish should be rejected, got %d", status)
	}

	// 管理员可查看教师列表；教师不可
	status, teachers := env.request(t, http.MethodGet, "/api/admin/teachers", nil, adminToken)
	if status != http.StatusOK || len(teachers["items"].([]any)) < 3 {
		t.Fatalf("unexpected teachers list: %d %v", status, teachers)
	}
	status, _ = env.request(t, http.MethodGet, "/api/admin/teachers", nil, teacherToken)
	if status != http.StatusForbidden {
		t.Fatalf("teacher should not list teachers, got %d", status)
	}
}

func TestSiteConfigAndThemes(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "site_viewer", "secret123")

	status, resp := env.request(t, http.MethodGet, "/api/site/config", nil, "")
	if status != http.StatusOK {
		t.Fatalf("get site config failed: %d %v", status, resp)
	}
	cfg := resp["config"].(map[string]any)
	if cfg["site_name"] != "BaldSquad" || cfg["theme_preset"] != "blue" {
		t.Fatalf("unexpected default site config: %v", cfg)
	}

	// 学生不能修改站点配置
	status, _ = env.request(t, http.MethodPut, "/api/admin/site/config", map[string]any{
		"site_name": "黑掉", "theme_preset": "emerald",
	}, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not update site config, got %d", status)
	}

	status, resp = env.request(t, http.MethodPut, "/api/admin/site/config", map[string]any{
		"site_name": "码上学院", "description": "面向初学者的编程学院", "footer_text": "用心做教程",
		"announcement": "本周新增 Go 并发课程", "theme_preset": "emerald",
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("update site config failed: %d %v", status, resp)
	}
	// 公开接口立即读到新配置（缓存已失效）
	status, resp = env.request(t, http.MethodGet, "/api/site/config", nil, "")
	cfg = resp["config"].(map[string]any)
	if status != http.StatusOK || cfg["site_name"] != "码上学院" || cfg["theme_preset"] != "emerald" ||
		cfg["announcement"] != "本周新增 Go 并发课程" || cfg["footer_text"] != "用心做教程" {
		t.Fatalf("unexpected updated site config: %d %v", status, cfg)
	}

	// 参数校验
	status, _ = env.request(t, http.MethodPut, "/api/admin/site/config", map[string]any{
		"site_name": "站点", "theme_preset": "neon",
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected invalid theme rejected, got %d", status)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/site/config", map[string]any{
		"site_name": "  ", "theme_preset": "blue",
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected empty site name rejected, got %d", status)
	}
}

func TestAPITokens(t *testing.T) {
	env := setupTestEnv(t)
	studentToken := env.register(t, "token_user", "secret123")

	// 创建令牌
	status, resp := env.request(t, http.MethodPost, "/api/me/tokens", map[string]any{"name": "CI 脚本"}, studentToken)
	if status != http.StatusCreated {
		t.Fatalf("create token failed: %d %v", status, resp)
	}
	plain := resp["token"].(string)
	if !strings.HasPrefix(plain, "bs_") {
		t.Fatalf("unexpected token format: %q", plain)
	}
	tokenID := int(resp["item"].(map[string]any)["id"].(float64))

	// 列表不返回明文
	status, list := env.request(t, http.MethodGet, "/api/me/tokens", nil, studentToken)
	if status != http.StatusOK || len(list["items"].([]any)) != 1 {
		t.Fatalf("unexpected token list: %d %v", status, list)
	}
	listed := list["items"].([]any)[0].(map[string]any)
	if _, leaked := listed["token"]; leaked {
		t.Fatalf("token plaintext must not be listed")
	}
	if listed["prefix"] != plain[:11] {
		t.Fatalf("unexpected token prefix: %v", listed["prefix"])
	}

	// 通过 Bearer 与 X-API-Key 访问受保护接口
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/me/learning", nil, map[string]string{"Authorization": "Bearer " + plain})
	if status != http.StatusOK {
		t.Fatalf("bearer api token should authenticate, got %d", status)
	}
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/me/learning", nil, map[string]string{"X-API-Key": plain})
	if status != http.StatusOK {
		t.Fatalf("X-API-Key token should authenticate, got %d", status)
	}
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/me/learning", nil, map[string]string{"Authorization": "Bearer bs_invalid"})
	if status != http.StatusUnauthorized {
		t.Fatalf("invalid api token should be rejected, got %d", status)
	}

	// 空名称校验
	status, _ = env.request(t, http.MethodPost, "/api/me/tokens", map[string]any{"name": "  "}, studentToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected empty token name rejected, got %d", status)
	}

	// 删除令牌后立即失效
	status, _ = env.request(t, http.MethodDelete, "/api/me/tokens/"+itoa(tokenID), nil, studentToken)
	if status != http.StatusOK {
		t.Fatalf("delete token failed: %d", status)
	}
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/me/learning", nil, map[string]string{"Authorization": "Bearer " + plain})
	if status != http.StatusUnauthorized {
		t.Fatalf("deleted token should not authenticate, got %d", status)
	}
}

func TestWebhooks(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "hook_student", "secret123")

	type delivery struct {
		event string
		sig   string
		body  []byte
	}
	var mu sync.Mutex
	deliveries := make(chan delivery, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		deliveries <- delivery{event: r.Header.Get("X-BaldSquad-Event"), sig: r.Header.Get("X-BaldSquad-Signature"), body: body}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// 学生无权管理 Webhook
	status, _ := env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": server.URL, "events": []string{"user.registered"},
	}, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not create webhook, got %d", status)
	}
	// 参数校验
	status, _ = env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": "ftp://example.com/hook", "events": []string{"user.registered"},
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected invalid url rejected, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": server.URL, "events": []string{"unknown.event"},
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected invalid event rejected, got %d", status)
	}

	status, resp := env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": server.URL, "events": []string{"user.registered", "comment.created"},
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create webhook failed: %d %v", status, resp)
	}
	hook := resp["webhook"].(map[string]any)
	hookID := int(hook["id"].(float64))
	secret := hook["secret"].(string)

	// 测试投递
	status, testResp := env.request(t, http.MethodPost, "/api/admin/webhooks/"+itoa(hookID)+"/test", nil, adminToken)
	if status != http.StatusOK || testResp["delivered"] != true {
		t.Fatalf("webhook test delivery failed: %d %v", status, testResp)
	}
	select {
	case d := <-deliveries:
		if d.event != "test" {
			t.Fatalf("expected test event, got %q", d.event)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("test webhook was not delivered")
	}

	// 注册用户触发 user.registered 事件
	env.register(t, "hook_new_user", "secret123")
	select {
	case d := <-deliveries:
		if d.event != "user.registered" {
			t.Fatalf("expected user.registered event, got %q", d.event)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(d.body)
		expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		if d.sig != expected {
			t.Fatalf("signature mismatch: got %q want %q", d.sig, expected)
		}
		var payload map[string]any
		if err := json.Unmarshal(d.body, &payload); err != nil {
			t.Fatalf("invalid webhook payload: %v", err)
		}
		data := payload["data"].(map[string]any)
		if data["username"] != "hook_new_user" {
			t.Fatalf("unexpected webhook payload: %v", payload)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("user.registered webhook was not delivered")
	}

	// 列表与更新、删除
	status, list := env.request(t, http.MethodGet, "/api/admin/webhooks", nil, adminToken)
	if status != http.StatusOK || len(list["items"].([]any)) != 1 {
		t.Fatalf("unexpected webhook list: %d %v", status, list)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/webhooks/"+itoa(hookID), map[string]any{
		"url": server.URL, "events": []string{"comment.created"}, "active": true,
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("update webhook failed: %d", status)
	}
	status, _ = env.request(t, http.MethodDelete, "/api/admin/webhooks/"+itoa(hookID), nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("delete webhook failed: %d", status)
	}
}

func TestWebhookDeliveryLogsAndRetry(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "hook_log_student", "secret123")

	var mu sync.Mutex
	failing := true
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		fail := failing
		mu.Unlock()
		if fail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	status, resp := env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": server.URL, "events": []string{"comment.created"},
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create webhook failed: %d %v", status, resp)
	}
	hookID := int(resp["webhook"].(map[string]any)["id"].(float64))
	base := "/api/admin/webhooks/" + itoa(hookID) + "/deliveries"

	// 学生无权查看投递日志
	status, _ = env.request(t, http.MethodGet, base, nil, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not read deliveries, got %d", status)
	}

	// 测试投递失败时会记录一条失败日志（测试投递不自动重试）
	status, testResp := env.request(t, http.MethodPost, "/api/admin/webhooks/"+itoa(hookID)+"/test", nil, adminToken)
	if status != http.StatusOK || testResp["delivered"] != false {
		t.Fatalf("expected failing test delivery, got %d %v", status, testResp)
	}
	status, logs := env.request(t, http.MethodGet, base, nil, adminToken)
	if status != http.StatusOK || int(logs["total"].(float64)) != 1 {
		t.Fatalf("expected one delivery log, got %d %v", status, logs)
	}
	items := logs["items"].([]any)
	first := items[0].(map[string]any)
	if first["status"] != "failed" || first["response_status"].(float64) != 500 || first["event"] != "test" {
		t.Fatalf("unexpected delivery log: %v", first)
	}
	if first["payload_preview"] == "" {
		t.Fatalf("expected payload preview in delivery log")
	}
	deliveryID := int(first["id"].(float64))
	retryPath := base + "/" + itoa(deliveryID) + "/retry"

	// 状态过滤与非法参数
	status, filtered := env.request(t, http.MethodGet, base+"?status=failed", nil, adminToken)
	if status != http.StatusOK || int(filtered["total"].(float64)) != 1 {
		t.Fatalf("status filter failed: %d %v", status, filtered)
	}
	status, _ = env.request(t, http.MethodGet, base+"?status=unknown", nil, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status filter, got %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/admin/webhooks/999999/deliveries", nil, adminToken)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for missing webhook, got %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/webhooks/"+itoa(hookID)+"/deliveries/999999/retry", nil, adminToken)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for missing delivery, got %d", status)
	}

	// 恢复接收端后手动重试成功
	mu.Lock()
	failing = false
	mu.Unlock()
	status, retryResp := env.request(t, http.MethodPost, retryPath, nil, adminToken)
	if status != http.StatusOK || retryResp["delivered"] != true {
		t.Fatalf("manual retry failed: %d %v", status, retryResp)
	}
	logAfter := retryResp["delivery"].(map[string]any)
	if logAfter["status"] != "success" || logAfter["response_status"].(float64) != 200 || logAfter["delivered_at"] == nil {
		t.Fatalf("unexpected retried delivery: %v", logAfter)
	}

	// 已成功的投递不允许重复重试
	status, _ = env.request(t, http.MethodPost, retryPath, nil, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("retrying succeeded delivery should fail, got %d", status)
	}

	// 列表展示待重试数量；删除 Webhook 同时清理投递日志
	status, list := env.request(t, http.MethodGet, "/api/admin/webhooks", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("list webhooks failed: %d", status)
	}
	row := list["items"].([]any)[0].(map[string]any)
	if _, ok := row["pending_deliveries"]; !ok {
		t.Fatalf("webhook list missing pending_deliveries: %v", row)
	}
	status, _ = env.request(t, http.MethodDelete, "/api/admin/webhooks/"+itoa(hookID), nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("delete webhook failed: %d", status)
	}
	status, _ = env.request(t, http.MethodGet, base, nil, adminToken)
	if status != http.StatusNotFound {
		t.Fatalf("deliveries should be cleaned up with webhook, got %d", status)
	}

	mu.Lock()
	defer mu.Unlock()
	if hits != 2 {
		t.Fatalf("expected 2 delivery requests (test + manual retry), got %d", hits)
	}
}
