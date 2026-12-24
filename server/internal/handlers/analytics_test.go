package handlers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"baldsquad/server/internal/runner"
)

func TestAnalyticsTrackingAndReports(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "analytics1", "secret123")

	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	quizID := int(chapterResp["quizzes"].([]any)[0].(map[string]any)["id"].(float64))

	// 页面 PV / UV：3 次访问、2 个访客
	for _, item := range []map[string]any{
		{"path": "/", "visitor_id": "visitor-a"},
		{"path": "/courses", "visitor_id": "visitor-a"},
		{"path": "/courses?page=2#top", "visitor_id": "visitor-b"},
	} {
		status, resp := env.request(t, http.MethodPost, "/api/analytics/pageview", item, "")
		if status != http.StatusOK {
			t.Fatalf("track pageview failed: %d %v", status, resp)
		}
	}
	status, _ := env.request(t, http.MethodPost, "/api/analytics/pageview", map[string]any{"path": "/api/admin/stats", "visitor_id": "visitor-a"}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for api path, got %d", status)
	}

	// 学习页停留
	status, resp := env.request(t, http.MethodPost, "/api/analytics/dwell", map[string]any{
		"chapter_id": chapterID, "duration_ms": 5000, "visitor_id": "visitor-a",
	}, studentToken)
	if status != http.StatusOK || resp["recorded"] != true {
		t.Fatalf("track dwell failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/analytics/dwell", map[string]any{
		"chapter_id": chapterID, "duration_ms": 300, "visitor_id": "visitor-a",
	}, studentToken)
	if status != http.StatusOK || resp["recorded"] != false {
		t.Fatalf("short dwell should be ignored: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodPost, "/api/analytics/dwell", map[string]any{
		"chapter_id": 999999, "duration_ms": 3000, "visitor_id": "visitor-a",
	}, studentToken)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown chapter dwell, got %d", status)
	}

	// 测验开始 + 提交
	status, resp = env.request(t, http.MethodPost, "/api/analytics/quiz-start", map[string]any{
		"chapter_id": chapterID, "visitor_id": "visitor-a",
	}, studentToken)
	if status != http.StatusOK || resp["recorded"] != true {
		t.Fatalf("track quiz start failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers":    []map[string]any{{"quiz_id": quizID, "answer": 1}},
		"visitor_id": "visitor-a",
	}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("submit quiz failed: %d %v", status, resp)
	}

	// 代码运行次数（运行环境存在 javascript 时）
	expectedRuns := 0
	if runner.New(runner.Options{}).Available()["javascript"] {
		status, resp = env.request(t, http.MethodPost, "/api/run", map[string]any{
			"language": "javascript", "code": "console.log('analytics')", "visitor_id": "visitor-a",
		}, studentToken)
		if status != http.StatusOK {
			t.Fatalf("run code failed: %d %v", status, resp)
		}
		expectedRuns = 1
	}

	// 搜索：有结果 + 无结果
	status, _ = env.request(t, http.MethodGet, "/api/search?q=demo-no-such-keyword", nil, "")
	if status != http.StatusOK {
		t.Fatalf("search failed: %d", status)
	}
	status, resp = env.request(t, http.MethodGet, "/api/search?q=演示", nil, "")
	if status != http.StatusOK || int(resp["total"].(float64)) == 0 {
		t.Fatalf("search with results failed: %d %v", status, resp)
	}

	// 学生无权访问报表
	status, _ = env.request(t, http.MethodGet, "/api/admin/analytics/overview?days=7", nil, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not access analytics, got %d", status)
	}

	today := time.Now().Format("2006-01-02")
	status, resp = env.request(t, http.MethodGet, "/api/admin/analytics/overview?days=7", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("overview failed: %d %v", status, resp)
	}
	series := resp["series"].([]any)
	if len(series) != 7 {
		t.Fatalf("expected 7 days in series, got %d", len(series))
	}
	lastDay := series[6].(map[string]any)
	if lastDay["date"] != today || int(lastDay["pv"].(float64)) != 3 || int(lastDay["uv"].(float64)) != 2 {
		t.Fatalf("unexpected today series: %v", lastDay)
	}
	totals := resp["totals"].(map[string]any)
	if int(totals["pv"].(float64)) != 3 || int(totals["uv"].(float64)) != 2 {
		t.Fatalf("unexpected pv/uv totals: %v", totals)
	}
	if int(totals["dwell_sessions"].(float64)) != 1 || int(totals["dwell_seconds"].(float64)) != 5 {
		t.Fatalf("unexpected dwell totals: %v", totals)
	}
	if int(totals["quiz_starts"].(float64)) != 1 || int(totals["quiz_submits"].(float64)) != 1 {
		t.Fatalf("unexpected quiz totals: %v", totals)
	}
	if totals["quiz_completion_rate"].(float64) != 100 || totals["avg_quiz_score"].(float64) != 100 {
		t.Fatalf("unexpected quiz rate/score: %v", totals)
	}
	if int(totals["runs"].(float64)) != expectedRuns {
		t.Fatalf("expected runs=%d, got %v", expectedRuns, totals["runs"])
	}

	// CSV 导出
	rec := env.rawGET(t, "/api/admin/analytics/export?type=overview&days=7", adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("export overview failed: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "\xef\xbb\xbf") || !strings.Contains(body, "date,pv,uv") || !strings.Contains(body, today) {
		t.Fatalf("unexpected overview csv: %q", body[:min(len(body), 200)])
	}
	rec = env.rawGET(t, "/api/admin/analytics/export?type=search&days=30", adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "demo-no-such-keyword") {
		t.Fatalf("unexpected search csv: %d %s", rec.Code, rec.Body.String())
	}
	rec = env.rawGET(t, "/api/admin/analytics/export?type=unknown", adminToken)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown export type, got %d", rec.Code)
	}
}

