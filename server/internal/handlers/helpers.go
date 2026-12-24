package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/middleware"
	"baldsquad/server/internal/models"
	"baldsquad/server/internal/runner"
)

type Handler struct {
	DB         *gorm.DB
	Cfg        *config.Config
	loginGuard *middleware.LoginGuard
	Runner     runner.Runner
	RunQueue   *runner.Dispatcher
	sensitive  *sensitiveFilter
	cache      *responseCache
	UseFTS     bool
}

func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	concurrency := cfg.RunConcurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	codeRunner := runner.New(runner.Options{
		Mode:        cfg.RunnerMode,
		MemoryMB:    cfg.RunnerMemoryMB,
		CPUs:        cfg.RunnerCPUs,
		PidsLimit:   cfg.RunnerPidsLimit,
		Network:     cfg.RunnerNetwork,
		ImagePrefix: cfg.RunnerImagePrefix,
	})
	queueSize := cfg.RunQueueSize
	if queueSize <= 0 {
		queueSize = 16
	}
	queueTimeout := cfg.RunQueueTimeout
	if queueTimeout <= 0 {
		queueTimeout = 10 * time.Second
	}
	cacheTTL := time.Duration(cfg.CacheTTLSeconds) * time.Second
	if cfg.CacheTTLSeconds <= 0 {
		cacheTTL = 30 * time.Second
	}
	h := &Handler{
		DB:         db,
		Cfg:        cfg,
		loginGuard: middleware.NewLoginGuard(5, 5*time.Minute),
		Runner:     codeRunner,
		RunQueue:   runner.NewDispatcher(codeRunner, concurrency, queueSize, queueTimeout),
		sensitive:  newSensitiveFilter(cfg),
		cache:      newResponseCache(cacheTTL),
		UseFTS:     database.IsSQLite(cfg),
	}
	if cfg.WebhookWorkerEnabled {
		h.startWebhookWorker()
	}
	return h
}

func fail(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func badRequest(c *gin.Context, msg string) {
	fail(c, http.StatusBadRequest, msg)
}

func currentUser(c *gin.Context) *models.User {
	return middleware.CurrentUser(c)
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		badRequest(c, "请求参数格式不正确")
		return false
	}
	return true
}

func splitTags(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '|' || r == ';'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func quizOptions(q models.Quiz) []string {
	var options []string
	if err := json.Unmarshal([]byte(q.OptionsJSON), &options); err != nil {
		return []string{}
	}
	return options
}

func publicUser(u models.User) gin.H {
	return gin.H{
		"id":       u.ID,
		"username": u.Username,
		"avatar":   u.Avatar,
		"role":     u.Role,
	}
}

func pageParams(c *gin.Context, defaultSize int) (page, pageSize, offset int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultSize)))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = defaultSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

func courseCard(course models.Course, chapterCount int64) gin.H {
	return gin.H{
		"id":            course.ID,
		"title":         course.Title,
		"slug":          course.Slug,
		"summary":       course.Summary,
		"cover":         course.Cover,
		"level":         course.Level,
		"tags":          splitTags(course.Tags),
		"sort":          course.Sort,
		"status":        course.Status,
		"chapter_count": chapterCount,
		"category": gin.H{
			"id":   course.Category.ID,
			"name": course.Category.Name,
			"slug": course.Category.Slug,
			"icon": course.Category.Icon,
		},
		"created_at": course.CreatedAt,
		"updated_at": course.UpdatedAt,
	}
}

func isNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
