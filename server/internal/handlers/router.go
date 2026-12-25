package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/config"
	"baldsquad/server/internal/middleware"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(db, cfg)
	api := r.Group("/api")
	api.Use(middleware.OptionalAuth(cfg.JWTSecret, db), middleware.RequireAPITokenScope())

	api.GET("/health", h.Health)
	api.GET("/docs", h.PublicDocs)

	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.POST("/auth/logout", middleware.RequireAuth(), h.Logout)
	api.POST("/auth/password", middleware.RequireAuth(), h.ChangePassword)
	api.GET("/auth/me", middleware.RequireAuth(), h.Me)

	api.GET("/home", h.Home)
	api.GET("/categories", h.ListCategories)
	api.GET("/courses", h.ListCourses)
	api.GET("/courses/:slug", h.GetCourse)
	api.GET("/courses/:slug/chapters/:chapterSlug", h.GetChapter)
	api.GET("/search", h.Search)
	api.GET("/search/hot", h.HotSearches)
	api.GET("/paths", h.ListPaths)
	api.GET("/paths/:slug", h.GetPath)
	api.GET("/seo/sitemap", h.Sitemap)
	api.GET("/site/config", h.GetSiteConfig)

	api.POST("/chapters/:id/progress", middleware.RequireAuth(), h.MarkProgress)
	api.GET("/chapters/:id/note", middleware.RequireAuth(), h.GetNote)
	api.POST("/chapters/:id/note", middleware.RequireAuth(), h.SaveNote)
	api.POST("/courses/:id/favorite", middleware.RequireAuth(), h.ToggleFavorite)
	api.POST("/quizzes/submit", h.SubmitQuiz)
	api.GET("/chapters/:id/comments", h.ListComments)
	api.POST("/chapters/:id/comments", middleware.RequireAuth(), h.CreateComment)
	api.DELETE("/comments/:id", middleware.RequireAuth(), h.DeleteComment)
	api.GET("/run/languages", h.RunLanguages)
	api.POST("/run", h.RunCode)
	api.GET("/me/learning", middleware.RequireAuth(), h.MyLearning)
	api.GET("/me/wrong-questions", middleware.RequireAuth(), h.ListWrongQuestions)
	api.DELETE("/me/wrong-questions/:id", middleware.RequireAuth(), h.DeleteWrongQuestion)
	api.GET("/me/notes", middleware.RequireAuth(), h.MyNotes)
	api.GET("/me/notes/export", middleware.RequireAuth(), h.ExportNotes)
	api.GET("/me/calendar", middleware.RequireAuth(), h.MyCalendar)
	api.GET("/me/notifications", middleware.RequireAuth(), h.ListNotifications)
	api.GET("/me/notifications/unread-count", middleware.RequireAuth(), h.UnreadNotificationCount)
	api.POST("/me/notifications/read-all", middleware.RequireAuth(), h.ReadAllNotifications)
	api.POST("/me/notifications/:id/read", middleware.RequireAuth(), h.ReadNotification)
	api.DELETE("/me/notifications/:id", middleware.RequireAuth(), h.DeleteNotification)
	api.PUT("/me/avatar", middleware.RequireAuth(), h.UpdateAvatar)
	api.POST("/me/avatar/upload", middleware.RequireAuth(), h.UploadAvatar)
	api.GET("/me/tokens", middleware.RequireAuth(), h.ListAPITokens)
	api.POST("/me/tokens", middleware.RequireAuth(), h.CreateAPIToken)
	api.DELETE("/me/tokens/:id", middleware.RequireAuth(), h.DeleteAPIToken)
	api.GET("/uploads/:name", h.ServeUpload)

	api.POST("/analytics/pageview", h.TrackPageView)
	api.POST("/analytics/dwell", h.TrackDwell)
	api.POST("/analytics/quiz-start", h.TrackQuizStart)

	// Staff (admin / teacher / assistant) content management routes.
	// Teachers and assistants are scoped to the courses they own and cannot publish chapters directly.
	staff := api.Group("/admin", middleware.RequireAuth(), middleware.RequireStaff(), middleware.AuditAdmin(db), h.ContentCacheInvalidator())
	{
		staff.GET("/categories", h.AdminListCategories)
		staff.GET("/courses", h.AdminListCourses)
		staff.POST("/courses", h.AdminCreateCourse)
		staff.PUT("/courses/:id", h.AdminUpdateCourse)
		staff.DELETE("/courses/:id", h.AdminDeleteCourse)
		staff.GET("/courses/:id/chapters", h.AdminListChapters)
		staff.POST("/courses/:id/chapters", h.AdminCreateChapter)
		staff.GET("/courses/:id/export", h.AdminExportCourse)

		staff.GET("/chapters/:id", h.AdminGetChapter)
		staff.PUT("/chapters/:id", h.AdminUpdateChapter)
		staff.DELETE("/chapters/:id", h.AdminDeleteChapter)
		staff.PUT("/chapters/:id/quizzes", h.AdminSetQuizzes)
		staff.GET("/chapters/:id/versions", h.AdminListChapterVersions)
		staff.GET("/chapters/:id/versions/:vid", h.AdminGetChapterVersion)
		staff.POST("/chapters/:id/versions/:vid/restore", h.AdminRestoreChapterVersion)

		staff.POST("/uploads", h.AdminUploadImage)
	}

	admin := api.Group("/admin", middleware.RequireAuth(), middleware.RequireAdmin(), middleware.AuditAdmin(db), h.ContentCacheInvalidator())
	{
		admin.GET("/stats", h.AdminStats)

		admin.POST("/categories", h.AdminCreateCategory)
		admin.PUT("/categories/:id", h.AdminUpdateCategory)
		admin.DELETE("/categories/:id", h.AdminDeleteCategory)

		admin.POST("/batch/courses", h.AdminBatchCourses)
		admin.POST("/batch/chapters", h.AdminBatchChapters)

		admin.POST("/import-content", h.AdminImportContent)

		admin.GET("/comments", h.AdminListComments)
		admin.PUT("/comments/:id/status", h.AdminUpdateCommentStatus)
		admin.DELETE("/comments/:id", h.AdminDeleteComment)

		admin.GET("/users", h.AdminListUsers)
		admin.PUT("/users/:id", h.AdminUpdateUser)
		admin.GET("/teachers", h.AdminListTeachers)

		admin.POST("/sync-content", h.AdminSyncContent)

		admin.GET("/review/chapters", h.AdminReviewChapters)
		admin.POST("/review/chapters/:id/approve", h.AdminApproveChapter)
		admin.POST("/review/chapters/:id/reject", h.AdminRejectChapter)

		admin.GET("/site/config", h.AdminGetSiteConfig)
		admin.PUT("/site/config", h.AdminUpdateSiteConfig)

		admin.GET("/webhooks", h.AdminListWebhooks)
		admin.POST("/webhooks", h.AdminCreateWebhook)
		admin.PUT("/webhooks/:id", h.AdminUpdateWebhook)
		admin.DELETE("/webhooks/:id", h.AdminDeleteWebhook)
		admin.POST("/webhooks/:id/test", h.AdminTestWebhook)
		admin.GET("/webhooks/:id/deliveries", h.AdminListWebhookDeliveries)
		admin.POST("/webhooks/:id/deliveries/:did/retry", h.AdminRetryWebhookDelivery)

		admin.GET("/paths", h.AdminListPaths)
		admin.POST("/paths", h.AdminCreatePath)
		admin.GET("/paths/:id", h.AdminGetPath)
		admin.PUT("/paths/:id", h.AdminUpdatePath)
		admin.DELETE("/paths/:id", h.AdminDeletePath)
		admin.PUT("/paths/:id/courses", h.AdminSetPathCourses)

		admin.GET("/runs", h.AdminListRuns)
		admin.GET("/runs/stats", h.AdminRunStats)

		admin.GET("/analytics/overview", h.AdminAnalyticsOverview)
		admin.GET("/analytics/content", h.AdminAnalyticsContent)
		admin.GET("/analytics/export", h.AdminAnalyticsExport)
	}
}