func TestAnalyticsContentReports(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentA := env.register(t, "analyticsA", "secret123")
	studentB := env.register(t, "analyticsB", "secret123")

	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, resp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "统计课程", "slug": "analytics-course", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create course failed: %d %v", status, resp)
	}
	courseID := int(resp["course"].(map[string]any)["id"].(float64))

	var chapterIDs []int
	for _, item := range []map[string]any{
		{"title": "统计课程 第一章", "slug": "stat-ch-1", "status": "published"},
		{"title": "统计课程 第二章", "slug": "stat-ch-2", "status": "published"},
	} {
		status, resp = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(courseID)+"/chapters", item, adminToken)
		if status != http.StatusCreated {
			t.Fatalf("create chapter failed: %d %v", status, resp)
		}
		chapterIDs = append(chapterIDs, int(resp["chapter"].(map[string]any)["id"].(float64)))
	}

	// 学生 A 完成两章，学生 B 只完成第一章
	for _, id := range chapterIDs {
		status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(id)+"/progress", map[string]any{"completed": true}, studentA)
		if status != http.StatusOK {
			t.Fatalf("mark progress A failed: %d", status)
		}
	}
	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterIDs[0])+"/progress", map[string]any{"completed": true}, studentB)
	if status != http.StatusOK {
		t.Fatalf("mark progress B failed: %d", status)
	}

	status, _ = env.request(t, http.MethodGet, "/api/search?q=zzz-nothing-found", nil, "")
	if status != http.StatusOK {
		t.Fatalf("search failed: %d", status)
	}

	status, resp = env.request(t, http.MethodGet, "/api/admin/analytics/content?days=30", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("content report failed: %d %v", status, resp)
	}

	var courseRow map[string]any
	for _, item := range resp["courses"].([]any) {
		row := item.(map[string]any)
		if row["slug"] == "analytics-course" {
			courseRow = row
		}
	}
	if courseRow == nil {
		t.Fatalf("analytics-course not found in report: %v", resp["courses"])
	}
	if int(courseRow["chapter_count"].(float64)) != 2 || int(courseRow["learners"].(float64)) != 2 ||
		int(courseRow["completed_learners"].(float64)) != 1 {
		t.Fatalf("unexpected course completion row: %v", courseRow)
	}
	if courseRow["completion_rate"].(float64) != 50 || courseRow["avg_progress"].(float64) != 75 {
		t.Fatalf("unexpected course rates: %v", courseRow)
	}

	var dropRow map[string]any
	for _, item := range resp["dropoff"].([]any) {
		row := item.(map[string]any)
		if row["chapter_slug"] == "stat-ch-2" {
			dropRow = row
		}
	}
	if dropRow == nil {
		t.Fatalf("dropoff row for stat-ch-2 not found: %v", resp["dropoff"])
	}
	if int(dropRow["drop_count"].(float64)) != 1 || dropRow["drop_rate"].(float64) != 50 {
		t.Fatalf("unexpected dropoff row: %v", dropRow)
	}

	search := resp["search"].(map[string]any)
	if int(search["total_searches"].(float64)) < 1 || int(search["zero_result_searches"].(float64)) < 1 {
		t.Fatalf("unexpected search totals: %v", search)
	}
	foundKeyword := false
	for _, item := range search["no_result_keywords"].([]any) {
		row := item.(map[string]any)
		if row["keyword"] == "zzz-nothing-found" && int(row["count"].(float64)) >= 1 {
			foundKeyword = true
		}
	}
	if !foundKeyword {
		t.Fatalf("expected no-result keyword in report: %v", search["no_result_keywords"])
	}

	rec := env.rawGET(t, "/api/admin/analytics/export?type=courses&days=30", adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "analytics-course") {
		t.Fatalf("unexpected courses csv: %d %s", rec.Code, rec.Body.String())
	}
	rec = env.rawGET(t, "/api/admin/analytics/export?type=dropoff&days=30", adminToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "统计课程 第二章") {
		t.Fatalf("unexpected dropoff csv: %d %s", rec.Code, rec.Body.String())
	}
}
