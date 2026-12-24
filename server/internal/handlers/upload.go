package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	imageExtByType = map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}
	uploadNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
)

func (h *Handler) uploadDir() string {
	if h.Cfg != nil && strings.TrimSpace(h.Cfg.UploadDir) != "" {
		return h.Cfg.UploadDir
	}
	return "uploads"
}

func (h *Handler) uploadMaxBytes() int64 {
	mb := 5
	if h.Cfg != nil && h.Cfg.UploadMaxMB > 0 {
		mb = h.Cfg.UploadMaxMB
	}
	return int64(mb) << 20
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%x", os.Getpid())
	}
	return hex.EncodeToString(buf)
}

// uploadURL returns the public URL for a stored upload, optionally prefixed with CDN_BASE_URL.
func (h *Handler) uploadURL(name string) string {
	path := "/api/uploads/" + name
	if h.Cfg != nil {
		if base := strings.TrimRight(strings.TrimSpace(h.Cfg.CDNBaseURL), "/"); base != "" {
			return base + path
		}
	}
	return path
}

// storeUploadedImage validates, compresses (JPEG/PNG) and stores the multipart
// "file" image under UploadDir. On failure it writes the error response and
// returns ok=false.
func (h *Handler) storeUploadedImage(c *gin.Context) (url, name string, size int64, contentType string, ok bool) {
	maxBytes := h.uploadMaxBytes()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+(1<<20))

	header, err := c.FormFile("file")
	if err != nil {
		badRequest(c, "请选择要上传的图片（表单字段名为 file）")
		return "", "", 0, "", false
	}
	if header.Size <= 0 || header.Size > maxBytes {
		badRequest(c, fmt.Sprintf("图片大小不能超过 %d MB", maxBytes>>20))
		return "", "", 0, "", false
	}
	src, err := header.Open()
	if err != nil {
		fail(c, http.StatusInternalServerError, "读取上传文件失败")
		return "", "", 0, "", false
	}
	defer src.Close()

	data, readErr := io.ReadAll(io.LimitReader(src, maxBytes+1))
	if readErr != nil {
		badRequest(c, "读取上传文件失败")
		return "", "", 0, "", false
	}
	if len(data) == 0 || int64(len(data)) > maxBytes {
		badRequest(c, fmt.Sprintf("图片大小不能超过 %d MB", maxBytes>>20))
		return "", "", 0, "", false
	}
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	contentType = http.DetectContentType(head)
	ext, allowed := imageExtByType[contentType]
	if !allowed {
		badRequest(c, "仅支持 JPG / PNG / GIF / WebP 图片")
		return "", "", 0, "", false
	}

	maxWidth, quality := 1600, 82
	if h.Cfg != nil {
		if h.Cfg.ImageMaxWidth > 0 {
			maxWidth = h.Cfg.ImageMaxWidth
		}
		if h.Cfg.ImageQuality > 0 {
			quality = h.Cfg.ImageQuality
		}
	}
	data, contentType = compressImage(data, contentType, maxWidth, quality)

	dir := h.uploadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(c, http.StatusInternalServerError, "创建上传目录失败")
		return "", "", 0, "", false
	}
	tmp, err := os.CreateTemp(dir, "upload-*.tmp")
	if err != nil {
		fail(c, http.StatusInternalServerError, "保存图片失败")
		return "", "", 0, "", false
	}
	tmpPath := tmp.Name()
	written, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		fail(c, http.StatusInternalServerError, "保存图片失败")
		return "", "", 0, "", false
	}

	name = randomHex(16) + ext
	dest := filepath.Join(dir, name)
	if err := os.Rename(tmpPath, dest); err != nil {
		_ = os.Remove(tmpPath)
		fail(c, http.StatusInternalServerError, "保存图片失败")
		return "", "", 0, "", false
	}
	return h.uploadURL(name), name, int64(written), contentType, true
}

// AdminUploadImage stores an uploaded image under UploadDir and returns its public URL.
func (h *Handler) AdminUploadImage(c *gin.Context) {
	url, name, size, contentType, ok := h.storeUploadedImage(c)
	if !ok {
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"url":          url,
		"filename":     name,
		"size":         size,
		"content_type": contentType,
	})
}

// ServeUpload serves uploaded images with long-lived caching.
func (h *Handler) ServeUpload(c *gin.Context) {
	name := c.Param("name")
	if !uploadNamePattern.MatchString(name) || strings.Contains(name, "..") {
		fail(c, http.StatusNotFound, "文件不存在")
		return
	}
	path := filepath.Join(h.uploadDir(), name)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		fail(c, http.StatusNotFound, "文件不存在")
		return
	}
	c.Header("Cache-Control", "public, max-age=604800, immutable")
	c.File(path)
}
