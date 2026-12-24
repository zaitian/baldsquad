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
	api.Use(middleware.OptionalAuth(cfg.JWTSecret, db))

	api.GET("/health", h.Health)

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
	api.GET("/uploads/:name", h.ServeUpload)

	api.POST("/analytics/pageview", h.TrackPageView)
	api.POST("/analytics/dwell", h.TrackDwell)
	api.POST("/analytics/quiz-start", h.TrackQuizStart)

	admin := api.Group("/admin", middleware.RequireAuth(), middleware.RequireAdmin(), middleware.AuditAdmin(db), h.ContentCacheInvalidator())
	{
		admin.GET("/stats", h.AdminStats)

		admin.GET("/categories", h.AdminListCategories)
		admin.POST("/categories", h.AdminCreateCategory)
		admin.PUT("/categories/:id", h.AdminUpdateCategory)
		admin.DELETE("/categories/:id", h.AdminDeleteCategory)

		admin.GET("/courses", h.AdminListCourses)
		admin.POST("/courses", h.AdminCreateCourse)
		admin.PUT("/courses/:id", h.AdminUpdateCourse)
		admin.DELETE("/courses/:id", h.AdminDeleteCourse)
		admin.GET("/courses/:id/chapters", h.AdminListChapters)
		admin.POST("/courses/:id/chapters", h.AdminCreateChapter)
		admin.GET("/courses/:id/export", h.AdminExportCourse)

		admin.GET("/chapters/:id", h.AdminGetChapter)
		admin.PUT("/chapters/:id", h.AdminUpdateChapter)
		admin.DELETE("/chapters/:id", h.AdminDeleteChapter)
		admin.PUT("/chapters/:id/quizzes", h.AdminSetQuizzes)
		admin.GET("/chapters/:id/versions", h.AdminListChapterVersions)
		admin.GET("/chapters/:id/versions/:vid", h.AdminGetChapterVersion)
		admin.POST("/chapters/:id/versions/:vid/restore", h.AdminRestoreChapterVersion)

		admin.POST("/batch/courses", h.AdminBatchCourses)
		admin.POST("/batch/chapters", h.AdminBatchChapters)

		admin.POST("/uploads", h.AdminUploadImage)
		admin.POST("/import-content", h.AdminImportContent)

		admin.GET("/comments", h.AdminListComments)
		admin.PUT("/comments/:id/status", h.AdminUpdateCommentStatus)
		admin.DELETE("/comments/:id", h.AdminDeleteComment)

		admin.GET("/users", h.AdminListUsers)
		admin.PUT("/users/:id", h.AdminUpdateUser)

		admin.POST("/sync-content", h.AdminSyncContent)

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
