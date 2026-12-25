package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"baldsquad/server/internal/models"
)

func TestPublicDocs(t *testing.T) {
	env := setupTestEnv(t)
	status, resp := env.request(t, http.MethodGet, "/api/docs", nil, "")
	if status != http.StatusOK {
		t.Fatalf("docs endpoint failed: %d %v", status, resp)
	}
	scopes := resp["scopes"].([]any)
	scopeIDs := map[string]bool{}
	for _, item := range scopes {
		scope := item.(map[string]any)
		scopeIDs[scope["id"].(string)] = true
		if scope["description"] == "" {
			t.Fatalf("scope missing description: %v", scope)
		}
	}
	for _, want := range []string{"read", "learning:write", "comment:write", "run:write", "manage"} {
		if !scopeIDs[want] {
			t.Fatalf("docs missing scope %q: %v", want, scopeIDs)
		}
	}
	events := resp["webhook_events"].([]any)
	eventNames := map[string]bool{}
	for _, item := range events {
		eventNames[item.(map[string]any)["event"].(string)] = true
	}
	for _, want := range []string{
		"user.registered", "comment.created", "comment.replied", "chapter.published",
		"chapter.completed", "course.completed", "quiz.submitted",
	} {
		if !eventNames[want] {
			t.Fatalf("docs missing webhook event %q", want)
		}
	}
	retry := resp["webhook_retry"].(map[string]any)
	if retry["max_attempts"].(float64) != 5 || retry["timeout_seconds"].(float64) != 5 {
		t.Fatalf("unexpected webhook retry meta: %v", retry)
	}
}

