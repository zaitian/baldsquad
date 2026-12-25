package handlers_test

import (
	"net/http"
	"testing"
	"time"

	"baldsquad/server/internal/models"
)

func TestRunLanguagesCatalog(t *testing.T) {
	env := setupTestEnv(t)
	status, resp := env.request(t, http.MethodGet, "/api/run/languages", nil, "")
	if status != http.StatusOK {
		t.Fatalf("list run languages failed: %d %v", status, resp)
	}
	if resp["runner"] != "local" {
		t.Fatalf("expected local runner, got %v", resp["runner"])
	}
	items := resp["items"].([]any)
	if len(items) != 11 {
		t.Fatalf("expected 11 supported languages, got %d", len(items))
	}
	ids := map[string]bool{}
	for _, item := range items {
		row := item.(map[string]any)
		ids[row["id"].(string)] = true
		if _, ok := row["available"].(bool); !ok {
			t.Fatalf("availability should be boolean: %v", row)
		}
	}
	for _, lang := range []string{"javascript", "python", "go", "java", "c", "cpp", "php", "ruby", "rust", "kotlin", "csharp"} {
		if !ids[lang] {
			t.Errorf("expected language %q in catalog", lang)
		}
	}
}

func TestAdminRunRecordsAndStats(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "runner_stats_user", "secret123")

	_, me := env.request(t, http.MethodGet, "/api/auth/me", nil, studentToken)
	userID := uint(me["id"].(float64))
	now := time.Now()

	records := []models.RunRecord{
		{UserID: &userID, Language: "javascript", Runner: "local", Code: "console.log('hi')", Stdout: "hi\n", Status: "success", DurationMS: 100, CreatedAt: now},
		{UserID: &userID, Language: "python", Runner: "local", Code: "print(1/0)", Stderr: "ZeroDivisionError", Status: "error", DurationMS: 200, CreatedAt: now},
		{Language: "javascript", Runner: "local", Code: "while(true){}", Status: "timeout", DurationMS: 300, CreatedAt: now.AddDate(0, 0, -2)},
	}
	for i := range records {
		if err := env.db.Create(&records[i]).Error; err != nil {
			t.Fatalf("create run record: %v", err)
		}
	}

	// 列表与筛选
	status, resp := env.request(t, http.MethodGet, "/api/admin/runs?language=javascript", nil, adminToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 2 {
		t.Fatalf("filter by language failed: %d %v", status, resp)
	}
	for _, item := range resp["items"].([]any) {
		row := item.(map[string]any)
		if row["language"] != "javascript" {
			t.Fatalf("unexpected language in filtered runs: %v", row)
		}
	}
	status, resp = env.request(t, http.MethodGet, "/api/admin/runs?status=timeout", nil, adminToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 1 {
		t.Fatalf("filter by status failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodGet, "/api/admin/runs?keyword=console", nil, adminToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 1 {
		t.Fatalf("filter by code keyword failed: %d %v", status, resp)
	}
	row := resp["items"].([]any)[0].(map[string]any)
	if row["username"] != "runner_stats_user" || row["runner"] != "local" {
		t.Fatalf("unexpected run row: %v", row)
	}
	status, _ = env.request(t, http.MethodGet, "/api/admin/runs?status=unknown", nil, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", status)
	}

	// 权限校验
	status, _ = env.request(t, http.MethodGet, "/api/admin/runs", nil, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not access run records, got %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/admin/runs/stats", nil, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not access run stats, got %d", status)
	}

	// 统计
	status, stats := env.request(t, http.MethodGet, "/api/admin/runs/stats?days=7", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("run stats failed: %d %v", status, stats)
	}
	if stats["runner"] != "local" || int(stats["days"].(float64)) != 7 {
		t.Fatalf("unexpected stats meta: %v", stats)
	}
	totals := stats["totals"].(map[string]any)
	if int(totals["runs"].(float64)) != 3 || int(totals["success"].(float64)) != 1 ||
		int(totals["error"].(float64)) != 1 || int(totals["timeout"].(float64)) != 1 {
		t.Fatalf("unexpected run totals: %v", totals)
	}
	if totals["success_rate"].(float64) < 33 || totals["success_rate"].(float64) > 34 {
		t.Fatalf("unexpected success rate: %v", totals["success_rate"])
	}
	if totals["avg_duration_ms"].(float64) != 200 {
		t.Fatalf("unexpected avg duration: %v", totals["avg_duration_ms"])
	}
	byLang := stats["by_language"].([]any)
	if len(byLang) != 2 {
		t.Fatalf("expected 2 languages in stats, got %v", byLang)
	}
	first := byLang[0].(map[string]any)
	if first["language"] != "javascript" || int(first["runs"].(float64)) != 2 || int(first["success"].(float64)) != 1 || int(first["timeout"].(float64)) != 1 {
		t.Fatalf("unexpected javascript stats: %v", first)
	}
	daily := stats["daily"].([]any)
	if len(daily) != 7 {
		t.Fatalf("expected 7 daily rows, got %d", len(daily))
	}
	lastDay := daily[6].(map[string]any)
	if lastDay["date"] != now.Format("2006-01-02") || int(lastDay["runs"].(float64)) != 2 {
		t.Fatalf("unexpected today row: %v", lastDay)
	}
	thirdDay := daily[4].(map[string]any)
	if int(thirdDay["runs"].(float64)) != 1 || int(thirdDay["timeout"].(float64)) != 1 {
		t.Fatalf("unexpected historical day row: %v", thirdDay)
	}
}
