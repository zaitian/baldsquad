package handlers_test

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (e *testEnv) loginAdmin(t *testing.T) string {
	t.Helper()
	status, resp := e.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"account": "admin", "password": "admin123456",
	}, "")
	if status != http.StatusOK {
		t.Fatalf("admin login failed: %d %v", status, resp)
	}
	return tokenOf(t, resp)
}

func (e *testEnv) multipartRequest(t *testing.T, path, field, filename string, data []byte, token string) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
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

func (e *testEnv) rawGET(t *testing.T, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func TestChapterVersionsReviewAndRestore(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	_, courseResp := env.request(t, http.MethodGet, "/api/courses/demo", nil, "")
	courseID := int(courseResp["course"].(map[string]any)["id"].(float64))

	status, resp := env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(courseID)+"/chapters", map[string]any{
		"title": "版本章节", "slug": "versioned", "summary": "v1", "content": "## 第一版\n", "status": "draft",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d %v", status, resp)
	}
	chapterID := int(resp["chapter"].(map[string]any)["id"].(float64))

	// draft 状态在前台不可见
	status, _ = env.request(t, http.MethodGet, "/api/courses/demo/chapters/versioned", nil, "")
	if status != http.StatusNotFound {
		t.Fatalf("draft chapter should not be public, got %d", status)
	}

	status, resp = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "版本章节", "slug": "versioned", "summary": "v2", "content": "## 第二版\n", "sort": 9, "status": "review",
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("update chapter failed: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodGet, "/api/courses/demo/chapters/versioned", nil, "")
	if status != http.StatusNotFound {
		t.Fatalf("review chapter should not be public, got %d", status)
	}
	status, _ = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "版本章节", "slug": "versioned", "status": "archived",
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", status)
	}

	status, resp = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID)+"/quizzes", map[string]any{
		"quizzes": []map[string]any{{"question": "1+1=?", "options": []string{"1", "2"}, "answer": 1, "explanation": "算术"}},
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("set quizzes failed: %d %v", status, resp)
	}

	status, resp = env.request(t, http.MethodGet, "/api/admin/chapters/"+itoa(chapterID)+"/versions", nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("list versions failed: %d %v", status, resp)
	}
	items := resp["items"].([]any)
	if len(items) < 3 {
		t.Fatalf("expected at least 3 versions, got %d", len(items))
	}
	var firstVersionID int
	for _, item := range items {
		row := item.(map[string]any)
		if int(row["version"].(float64)) == 1 {
			firstVersionID = int(row["id"].(float64))
		}
	}
	if firstVersionID == 0 {
		t.Fatalf("version 1 not found in %v", items)
	}
	status, detail := env.request(t, http.MethodGet, "/api/admin/chapters/"+itoa(chapterID)+"/versions/"+itoa(firstVersionID), nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("get version detail failed: %d %v", status, detail)
	}
	v := detail["version"].(map[string]any)
	if !strings.Contains(v["content"].(string), "第一版") {
		t.Fatalf("unexpected version 1 content: %v", v["content"])
	}

	status, resp = env.request(t, http.MethodPost, "/api/admin/chapters/"+itoa(chapterID)+"/versions/"+itoa(firstVersionID)+"/restore", map[string]any{}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("restore version failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodGet, "/api/admin/chapters/"+itoa(chapterID), nil, adminToken)
	if status != http.StatusOK {
		t.Fatalf("get chapter failed: %d", status)
	}
	chapter := resp["chapter"].(map[string]any)
	if !strings.Contains(chapter["content"].(string), "第一版") || chapter["status"] != "draft" {
		t.Fatalf("chapter was not restored: %v", chapter)
	}
	if len(resp["quizzes"].([]any)) != 0 {
		t.Fatalf("expected quizzes to be restored to empty, got %v", resp["quizzes"])
	}

	// 发布后前台可见
	status, _ = env.request(t, http.MethodPut, "/api/admin/chapters/"+itoa(chapterID), map[string]any{
		"title": "版本章节", "slug": "versioned", "summary": "v1", "content": "## 第一版\n", "sort": 9, "status": "published",
	}, adminToken)
	if status != http.StatusOK {
		t.Fatalf("publish chapter failed: %d", status)
	}
	status, _ = env.request(t, http.MethodGet, "/api/courses/demo/chapters/versioned", nil, "")
	if status != http.StatusOK {
		t.Fatalf("published chapter should be public, got %d", status)
	}
}

func TestAdminUploadImage(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	studentToken := env.register(t, "uploader", "secret123")

	pngBytes, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}

	status, _ := env.multipartRequest(t, "/api/admin/uploads", "file", "cat.png", pngBytes, studentToken)
	if status != http.StatusForbidden {
		t.Fatalf("student should not upload, got %d", status)
	}
	status, resp := env.multipartRequest(t, "/api/admin/uploads", "file", "cat.txt", []byte("not an image"), adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-image upload, got %d %v", status, resp)
	}

	status, resp = env.multipartRequest(t, "/api/admin/uploads", "file", "cat.png", pngBytes, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("upload failed: %d %v", status, resp)
	}
	url, _ := resp["url"].(string)
	if !strings.HasPrefix(url, "/api/uploads/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("unexpected upload url: %q", url)
	}
	rec := env.rawGET(t, url, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("serve upload failed: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/png") {
		t.Fatalf("unexpected content type: %q", rec.Header().Get("Content-Type"))
	}
	if !bytes.Equal(rec.Body.Bytes(), pngBytes) {
		t.Fatalf("served content differs from uploaded content")
	}
}

func TestExportAndImportCourse(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	_, courseResp := env.request(t, http.MethodGet, "/api/courses/demo", nil, "")
	courseID := int(courseResp["course"].(map[string]any)["id"].(float64))

	rec := env.rawGET(t, "/api/admin/courses/"+itoa(courseID)+"/export", adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("export failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("unexpected export content type: %q", rec.Header().Get("Content-Type"))
	}
	zipData := rec.Body.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		t.Fatalf("export is not a valid zip: %v", err)
	}
	files := map[string]string{}
	for _, zf := range zr.File {
		rc, err := zf.Open()
		if err != nil {
			t.Fatalf("open zip entry: %v", err)
		}
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		files[zf.Name] = string(data)
	}
	if _, ok := files["demo/category.yaml"]; !ok {
		t.Fatalf("export missing category.yaml: %v", files)
	}
	if _, ok := files["demo/demo/course.yaml"]; !ok {
		t.Fatalf("export missing course.yaml: %v", files)
	}
	chapter, ok := files["demo/demo/01-intro.md"]
	if !ok {
		t.Fatalf("export missing chapter file: %v", files)
	}
	if !strings.Contains(chapter, "title: 开始学习") || !strings.Contains(chapter, "1+1 等于几") || !strings.Contains(chapter, "欢迎学习") {
		t.Fatalf("unexpected exported chapter content: %s", chapter)
	}

	status, resp := env.multipartRequest(t, "/api/admin/import-content", "file", "demo.zip", zipData, adminToken)
	if status != http.StatusOK {
		t.Fatalf("import failed: %d %v", status, resp)
	}
	if int(resp["courses"].(float64)) < 1 || int(resp["chapters"].(float64)) < 1 {
		t.Fatalf("unexpected import result: %v", resp)
	}

	status, _ = env.multipartRequest(t, "/api/admin/import-content", "file", "broken.zip", []byte("not a zip"), adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid zip, got %d", status)
	}
}

func TestAdminFiltersAndBatchOperations(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))

	var courseIDs []int
	for _, slug := range []string{"batch-a", "batch-b"} {
		status, resp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
			"category_id": categoryID, "title": "批量课程 " + slug, "slug": slug, "status": "draft",
		}, adminToken)
		if status != http.StatusCreated {
			t.Fatalf("create course %s failed: %d %v", slug, status, resp)
		}
		courseIDs = append(courseIDs, int(resp["course"].(map[string]any)["id"].(float64)))
	}

	status, resp := env.request(t, http.MethodGet, "/api/admin/courses?status=draft&keyword=batch-a&category_id="+itoa(categoryID), nil, adminToken)
	if status != http.StatusOK || int(resp["total"].(float64)) != 1 {
		t.Fatalf("unexpected filtered courses: %d %v", status, resp)
	}

	status, resp = env.request(t, http.MethodPost, "/api/admin/batch/courses", map[string]any{
		"ids": courseIDs, "action": "publish",
	}, adminToken)
	if status != http.StatusOK || int(resp["affected"].(float64)) != 2 {
		t.Fatalf("batch publish failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/admin/batch/courses", map[string]any{
		"ids": courseIDs, "action": "delete",
	}, adminToken)
	if status != http.StatusOK || int(resp["affected"].(float64)) != 2 {
		t.Fatalf("batch delete failed: %d %v", status, resp)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/batch/courses", map[string]any{"ids": courseIDs, "action": "unknown"}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown batch action, got %d", status)
	}

	_, courseResp := env.request(t, http.MethodGet, "/api/courses/demo", nil, "")
	demoCourseID := int(courseResp["course"].(map[string]any)["id"].(float64))
	var chapterIDs []int
	for _, slug := range []string{"batch-ch-1", "batch-ch-2"} {
		status, resp := env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(demoCourseID)+"/chapters", map[string]any{
			"title": "批量章节 " + slug, "slug": slug, "status": "draft",
		}, adminToken)
		if status != http.StatusCreated {
			t.Fatalf("create chapter failed: %d %v", status, resp)
		}
		chapterIDs = append(chapterIDs, int(resp["chapter"].(map[string]any)["id"].(float64)))
	}
	status, resp = env.request(t, http.MethodGet, "/api/admin/courses/"+itoa(demoCourseID)+"/chapters?status=draft&keyword=batch-ch", nil, adminToken)
	if status != http.StatusOK || len(resp["items"].([]any)) != 2 {
		t.Fatalf("unexpected filtered chapters: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/admin/batch/chapters", map[string]any{
		"ids": chapterIDs, "action": "publish",
	}, adminToken)
	if status != http.StatusOK || int(resp["affected"].(float64)) != 2 {
		t.Fatalf("batch publish chapters failed: %d %v", status, resp)
	}
	status, resp = env.request(t, http.MethodPost, "/api/admin/batch/chapters", map[string]any{
		"ids": chapterIDs, "action": "delete",
	}, adminToken)
	if status != http.StatusOK || int(resp["affected"].(float64)) != 2 {
		t.Fatalf("batch delete chapters failed: %d %v", status, resp)
	}
}
