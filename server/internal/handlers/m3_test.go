package handlers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestLearningPaths(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "pathlearner", "secret123")

	// 演示课程（已发布，1 章 1 题）
	_, demoCourseResp := env.request(t, http.MethodGet, "/api/courses/demo", nil, "")
	demoCourse := demoCourseResp["course"].(map[string]any)
	demoCourseID := int(demoCourse["id"].(float64))

	// 新建第二门课程与章节，用于路径编排
	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, resp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "路径课程二", "slug": "path-course-2", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create course failed: %d %v", status, resp)
	}
	course2ID := int(resp["course"].(map[string]any)["id"].(float64))
	status, _ = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(course2ID)+"/chapters", map[string]any{
		"title": "路径第二章", "slug": "path-ch-2", "status": "published", "content": "正文",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d", status)
	}

	status, resp = env.request(t, http.MethodPost, "/api/admin/paths", map[string]any{
		"title": "测试学习路径", "slug": "test-path", "summary": "路径简介", "level": "beginner", "status": "published", "sort": 1,
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create path failed: %d %v", status, resp)
	}
	pathID := int(resp["path"].(map[string]any)["id"].(float64))

	status, resp = env.request(t, http.MethodPut, "/api/admin/paths/"+itoa(pathID)+"/courses", map[string]any{
		"course_ids": []int{demoCourseID, course2ID},
	}, adminToken)
	if status != http.StatusOK || int(resp["course_count"].(float64)) != 2 {
		t.Fatalf("set path courses failed: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/paths/"+itoa(pathID)+"/courses", map[string]any{
		"course_ids": []int{999999},
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown course, got %d", status)
	}

	// 公开路径列表（匿名）
	status, resp = env.request(t, http.MethodGet, "/api/paths", nil, "")
	if status != http.StatusOK {
		t.Fatalf("list paths failed: %d %v", status, resp)
	}
	var listRow map[string]any
	for _, item := range resp["items"].([]any) {
		row := item.(map[string]any)
		if row["slug"] == "test-path" {
			listRow = row
		}
	}
	if listRow == nil || int(listRow["course_count"].(float64)) != 2 || int(listRow["total_chapters"].(float64)) != 2 {
		t.Fatalf("unexpected path list row: %v", listRow)
	}

	// 学生完成路径中的第一章（演示课程）
	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/progress", map[string]any{"completed": true}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("mark progress failed: %d", status)
	}

	status, resp = env.request(t, http.MethodGet, "/api/paths/test-path", nil, studentToken)
	if status != http.StatusOK {
		t.Fatalf("get path failed: %d %v", status, resp)
	}
	path := resp["path"].(map[string]any)
	if int(path["completed_chapters"].(float64)) != 1 || int(path["progress_percent"].(float64)) != 50 {
		t.Fatalf("unexpected path progress: %v", path)
	}
	nextStep := path["next_step"].(map[string]any)
	if nextStep["course_slug"] != "path-course-2" || nextStep["chapter_slug"] != "path-ch-2" {
		t.Fatalf("unexpected next step: %v", nextStep)
	}

	// 学习页显示本章在路径中的位置
	_, chapterResp = env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	positions := chapterResp["path_positions"].([]any)
	if len(positions) != 1 {
		t.Fatalf("expected 1 path position, got %v", positions)
	}
	pos := positions[0].(map[string]any)
	if pos["slug"] != "test-path" || int(pos["chapter_index"].(float64)) != 1 || int(pos["chapter_total"].(float64)) != 2 ||
		int(pos["course_index"].(float64)) != 1 || int(pos["course_count"].(float64)) != 2 {
		t.Fatalf("unexpected path position: %v", pos)
	}

	// 后台更新与删除
	status, _ = env.request(t, http.MethodPut, "/api/admin/paths/"+itoa(pathID), map[string]any{
		"title": "测试学习路径（更新）", "slug": "test-path", "summary": "更新", "level": "beginner", "status": "draft", "sort": 2,
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("update path failed: %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/paths/test-path", nil, "")
	if status != http.StatusNotFound {
		t.Fatalf("draft path should not be public, got %d", status)
	}
	status, _ = env.request(t, http.MethodDelete, "/api/admin/paths/"+itoa(pathID), nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("delete path failed: %d", status)
	}
}

func TestWrongBookQuizStatsAndCalendar(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "wrongbook", "secret123")

	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	quizID := int(chapterResp["quizzes"].([]any)[0].(map[string]any)["id"].(float64))

	// 同一分类下新增另一门课程，验证章节页相关课程推荐
	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, _ := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "同分类推荐课程", "slug": "related-course", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create related course failed: %d", status)
	}

	// 答错自动进入错题本
	status, _ = env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quizID, "answer": 0}},
	}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("submit wrong answer failed: %d", status)
	}
	status, resp := env.request(t, http.MethodGet, "/api/me/wrong-questions", nil, studentToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 1 {
		t.Fatalf("expected 1 wrong question: %d %v", status, resp)
	}
	wrongItem := resp["items"].([]any)[0].(map[string]any)
	wrongID := int(wrongItem["id"].(float64))
	if wrongItem["chapter_slug"] != "intro" || wrongItem["course_slug"] != "demo" {
		t.Fatalf("unexpected wrong question row: %v", wrongItem)
	}

	_, learning := env.request(t, http.MethodGet, "/api/me/learning", nil, studentToken)
	stats := learning["stats"].(map[string]any)
	if int(stats["wrong_count"].(float64)) != 1 {
		t.Fatalf("expected wrong_count=1, got %v", stats)
	}

	// 重做正确后自动移出错题本，并产生答题记录
	status, _ = env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quizID, "answer": 1}},
	}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("submit correct answer failed: %d", status)
	}
	status, resp = env.request(t, http.MethodGet, "/api/me/wrong-questions", nil, studentToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 0 {
		t.Fatalf("correct answer should remove wrong question: %d %v", status, resp)
	}

	// 再次答错并手动移除
	_, _ = env.request(t, http.MethodPost, "/api/quizzes/submit", map[string]any{
		"answers": []map[string]any{{"quiz_id": quizID, "answer": 0}},
	}, studentToken)
	_, resp = env.request(t, http.MethodGet, "/api/me/wrong-questions", nil, studentToken)
	wrongID = int(resp["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, _ = env.request(t, http.MethodDelete, "/api/me/wrong-questions/"+itoa(wrongID), nil, studentToken)
	if status != http.StatusOK {
		t.Fatalf("delete wrong question failed: %d", status)
	}
	_, resp = env.request(t, http.MethodGet, "/api/me/wrong-questions", nil, studentToken)
	if int(resp["total"].(float64)) != 0 {
		t.Fatalf("wrong question should be removed")
	}

	// 章节页返回答题记录与相关推荐
	_, chapterResp = env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	quizStats := chapterResp["quiz_stats"].(map[string]any)
	if int(quizStats["attempts"].(float64)) != 3 || int(quizStats["best_score"].(float64)) != 100 ||
		int(quizStats["latest_score"].(float64)) != 0 || len(quizStats["records"].([]any)) != 3 {
		t.Fatalf("unexpected quiz stats: %v", quizStats)
	}
	recommended := chapterResp["recommended_courses"].([]any)
	if len(recommended) != 1 || recommended[0].(map[string]any)["slug"] != "related-course" {
		t.Fatalf("unexpected recommended courses: %v", recommended)
	}

	// 学习打卡：完成章节 + 保存笔记 + 答题都会产生活跃记录
	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/progress", map[string]any{"completed": true}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("mark progress failed: %d", status)
	}
	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/note", map[string]any{"content": "打卡笔记"}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("save note failed: %d", status)
	}
	status, resp = env.request(t, http.MethodGet, "/api/me/calendar?days=7", nil, studentToken)
	if status != http.StatusOK {
		t.Fatalf("calendar failed: %d %v", status, resp)
	}
	if len(resp["calendar"].([]any)) != 7 || int(resp["streak_current"].(float64)) != 1 || int(resp["total_active_days"].(float64)) != 1 {
		t.Fatalf("unexpected calendar response: %v", resp)
	}
	today := time.Now().Format("2006-01-02")
	lastDay := resp["calendar"].([]any)[6].(map[string]any)
	if lastDay["date"] != today || lastDay["active"] != true || int(lastDay["completed_chapters"].(float64)) != 1 ||
		int(lastDay["notes"].(float64)) != 1 || int(lastDay["quizzes"].(float64)) != 3 {
		t.Fatalf("unexpected today calendar cell: %v", lastDay)
	}
}

