package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/database"
	"baldsquad/server/internal/handlers"
	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	var admin models.User
	if err := db.Where("username = ?", cfg.AdminUser).First(&admin).Error; err != nil {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(cfg.AdminPass), bcrypt.DefaultCost)
		if hashErr != nil {
			log.Fatalf("管理员密码初始化失败: %v", hashErr)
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
			log.Fatalf("管理员账号创建失败: %v", createErr)
		}
		if cfg.AdminPass == config.DefaultAdminPass {
			log.Printf("已创建管理员账号: %s / %s（当前为默认密码，请登录后立即修改）", cfg.AdminUser, cfg.AdminPass)
		} else {
			log.Printf("已创建管理员账号: %s", cfg.AdminUser)
		}
	}

	if _, statErr := os.Stat(cfg.ContentDir); statErr == nil {
		if res, syncErr := syncer.Sync(db, cfg.ContentDir); syncErr != nil {
			log.Printf("内容同步失败: %v", syncErr)
		} else {
			log.Printf("内容同步完成: 分类 %d, 课程 %d, 章节 %d, 题目 %d", res.Categories, res.Courses, res.Chapters, res.Quizzes)
			for _, e := range res.Errors {
				log.Printf("内容同步警告: %s", e)
			}
		}
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), corsMiddleware())
	handlers.RegisterRoutes(r, db, cfg)

	addr := ":" + cfg.Port
	log.Printf("BaldSquad API 服务启动: http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
