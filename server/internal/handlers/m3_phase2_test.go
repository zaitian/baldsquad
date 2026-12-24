package handlers_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (e *testEnv) createPublishedCourse(t *testing.T, adminToken, slug, title, level string) (uint, uint) {
	t.Helper()
	_, cats := e.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, resp := e.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": title, "slug": slug, "level": level, "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create course failed: %d %v", status, resp)
	}
	courseID := uint(resp["course"].(map[string]any)["id"].(float64))
	status, chResp := e.request(t, http.MethodPost, "/api/admin/courses/"+itoa(int(courseID))+"/chapters", map[string]any{
		"title": "变量与作用域", "slug": "scope", "status": "published",
		"content": "在 JavaScript 中使用 let 声明变量，const 声明常量。",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d %v", status, chResp)
	}
	chapterID := uint(chResp["chapter"].(map[string]any)["id"].(float64))
	return courseID, chapterID
}

func TestSearchUpgrade(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	_, chapterID := env.createPublishedCourse(t, adminToken, "js-advanced", "JavaScript 进阶", "advanced")

	// 两字中文关键词通过 FTS5 短语命中，并返回高亮字段
	status, resp := env.request(t, http.MethodGet, "/api/search?q=%E5%8F%98%E9%87%8F", nil, "")
	if status != http.StatusOK {
		t.Fatalf("search failed: %d %v", status, resp)
	}
	chapters := resp["chapters"].([]any)
	if len(chapters) != 1 {
		t.Fatalf("expected 1 chapter result for 变量, got %v", chapters)
	}
	row := chapters[0].(map[string]any)
	if !strings.Contains(row["title_highlight"].(string), `<mark class="search-mark">变量</mark>`) {
		t.Fatalf("expected title highlight, got %q", row["title_highlight"])
	}
	if !strings.Contains(row["snippet_highlight"].(string), "search-mark") {
		t.Fatalf("expected snippet highlight, got %q", row["snippet_highlight"])
	}
	if int(row["id"].(float64)) != int(chapterID) {
		t.Fatalf("unexpected chapter id: %v", row["id"])
	}

	// ASCII 前缀匹配
	_, resp = env.request(t, http.MethodGet, "/api/search?q=javascr", nil, "")
	if int(resp["total"].(float64)) < 1 {
		t.Fatalf("expected prefix match for javascr, got %v", resp)
	}

	// 类型、难度、分类筛选
	_, resp = env.request(t, http.MethodGet, "/api/search?q=%E5%8F%98%E9%87%8F&type=course", nil, "")
	if len(resp["chapters"].([]any)) != 0 {
		t.Fatalf("type=course should not return chapters: %v", resp)
	}
	_, resp = env.request(t, http.MethodGet, "/api/search?q=%E5%8F%98%E9%87%8F&level=beginner", nil, "")
	if len(resp["chapters"].([]any)) != 0 {
		t.Fatalf("level=beginner should exclude advanced chapter: %v", resp)
	}
	_, resp = env.request(t, http.MethodGet, "/api/search?q=%E5%8F%98%E9%87%8F&level=advanced&category=demo", nil, "")
	if len(resp["chapters"].([]any)) != 1 {
		t.Fatalf("expected advanced + demo filter to include chapter: %v", resp)
	}

	// 无结果搜索会被记录，并可查询热门搜索词
	_, resp = env.request(t, http.MethodGet, "/api/search?q=zzz-no-such-topic", nil, "")
	if int(resp["total"].(float64)) != 0 {
		t.Fatalf("expected zero results, got %v", resp)
	}
	status, hot := env.request(t, http.MethodGet, "/api/search/hot", nil, "")
	if status != http.StatusOK {
		t.Fatalf("hot search failed: %d %v", status, hot)
	}
	hotItems := hot["items"].([]any)
	foundHot := false
	for _, item := range hotItems {
		if item.(map[string]any)["keyword"] == "变量" {
			foundHot = true
		}
	}
	if !foundHot {
		t.Fatalf("expected 变量 in hot keywords, got %v", hotItems)
	}

	// 运营报表补充热门搜索词与无结果词
	_, content := env.request(t, http.MethodGet, "/api/admin/analytics/content?days=7", nil, adminToken)
	search := content["search"].(map[string]any)
	if len(search["top_keywords"].([]any)) == 0 {
		t.Fatalf("expected top_keywords in analytics report: %v", search)
	}
	noResult := false
	for _, item := range search["no_result_keywords"].([]any) {
		if item.(map[string]any)["keyword"] == "zzz-no-such-topic" {
			noResult = true
		}
	}
	if !noResult {
		t.Fatalf("expected no-result keyword to be recorded: %v", search)
	}
}

