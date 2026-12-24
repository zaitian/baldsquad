package handlers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

const (
	maxImportBytes    = 20 << 20
	maxImportFileSize = 2 << 20
	maxImportFiles    = 500
)

type exportChapterMeta struct {
	Title   string            `yaml:"title"`
	Summary string            `yaml:"summary,omitempty"`
	Order   int               `yaml:"order,omitempty"`
	Quiz    []syncer.QuizMeta `yaml:"quiz,omitempty"`
}

// AdminExportCourse exports a single course as a zip package that mirrors the content directory layout.
func (h *Handler) AdminExportCourse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.Preload("Category").First(&course, id).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	if !h.requireCourseAccess(c, &course) {
		return
	}
	if course.Category.ID == 0 {
		badRequest(c, "课程缺少所属分类，无法导出")
		return
	}
	var chapters []models.Chapter
	h.DB.Where("course_id = ?", course.ID).Order("sort asc, id asc").Find(&chapters)

	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	writeFile := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}

	catYAML, err := yaml.Marshal(syncer.CategoryMeta{
		Name:        course.Category.Name,
		Icon:        course.Category.Icon,
		Description: course.Category.Description,
		Sort:        course.Category.Sort,
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "导出分类信息失败")
		return
	}
	if err := writeFile(course.Category.Slug+"/category.yaml", catYAML); err != nil {
		fail(c, http.StatusInternalServerError, "生成导出包失败")
		return
	}

	courseYAML, err := yaml.Marshal(syncer.CourseMeta{
		Title:   course.Title,
		Summary: course.Summary,
		Cover:   course.Cover,
		Level:   course.Level,
		Tags:    splitTags(course.Tags),
		Sort:    course.Sort,
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "导出课程信息失败")
		return
	}
	if err := writeFile(course.Category.Slug+"/"+course.Slug+"/course.yaml", courseYAML); err != nil {
		fail(c, http.StatusInternalServerError, "生成导出包失败")
		return
	}

	for i, chapter := range chapters {
		quizzes, err := loadVersionQuizzes(h.DB, chapter.ID)
		if err != nil {
			fail(c, http.StatusInternalServerError, "导出章节题目失败")
			return
		}
		meta := exportChapterMeta{
			Title:   chapter.Title,
			Summary: chapter.Summary,
			Order:   chapter.Sort,
		}
		for _, q := range quizzes {
			meta.Quiz = append(meta.Quiz, syncer.QuizMeta{
				Question: q.Question, Options: q.Options, Answer: q.Answer, Explanation: q.Explanation,
			})
		}
		fm, err := yaml.Marshal(meta)
		if err != nil {
			fail(c, http.StatusInternalServerError, "导出章节信息失败")
			return
		}
		var sb strings.Builder
		sb.WriteString("---\n")
		sb.Write(fm)
		sb.WriteString("---\n\n")
		sb.WriteString(chapter.Content)
		if !strings.HasSuffix(chapter.Content, "\n") {
			sb.WriteString("\n")
		}
		fileName := fmt.Sprintf("%s/%s/%02d-%s.md", course.Category.Slug, course.Slug, i+1, chapter.Slug)
		if err := writeFile(fileName, []byte(sb.String())); err != nil {
			fail(c, http.StatusInternalServerError, "生成导出包失败")
			return
		}
	}
	if err := zw.Close(); err != nil {
		fail(c, http.StatusInternalServerError, "生成导出包失败")
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, course.Slug))
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}

// AdminImportContent imports a zip package (same layout as the content directory) and syncs it.
func (h *Handler) AdminImportContent(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes+(1<<20))
	header, err := c.FormFile("file")
	if err != nil {
		badRequest(c, "请选择要导入的 zip 包（表单字段名为 file）")
		return
	}
	if header.Size <= 0 || header.Size > maxImportBytes {
		badRequest(c, "导入包大小不能超过 20 MB")
		return
	}
	src, err := header.Open()
	if err != nil {
		fail(c, http.StatusInternalServerError, "读取导入包失败")
		return
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, maxImportBytes+1))
	if err != nil || len(data) > maxImportBytes {
		badRequest(c, "导入包大小不能超过 20 MB")
		return
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		badRequest(c, "无法解析 zip 文件，请确认上传的是有效的 .zip 压缩包")
		return
	}
	if len(zr.File) > maxImportFiles {
		badRequest(c, fmt.Sprintf("压缩包内文件数量不能超过 %d 个", maxImportFiles))
		return
	}

	tmpDir, err := os.MkdirTemp("", "baldsquad-import-*")
	if err != nil {
		fail(c, http.StatusInternalServerError, "创建导入临时目录失败")
		return
	}
	defer os.RemoveAll(tmpDir)

	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(strings.TrimPrefix(filepath.ToSlash(zf.Name), "/"))
		if strings.HasPrefix(name, "__MACOSX/") || strings.HasSuffix(name, ".DS_Store") {
			continue
		}
		if name == "." || name == ".." || strings.HasPrefix(name, "../") || strings.Contains(name, "\x00") {
			badRequest(c, "压缩包包含非法路径")
			return
		}
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".yaml") && !strings.HasSuffix(lower, ".yml") {
			continue
		}
		if zf.UncompressedSize64 > maxImportFileSize {
			badRequest(c, fmt.Sprintf("文件 %s 超过 2 MB 限制", name))
			return
		}
		dest := filepath.Join(tmpDir, filepath.FromSlash(name))
		rel, err := filepath.Rel(tmpDir, dest)
		if err != nil || strings.HasPrefix(rel, "..") {
			badRequest(c, "压缩包包含非法路径")
			return
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fail(c, http.StatusInternalServerError, "解压导入包失败")
			return
		}
		rc, err := zf.Open()
		if err != nil {
			badRequest(c, "解压导入包失败")
			return
		}
		content, readErr := io.ReadAll(io.LimitReader(rc, maxImportFileSize+1))
		_ = rc.Close()
		if readErr != nil || len(content) > maxImportFileSize {
			badRequest(c, fmt.Sprintf("文件 %s 读取失败或超过 2 MB 限制", name))
			return
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			fail(c, http.StatusInternalServerError, "写入导入文件失败")
			return
		}
	}

	res, err := syncer.Sync(h.DB, tmpDir)
	if err != nil {
		fail(c, http.StatusInternalServerError, "导入同步失败: "+err.Error())
		return
	}
	if res.Categories == 0 && res.Courses == 0 && res.Chapters == 0 {
		badRequest(c, "压缩包中没有找到有效的课程内容，请确认包含 <分类>/category.yaml 与 <分类>/<课程>/course.yaml")
		return
	}
	c.JSON(http.StatusOK, res)
}
