package handlers_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"baldsquad/server/internal/models"
)

func (e *testEnv) uploadImage(t *testing.T, path, token, filename string, data []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write image: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func makeTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: uint8((x + y) % 256), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestHomeAndCategoriesCacheInvalidation(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	status, home := env.request(t, http.MethodGet, "/api/home", nil, "")
	if status != http.StatusOK {
		t.Fatalf("home failed: %d %v", status, home)
	}
	before := int(home["stats"].(map[string]any)["courses"].(float64))
	categoryID := uint(home["categories"].([]any)[0].(map[string]any)["id"].(float64))

	// Bypass admin API: the response stays cached until a write invalidates it.
	if err := env.db.Create(&models.Course{
		CategoryID: categoryID, Title: "缓存测试课程", Slug: "cache-test-course", Status: "published",
	}).Error; err != nil {
		t.Fatalf("create course: %v", err)
	}
	_, cached := env.request(t, http.MethodGet, "/api/home", nil, "")
	if got := int(cached["stats"].(map[string]any)["courses"].(float64)); got != before {
		t.Fatalf("expected cached home payload (%d courses), got %d", before, got)
	}
	_, catsCached := env.request(t, http.MethodGet, "/api/categories", nil, "")
	if len(catsCached["items"].([]any)) != len(home["categories"].([]any)) {
		t.Fatalf("expected cached categories")
	}

	// Any successful admin write clears cached public responses.
	status, _ = env.request(t, http.MethodPost, "/api/admin/categories", map[string]any{
		"name": "缓存清理分类", "slug": "cache-clear",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create category failed: %d", status)
	}
	_, refreshed := env.request(t, http.MethodGet, "/api/home", nil, "")
	if got := int(refreshed["stats"].(map[string]any)["courses"].(float64)); got != before+1 {
		t.Fatalf("expected home cache invalidated, got %d courses (want %d)", got, before+1)
	}
	// Failed admin writes must keep the cache (no invalidation needed).
	status, _ = env.request(t, http.MethodPost, "/api/admin/categories", map[string]any{
		"name": "", "slug": "bad",
	}, adminToken)
	if status != http.StatusBadRequest {
		t.Fatalf("expected validation failure, got %d", status)
	}
}

func TestSitemapEndpoint(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)

	_, cats := env.request(t, http.MethodGet, "/api/admin/categories", nil, adminToken)
	categoryID := int(cats["items"].([]any)[0].(map[string]any)["id"].(float64))
	status, courseResp := env.request(t, http.MethodPost, "/api/admin/courses", map[string]any{
		"category_id": categoryID, "title": "站点地图课程", "slug": "sitemap-course", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create course failed: %d %v", status, courseResp)
	}
	status, _ = env.request(t, http.MethodPost, "/api/admin/courses/"+itoa(courseIDOf(t, courseResp))+"/chapters", map[string]any{
		"title": "站点地图章节", "slug": "sitemap-chapter", "status": "published", "content": "正文",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create chapter failed: %d", status)
	}
	status, pathResp := env.request(t, http.MethodPost, "/api/admin/paths", map[string]any{
		"title": "站点地图路径", "slug": "sitemap-path", "status": "published",
	}, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("create path failed: %d %v", status, pathResp)
	}

	status, resp := env.request(t, http.MethodGet, "/api/seo/sitemap", nil, "")
	if status != http.StatusOK {
		t.Fatalf("sitemap failed: %d %v", status, resp)
	}
	paths := map[string]bool{}
	for _, item := range resp["items"].([]any) {
		row := item.(map[string]any)
		paths[row["path"].(string)] = true
	}
	for _, want := range []string{"/", "/courses", "/paths", "/course/demo", "/learn/demo/intro", "/course/sitemap-course", "/learn/sitemap-course/sitemap-chapter", "/path/sitemap-path", "/category/demo"} {
		if !paths[want] {
			t.Errorf("expected sitemap to contain %q, got %v", want, paths)
		}
	}
	if paths["/learn/sitemap-course/sitemap-chapter"] {
		for _, item := range resp["items"].([]any) {
			row := item.(map[string]any)
			if row["path"] == "/learn/sitemap-course/sitemap-chapter" {
				if _, ok := row["lastmod"]; !ok || row["lastmod"] == "" {
					t.Errorf("expected lastmod for chapter entry, got %v", row)
				}
			}
		}
	}
}

func courseIDOf(t *testing.T, resp map[string]any) int {
	t.Helper()
	return int(resp["course"].(map[string]any)["id"].(float64))
}

func TestImageCompressionAndCDN(t *testing.T) {
	env := setupTestEnv(t)
	adminToken := env.loginAdmin(t)
	env.cfg.ImageMaxWidth = 400
	env.cfg.ImageQuality = 80

	// Oversized PNG is downscaled to the configured max width.
	big := makeTestPNG(t, 800, 200)
	status, resp := env.uploadImage(t, "/api/admin/uploads", adminToken, "big.png", big)
	if status != http.StatusCreated {
		t.Fatalf("upload big png failed: %d %v", status, resp)
	}
	filename := resp["filename"].(string)
	stored, err := os.ReadFile(filepath.Join(env.cfg.UploadDir, filename))
	if err != nil {
		t.Fatalf("read stored image: %v", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || format != "png" {
		t.Fatalf("decode stored image: %v format=%s", err, format)
	}
	if cfg.Width != 400 || cfg.Height != 100 {
		t.Fatalf("expected resized 400x100, got %dx%d", cfg.Width, cfg.Height)
	}

	// Small images keep their original dimensions.
	small := makeTestPNG(t, 120, 60)
	status, resp = env.uploadImage(t, "/api/admin/uploads", adminToken, "small.png", small)
	if status != http.StatusCreated {
		t.Fatalf("upload small png failed: %d %v", status, resp)
	}
	stored, err = os.ReadFile(filepath.Join(env.cfg.UploadDir, resp["filename"].(string)))
	if err != nil {
		t.Fatalf("read small image: %v", err)
	}
	cfg, _, err = image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || cfg.Width != 120 || cfg.Height != 60 {
		t.Fatalf("expected original 120x60, got %dx%d (%v)", cfg.Width, cfg.Height, err)
	}

	// CDN_BASE_URL prefixes returned upload URLs.
	env.cfg.CDNBaseURL = "https://cdn.example.com/"
	url, status := env.uploadAvatar(t, adminToken)
	if status != http.StatusCreated {
		t.Fatalf("avatar upload failed: %d", status)
	}
	if !strings.HasPrefix(url, "https://cdn.example.com/api/uploads/") {
		t.Fatalf("expected CDN prefixed url, got %q", url)
	}
}
