package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

// AuditAdmin records successful mutating requests made through the admin API.
func AuditAdmin(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Request.Method == "GET" || c.Request.Method == "OPTIONS" {
			return
		}
		if c.Writer.Status() >= 400 {
			return
		}
		user := CurrentUser(c)
		if user == nil {
			return
		}
		_ = db.Create(&models.AdminLog{
			UserID:   user.ID,
			Username: user.Username,
			Method:   c.Request.Method,
			Path:     c.FullPath(),
			Status:   c.Writer.Status(),
			IP:       c.ClientIP(),
		}).Error
	}
}