func TestNotesGroupSearchExport(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "notekeeper", "secret123")

	_, chapterResp := env.request(t, http.MethodGet, "/api/courses/demo/chapters/intro", nil, studentToken)
	chapterID := int(chapterResp["chapter"].(map[string]any)["id"].(float64))
	status, _ := env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapterID)+"/note", map[string]any{"content": "Go 的 goroutine 很轻量"}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("save note 1 failed: %d", status)
	}

	// 第二门课程下的章节笔记
	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, resp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "笔记课程二", "slug": "note-course-2", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create course failed: %d %v", status, resp)
	}
	course2ID := int(resp["course"].(map[string]any)["id"].(float64))
	status, resp = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(course2ID)+"/chapters", map[string]any{
		"title": "笔记章节", "slug": "note-chapter", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d %v", status, resp)
	}
	chapter2ID := int(resp["chapter"].(map[string]any)["id"].(float64))
	status, _ = env.request(t, http.MethodPost, "/api/chapters/"+itoa(chapter2ID)+"/note", map[string]any{"content": "SQL 索引最左前缀"}, studentToken)
	if status != http.StatusOK {
		t.Fatalf("save note 2 failed: %d", status)
	}

	status, resp = env.request(t, http.MethodGet, "/api/me/notes", nil, studentToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 2 || len(resp["groups"].([]any)) != 2 {
		t.Fatalf("unexpected notes groups: %d %v", status, resp)
	}

	status, resp = env.request(t, http.MethodGet, "/api/me/notes?keyword=goroutine", nil, studentToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 1 {
		t.Fatalf("unexpected keyword search result: %d %v", status, resp)
	}
	group := resp["groups"].([]any)[0].(map[string]any)
	if group["course_slug"] != "demo" {
		t.Fatalf("unexpected group: %v", group)
	}

	rec := env.rawGET(t, "/api/me/notes/export", studentToken)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/markdown") {
		t.Fatalf("export notes failed: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	if !strings.Contains(body, "# 我的学习笔记") || !strings.Contains(body, "## 演示课程") ||
		!strings.Contains(body, "Go 的 goroutine 很轻量") || !strings.Contains(body, "SQL 索引最左前缀") {
		t.Fatalf("unexpected exported markdown: %s", body)
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), `filename="notes-`) {
		t.Fatalf("unexpected disposition: %q", rec.Header().Get("Content-Disposition"))
	}
}