func TestCommunityEngagement(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	alice := env.register(t, "alice_comment", "secret123")
	bob := env.register(t, "bob_comment", "secret123")
	charlie := env.register(t, "charlie_comment", "secret123")

	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, "")
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	commentPath := "/api/chapters/" + itoa(chapterID) + "/comments"

	// 楼中楼：一级评论 + @提及
	status, resp := env.request(t, http.MethodPost, commentPath, map[string]any{
		"content": "第一条评论 @charlie_comment 看看这个",
	}, alice)
	if status != http.StatusCreated {
		t.Fatalf("create comment failed: %d %v", status, resp)
	}
	topID := int(resp["comment"].(map[string]any)["id"].(float64))

	// 回复一级评论（@回复 + 楼中楼）
	status, resp = env.request(t, http.MethodPost, commentPath, map[string]any{
		"content": "我也觉得 @charlie_comment", "parent_id": topID,
	}, bob)
	if status != http.StatusCreated {
		t.Fatalf("create reply failed: %d %v", status, resp)
	}
	replyComment := resp["comment"].(map[string]any)
	replyID := int(replyComment["id"].(float64))
	if replyComment["reply_to_username"] != "alice_comment" {
		t.Fatalf("expected reply_to_username alice_comment, got %v", replyComment)
	}

	// 回复回复（超过两级的楼中楼）
	status, resp = env.request(t, http.MethodPost, commentPath, map[string]any{
		"content": "二级回复", "parent_id": replyID,
	}, alice)
	if status != http.StatusCreated {
		t.Fatalf("create nested reply failed: %d %v", status, resp)
	}
	if resp["comment"].(map[string]any)["reply_to_username"] != "bob_comment" {
		t.Fatalf("expected nested reply target bob_comment, got %v", resp)
	}

	// 通知：alice 收到 bob 的回复通知；charlie 收到 @ 提及通知
	_, aliceNotes := env.request(t, http.MethodGet, "/api/me/notifications", nil, alice)
	aliceItems := aliceNotes["items"].([]any)
	if len(aliceItems) != 1 {
		t.Fatalf("expected 1 notification for alice, got %v", aliceItems)
	}
	note := aliceItems[0].(map[string]any)
	if note["type"] != "reply" || note["actor_name"] != "bob_comment" || !strings.Contains(note["link"].(string), "#comment-") {
		t.Fatalf("unexpected reply notification: %v", note)
	}
	if int(aliceNotes["unread_count"].(float64)) != 1 {
		t.Fatalf("expected unread_count 1, got %v", aliceNotes["unread_count"])
	}

	_, charlieNotes := env.request(t, http.MethodGet, "/api/me/notifications", nil, charlie)
	charlieItems := charlieNotes["items"].([]any)
	if len(charlieItems) != 2 {
		t.Fatalf("expected 2 mention notifications for charlie, got %v", charlieItems)
	}
	for _, item := range charlieItems {
		row := item.(map[string]any)
		if row["type"] != "mention" {
			t.Fatalf("expected mention notification, got %v", row)
		}
	}

	// 已读 / 全部已读
	noteID := int(note["id"].(float64))
	status, resp = env.request(t, http.MethodPost, "/api/me/notifications/"+itoa(noteID)+"/read", nil, alice)
	if status != http.StatusOK || int(resp["unread_count"].(float64)) != 0 {
		t.Fatalf("mark read failed: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodPost, "/api/me/notifications/read-all", nil, charlie)
	if status != http.StatusOK {
		t.Fatalf("read-all failed: %d", status)
	}
	_, charlieNotes = env.request(t, http.MethodGet, "/api/me/notifications/unread-count", nil, charlie)
	if int(charlieNotes["count"].(float64)) != 0 {
		t.Fatalf("expected no unread after read-all: %v", charlieNotes)
	}

	// 敏感词拦截
	status, resp = env.request(t, http.MethodPost, commentPath, map[string]any{"content": "加微信 领取免费资料"}, alice)
	if status != http.StatusBadRequest || !strings.Contains(resp["error"].(string), "敏感词") {
		t.Fatalf("expected sensitive word rejection, got %d %v", status, resp)
	}

	// 管理员隐藏评论 → 作者收到审核通知
	status, _ = env.request(t, http.MethodPut, "/api/admin/comments/"+itoa(topID)+"/status", map[string]any{"status": "hidden"}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("hide comment failed: %d", status)
	}
	_, aliceNotes = env.request(t, http.MethodGet, "/api/me/notifications", nil, alice)
	foundAudit := false
	for _, item := range aliceNotes["items"].([]any) {
		row := item.(map[string]any)
		if row["type"] == "audit" {
			foundAudit = true
		}
	}
	if !foundAudit {
		t.Fatalf("expected audit notification for hidden comment, got %v", aliceNotes["items"])
	}
	env.request(t, http.MethodPut, "/api/admin/comments/"+itoa(topID)+"/status", map[string]any{"status": "visible"}, adminToken)

	// 删除楼中楼：删除顶层评论时级联删除所有后代
	status, resp = env.request(t, http.MethodDelete, "/api/comments/"+itoa(topID), nil, alice)
	if status != http.StatusOK {
		t.Fatalf("delete comment failed: %d %v", status, resp)
	}
	_, list := env.request(t, http.MethodGet, commentPath, nil, "")
	if len(list["items"].([]any)) != 0 {
		t.Fatalf("expected all nested replies removed, got %v", list["items"])
	}

	// 评论频率限制：每分钟最多 6 条
	dave := env.register(t, "dave_comment", "secret123")
	var lastStatus int
	for i := 0; i < 7; i++ {
		lastStatus, _ = env.request(t, http.MethodPost, commentPath, map[string]any{
			"content": "频率测试评论 " + itoa(i),
		}, dave)
		if i < 6 && lastStatus != http.StatusCreated {
			t.Fatalf("comment %d should succeed, got %d", i, lastStatus)
		}
	}
	if lastStatus != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 7th comment, got %d", lastStatus)
	}

	// 头像：表情设置、非法值拦截、图片上传
	status, resp = env.request(t, http.MethodPut, "/api/me/avatar", map[string]any{"avatar": "🐱"}, alice)
	if status != http.StatusOK || resp["user"].(map[string]any)["avatar"] != "🐱" {
		t.Fatalf("update avatar failed: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodPut, "/api/me/avatar", map[string]any{"avatar": "javascript:alert(1)"}, alice)
	if status != http.StatusBadRequest {
		t.Fatalf("expected invalid avatar rejected, got %d", status)
	}
	url, status := env.uploadAvatar(t, alice)
	if status != http.StatusCreated || !strings.HasPrefix(url, "/api/uploads/") {
		t.Fatalf("upload avatar failed: %d %v", status, url)
	}
}

func (e *testEnv) uploadAvatar(t *testing.T, token string) (string, int) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", "avatar.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52}
	if _, err := part.Write(png); err != nil {
		t.Fatalf("write png: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/me/avatar/upload", &buf)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	url, _ := out["url"].(string)
	return url, rec.Code
}