func TestAPITokenScopes(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "scope_user", "secret123")

	var chapter models.Chapter
	if err := env.db.Order("id asc").First(&chapter).Error; err != nil {
		t.Fatalf("load chapter: %v", err)
	}
	var quiz models.Quiz
	if err := env.db.Where("chapter_id = ?", chapter.ID).First(&quiz).Error; err != nil {
		t.Fatalf("load quiz: %v", err)
	}

	createToken := func(jwt string, body map[string]any) (string, int, map[string]any) {
		t.Helper()
		status, resp := env.request(t, http.MethodPost, "/api/me/tokens", body, jwt)
		if status != http.StatusCreated {
			t.Fatalf("create token %v failed: %d %v", body, status, resp)
		}
		item := resp["item"].(map[string]any)
		return resp["token"].(string), int(item["id"].(float64)), item
	}
	bearer := func(token string) map[string]string {
		return map[string]string{"Authorization": "Bearer " + token}
	}
	progressPath := "/api/chapters/" + itoa(int(chapter.ID)) + "/progress"
	commentPath := "/api/chapters/" + itoa(int(chapter.ID)) + "/comments"

	// 未知 scope 被拒绝；省略 scopes 默认只读
	status, _ := env.request(t, http.MethodPost, "/api/me/tokens", map[string]any{"name": "bad", "scopes": []string{"root"}}, studentToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected unknown scope rejected, got %d", status)
	}
	readToken, readTokenID, item := createToken(studentToken, map[string]any{"name": "reader"})
	if scopes := item["scopes"].([]any); len(scopes) != 1 || scopes[0] != "read" {
		t.Fatalf("expected default read scope, got %v", scopes)
	}

	// read：可读取，不可写入
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/me/learning", nil, bearer(readToken))
	if status != http.StatusOK {
		t.Fatalf("read token should read learning, got %d", status)
	}
	status, resp := env.requestWithHeaders(t, http.MethodPost, progressPath, map[string]any{"completed": true}, bearer(readToken))
	if status != http.StatusForbidden || !strings.Contains(resp["error"].(string), "learning:write") {
		t.Fatalf("read token should not write progress: %d %v", status, resp)
	}
	// read 令牌同样不能访问管理后台（缺少 manage）
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/admin/stats", nil, bearer(readToken))
	if status != http.StatusForbidden {
		t.Fatalf("read token should not access admin, got %d", status)
	}
	// 访问令牌不能管理令牌或修改账号安全设置
	status, _ = env.requestWithHeaders(t, http.MethodDelete, "/api/me/tokens/"+itoa(readTokenID), nil, bearer(readToken))
	if status != http.StatusForbidden {
		t.Fatalf("api token must not manage tokens, got %d", status)
	}
	status, _ = env.requestWithHeaders(t, http.MethodPost, "/api/auth/logout", nil, bearer(readToken))
	if status != http.StatusForbidden {
		t.Fatalf("api token must not logout, got %d", status)
	}

	// learning:write：可写学习行为与提交测验，但不能评论或运行代码
	learnToken, _, _ := createToken(studentToken, map[string]any{"name": "learner", "scopes": []string{"read", "learning:write"}})
	status, resp = env.requestWithHeaders(t, http.MethodPost, progressPath, map[string]any{"completed": true}, bearer(learnToken))
	if status != http.StatusOK {
		t.Fatalf("learning token should write progress: %d %v", status, resp)
	}
	status, resp = env.requestWithHeaders(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quiz.ID, "answer": quiz.Answer}},
	}, bearer(learnToken))
	if status != http.StatusOK {
		t.Fatalf("learning token should submit quiz: %d %v", status, resp)
	}
	status, resp = env.requestWithHeaders(t, http.MethodPost, commentPath, map[string]any{"content": "不应成功的评论"}, bearer(learnToken))
	if status != http.StatusForbidden || !strings.Contains(resp["error"].(string), "comment:write") {
		t.Fatalf("learning token should not comment: %d %v", status, resp)
	}
	status, resp = env.requestWithHeaders(t, http.MethodPost, "/api/run", map[string]any{"language": "javascript", "code": "console.log(1)"}, bearer(learnToken))
	if status != http.StatusForbidden || !strings.Contains(resp["error"].(string), "run:write") {
		t.Fatalf("learning token should not run code: %d %v", status, resp)
	}

	// comment:write：可评论与删除评论，但不能写学习进度
	commentToken, _, _ := createToken(studentToken, map[string]any{"name": "commenter", "scopes": []string{"read", "comment:write"}})
	status, resp = env.requestWithHeaders(t, http.MethodPost, commentPath, map[string]any{"content": "来自令牌的评论"}, bearer(commentToken))
	if status != http.StatusCreated {
		t.Fatalf("comment token should comment: %d %v", status, resp)
	}
	commentID := int(resp["comment"].(map[string]any)["id"].(float64))
	status, _ = env.requestWithHeaders(t, http.MethodDelete, "/api/comments/"+itoa(commentID), nil, bearer(commentToken))
	if status != http.StatusOK {
		t.Fatalf("comment token should delete own comment, got %d", status)
	}
	status, _ = env.requestWithHeaders(t, http.MethodPost, progressPath, map[string]any{"completed": false}, bearer(commentToken))
	if status != http.StatusForbidden {
		t.Fatalf("comment token should not write progress, got %d", status)
	}

	// run:write：可运行代码
	runToken, _, _ := createToken(studentToken, map[string]any{"name": "runner", "scopes": []string{"read", "run:write"}})
	status, resp = env.requestWithHeaders(t, http.MethodPost, "/api/run", map[string]any{"language": "javascript", "code": "console.log(1)"}, bearer(runToken))
	if status != http.StatusOK {
		t.Fatalf("run token should run code: %d %v", status, resp)
	}

	// manage：管理员令牌可访问后台；学生即使有 manage 也被角色限制；无 manage 的管理员令牌被拒绝
	manageToken, _, _ := createToken(adminToken, map[string]any{"name": "ops", "scopes": []string{"read", "manage"}})
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/admin/stats", nil, bearer(manageToken))
	if status != http.StatusOK {
		t.Fatalf("manage admin token should access admin stats, got %d", status)
	}
	adminReadToken, adminReadTokenID, _ := createToken(adminToken, map[string]any{"name": "admin-read", "scopes": []string{"read"}})
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/admin/stats", nil, bearer(adminReadToken))
	if status != http.StatusForbidden {
		t.Fatalf("admin token without manage should not access admin, got %d", status)
	}
	studentManageToken, _, _ := createToken(studentToken, map[string]any{"name": "sneaky", "scopes": []string{"read", "manage"}})
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/admin/stats", nil, bearer(studentManageToken))
	if status != http.StatusForbidden {
		t.Fatalf("student manage token still needs admin role, got %d", status)
	}

	// 旧令牌（空 scopes）保持通配权限
	if err := env.db.Model(&models.APIToken{}).Where("id = ?", adminReadTokenID).Update("scopes", "").Error; err != nil {
		t.Fatalf("clear scopes: %v", err)
	}
	status, _ = env.requestWithHeaders(t, http.MethodGet, "/api/admin/stats", nil, bearer(adminReadToken))
	if status != http.StatusOK {
		t.Fatalf("legacy token without scopes should keep full access, got %d", status)
	}
}

