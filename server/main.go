package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/handlers"
	"baldsquad/server/internal/middleware"
	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

func setupLogger() {
	level := slog.LevelInfo
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL"))) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func main() {
	setupLogger()
	cfg, err := config.Load()
	if err != nil {
		fatal("配置校验失败", "error", err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		fatal("数据库初始化失败", "error", err)
	}

	var admin models.User
	if err := db.Where("username = ?", cfg.AdminUser).First(&admin).Error; err != nil {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.DefaultCost)
		if hashErr != nil {
			fatal("管理员密码初始化失败", "error", hashErr)
		}
		admin = models.User{
			Username:           cfg.AdminUser,
			Email:              cfg.AdminUser + "@baldsquad.local",
			PasswordHash:       string(hash),
			Role:               "admin",
			Status:             "active",
			TokenVersion:       1,
			MustChangePassword: cfg.AdminPass == config.DefaultAdminPass,
		}
		if createErr := db.Create(&admin).Error; createErr != nil {
			fatal("管理员账号创建失败", "error", createErr)
		}
		if cfg.AdminPass == config.DefaultAdminPass {
			slog.Warn("已创建管理员账号（当前为默认密码，请登录后立即修改）", "username", cfg.AdminUser)
		} else {
			slog.Info("已创建管理员账号", "username", cfg.AdminUser)
		}
	}

	if _, statErr := os.Stat(cfg.ContentDir); statErr == nil {
		if res, syncErr := syncer.Sync(db, cfg.ContentDir); syncErr != nil {
			slog.Error("内容同步失败", "error", syncErr)
		} else {
			slog.Info("内容同步完成",
				"categories", res.Categories,
				"courses", res.Courses,
				"chapters", res.Chapters,
				"quizzes", res.Quizzes,
			)
			for _, e := range res.Errors {
				slog.Warn("内容同步警告", "detail", e)
			}
		}
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	database.SeedDefaultPaths(db)
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.AccessLog(), middleware.Recovery(), corsMiddleware())
	handlers.RegisterRoutes(r, db, cfg)

	addr := ":" + cfg.Port
	slog.Info("BaldSquad API 服务启动", "addr", addr, "env", cfg.AppEnv)
	if err := r.Run(addr); err != nil {
		fatal("服务启动失败", "error", err)
	}
}