func TestNewWebhookEvents(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	var mu sync.Mutex
	var events []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		events = append(events, r.Header.Get("X-BaldSquad-Event"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	allEvents := []string{
		"user.registered", "comment.created", "comment.replied", "chapter.published",
		"chapter.completed", "course.completed", "quiz.submitted",
	}
	status, resp := env.request(t, http.MethodPost, "/api/admin/webhooks", map[string]any{
		"url": server.URL, "events": allEvents,
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create webhook failed: %d %v", status, resp)
	}
	if len(resp["webhook"].(map[string]any)["events"].([]any)) != len(allEvents) {
		t.Fatalf("unexpected webhook events: %v", resp)
	}

	var chapter models.Chapter
	if err := env.db.Order("id asc").First(&chapter).Error; err != nil {
		t.Fatalf("load chapter: %v", err)
	}
	var quiz models.Quiz
	if err := env.db.Where("chapter_id = ?", chapter.ID).First(&quiz).Error; err != nil {
		t.Fatalf("load quiz: %v", err)
	}
	var course models.Course
	if err := env.db.First(&course, chapter.CourseID).Error; err != nil {
		t.Fatalf("load course: %v", err)
	}

	userToken := env.register(t, "event_user", "secret123")
	chapterPath := "/api/chapters/" + itoa(int(chapter.ID))

	status, resp = env.request(t, http.MethodPost, chapterPath+"/progress", map[string]any{"completed": true}, userToken)
	if status != http.StatusOK {
		t.Fatalf("mark progress failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quiz.ID, "answer": quiz.Answer}},
	}, userToken)
	if status != http.StatusOK {
		t.Fatalf("submit quiz failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, chapterPath+"/comments", map[string]any{"content": "根评论"}, userToken)
	if status != http.StatusCreated {
		t.Fatalf("create root comment failed: %d %v", status, resp)
	}
	rootID := int(resp["comment"].(map[string]any)["id"].(float64))
	status, resp = env.request(t, http.MethodPost, chapterPath+"/comments", map[string]any{"content": "回复评论", "parent_id": rootID}, userToken)
	if status != http.StatusCreated {
		t.Fatalf("create reply failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(int(course.ID))+"/chapters", map[string]any{
		"title": "事件章节", "slug": "event-chapter", "content": "## 内容", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d %v", status, resp)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		seen := map[string]bool{}
		for _, e := range events {
			seen[e] = true
		}
		mu.Unlock()
		missing := []string{}
		for _, want := range allEvents {
			if !seen[want] {
				missing = append(missing, want)
			}
		}
		if len(missing) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("missing webhook events: %v (received: %v)", missing, events)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
