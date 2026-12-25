package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/syncer"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,119}$`)

func (h *Handler) AdminStats(c *gin.Context) {
	var stats struct {
		Users        int64 `json:"users"`
		Courses      int64 `json:"courses"`
		Chapters     int64 `json:"chapters"`
		Comments     int64 `json:"comments"`
		Runs         int64 `json:"runs"`
		QuizAttempts int64 `json:"quiz_attempts"`
		Favorites    int64 `json:"favorites"`
		Completed    int64 `json:"completed"`
	}
	h.DB.Model(&models.User{}).Count(&stats.Users)
	h.DB.Model(&models.Course{}).Count(&stats.Courses)
	h.DB.Model(&models.Chapter{}).Count(&stats.Chapters)
	h.DB.Model(&models.Comment{}).Count(&stats.Comments)
	h.DB.Model(&models.RunRecord{}).Count(&stats.Runs)
	h.DB.Model(&models.QuizAttempt{}).Count(&stats.QuizAttempts)
	h.DB.Model(&models.Favorite{}).Count(&stats.Favorites)
	h.DB.Model(&models.Progress{}).Where("completed = ?", true).Count(&stats.Completed)

	popular := make([]gin.H, 0)
	var rows []struct {
		CourseID uint
		Count    int64
	}
	h.DB.Table("progresses").
		Select("chapters.course_id AS course_id, COUNT(*) AS count").
		Joins("JOIN chapters ON chapters.id = progresses.chapter_id").
		Where("progresses.completed = ?", true).
		Group("chapters.course_id").
		Order("count DESC").
		Limit(5).
		Scan(&rows)
	for _, row := range rows {
		var course models.Course
		if err := h.DB.First(&course, row.CourseID).Error; err == nil {
			popular = append(popular, gin.H{"id": course.ID, "title": course.Title, "slug": course.Slug, "completed": row.Count})
		}
	}

	recentUsers := make([]gin.H, 0)
	var users []models.User
	h.DB.Order("created_at desc").Limit(5).Find(&users)
	for _, u := range users {
		recentUsers = append(recentUsers, gin.H{
			"id":         u.ID,
			"username":   u.Username,
			"role":       u.Role,
			"created_at": u.CreatedAt,
		})
	}

	recentComments := make([]gin.H, 0)
	var comments []models.Comment
	h.DB.Preload("User").Order("created_at desc").Limit(5).Find(&comments)
	for i := range comments {
		row := commentRow(&comments[i])
		var chapter models.Chapter
		if err := h.DB.First(&chapter, comments[i].ChapterID).Error; err == nil {
			row["chapter_title"] = chapter.Title
		}
		recentComments = append(recentComments, row)
	}

	c.JSON(http.StatusOK, gin.H{
		"stats":           stats,
		"popular_courses": popular,
		"recent_users":    recentUsers,
		"recent_comments": recentComments,
	})
}

// ---------- Categories ----------

type categoryRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

func (h *Handler) AdminListCategories(c *gin.Context) {
	var categories []models.Category
	h.DB.Order("sort asc, id asc").Find(&categories)
	items := make([]gin.H, 0, len(categories))
	for _, cat := range categories {
		var count int64
		h.DB.Model(&models.Course{}).Where("category_id = ?", cat.ID).Count(&count)
		items = append(items, gin.H{
			"id":           cat.ID,
			"name":         cat.Name,
			"slug":         cat.Slug,
			"icon":         cat.Icon,
			"description":  cat.Description,
			"sort":         cat.Sort,
			"course_count": count,
			"created_at":   cat.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func validateCategoryReq(req *categoryRequest, selfID uint, db *gorm.DB) string {
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Icon = strings.TrimSpace(req.Icon)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		return "分类名称不能为空"
	}
	if !slugPattern.MatchString(req.Slug) {
		return "Slug 只能包含小写字母、数字和短横线"
	}
	var count int64
	query := db.Model(&models.Category{}).Where("slug = ?", req.Slug)
	if selfID > 0 {
		query = query.Where("id <> ?", selfID)
	}
	query.Count(&count)
	if count > 0 {
		return "分类 Slug 已存在"
	}
	return ""
}

func (h *Handler) AdminCreateCategory(c *gin.Context) {
	var req categoryRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := validateCategoryReq(&req, 0, h.DB); msg != "" {
		badRequest(c, msg)
		return
	}
	cat := models.Category{Name: req.Name, Slug: req.Slug, Icon: req.Icon, Description: req.Description, Sort: req.Sort}
	if err := h.DB.Create(&cat).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建分类失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"category": cat})
}

func (h *Handler) AdminUpdateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "分类 ID 不正确")
		return
	}
	var cat models.Category
	if err := h.DB.First(&cat, id).Error; err != nil {
		fail(c, http.StatusNotFound, "分类不存在")
		return
	}
	var req categoryRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := validateCategoryReq(&req, cat.ID, h.DB); msg != "" {
		badRequest(c, msg)
		return
	}
	if err := h.DB.Model(&cat).Updates(map[string]any{
		"name": req.Name, "slug": req.Slug, "icon": req.Icon, "description": req.Description, "sort": req.Sort,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新分类失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"category": req})
}

func (h *Handler) AdminDeleteCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "分类 ID 不正确")
		return
	}
	var count int64
	h.DB.Model(&models.Course{}).Where("category_id = ?", id).Count(&count)
	if count > 0 {
		badRequest(c, "该分类下还有课程，请先移除课程")
		return
	}
	if err := h.DB.Delete(&models.Category{}, id).Error; err != nil {
		fail(c, http.StatusInternalServerError, "删除分类失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

// ---------- Courses ----------

type adminCourseRequest struct {
	CategoryID uint   `json:"category_id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Summary    string `json:"summary"`
	Cover      string `json:"cover"`
	Level      string `json:"level"`
	Tags       string `json:"tags"`
	Sort       int    `json:"sort"`
	Status     string `json:"status"`
	OwnerID    *uint  `json:"owner_id"`
}

func (h *Handler) normalizeCourseReq(req *adminCourseRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Summary = strings.TrimSpace(req.Summary)
	req.Cover = strings.TrimSpace(req.Cover)
	req.Level = strings.TrimSpace(req.Level)
	req.Tags = strings.TrimSpace(req.Tags)
	req.Status = strings.TrimSpace(req.Status)
	if req.CategoryID == 0 {
		return "请选择所属分类"
	}
	var catCount int64
	h.DB.Model(&models.Category{}).Where("id = ?", req.CategoryID).Count(&catCount)
	if catCount == 0 {
		return "所属分类不存在"
	}
	if req.Title == "" {
		return "课程标题不能为空"
	}
	if !slugPattern.MatchString(req.Slug) {
		return "Slug 只能包含小写字母、数字和短横线"
	}
	if msg := validateCover(req.Cover); msg != "" {
		return msg
	}
	if req.Level == "" {
		req.Level = "beginner"
	}
	if req.Level != "beginner" && req.Level != "intermediate" && req.Level != "advanced" {
		return "难度等级不正确"
	}
	if req.Status == "" {
		req.Status = "published"
	}
	if req.Status != "draft" && req.Status != "published" {
		return "状态不正确"
	}
	return ""
}

func (h *Handler) AdminListCourses(c *gin.Context) {
	user := currentUser(c)
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.Course{})
	if !isAdminUser(user) {
		query = query.Where("owner_id = ?", user.ID)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("(title LIKE ? ESCAPE '\\' OR slug LIKE ? ESCAPE '\\')", like, like)
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if catID, err := strconv.ParseUint(strings.TrimSpace(c.Query("category_id")), 10, 64); err == nil && catID > 0 {
		query = query.Where("category_id = ?", catID)
	}
	if ownerID, err := strconv.ParseUint(strings.TrimSpace(c.Query("owner_id")), 10, 64); err == nil && ownerID > 0 && isAdminUser(user) {
		query = query.Where("owner_id = ?", ownerID)
	}
	var total int64
	query.Count(&total)
	var courses []models.Course
	query.Preload("Category").Preload("Owner").Order("sort asc, id asc").Offset(offset).Limit(pageSize).Find(&courses)
	items := make([]gin.H, 0, len(courses))
	for _, course := range courses {
		var count int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Count(&count)
		row := courseCard(course, count)
		row["owner_id"] = course.OwnerID
		if course.Owner != nil {
			row["owner"] = gin.H{"id": course.Owner.ID, "username": course.Owner.Username, "role": course.Owner.Role}
		} else {
			row["owner"] = nil
		}
		var pendingReview int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ? AND status = ?", course.ID, "review").Count(&pendingReview)
		row["pending_review_count"] = pendingReview
		items = append(items, row)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) AdminCreateCourse(c *gin.Context) {
	user := currentUser(c)
	var req adminCourseRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizeCourseReq(&req); msg != "" {
		badRequest(c, msg)
		return
	}
	var ownerID *uint
	if isAdminUser(user) {
		resolved, msg := h.resolveOwnerID(req.OwnerID)
		if msg != "" {
			badRequest(c, msg)
			return
		}
		ownerID = resolved
	} else {
		uid := user.ID
		ownerID = &uid
	}
	var existing int64
	h.DB.Model(&models.Course{}).Where("slug = ?", req.Slug).Count(&existing)
	if existing > 0 {
		badRequest(c, "课程 Slug 已存在")
		return
	}
	course := models.Course{
		CategoryID: req.CategoryID, OwnerID: ownerID, Title: req.Title, Slug: req.Slug, Summary: req.Summary,
		Cover: req.Cover, Level: req.Level, Tags: req.Tags, Sort: req.Sort, Status: req.Status,
	}
	if err := h.DB.Create(&course).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建课程失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"course": course})
}

func (h *Handler) AdminUpdateCourse(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.First(&course, id).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	if !h.requireCourseAccess(c, &course) {
		return
	}
	var req adminCourseRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizeCourseReq(&req); msg != "" {
		badRequest(c, msg)
		return
	}
	var existing int64
	h.DB.Model(&models.Course{}).Where("slug = ? AND id <> ?", req.Slug, course.ID).Count(&existing)
	if existing > 0 {
		badRequest(c, "课程 Slug 已存在")
		return
	}
	updates := map[string]any{
		"category_id": req.CategoryID, "title": req.Title, "slug": req.Slug, "summary": req.Summary,
		"cover": req.Cover, "level": req.Level, "tags": req.Tags, "sort": req.Sort, "status": req.Status,
	}
	if isAdminUser(user) && req.OwnerID != nil {
		ownerID, msg := h.resolveOwnerID(req.OwnerID)
		if msg != "" {
			badRequest(c, msg)
			return
		}
		updates["owner_id"] = ownerID
	}
	if err := h.DB.Model(&course).Updates(updates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新课程失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"course": req})
}

func (h *Handler) AdminDeleteCourse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.First(&course, id).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	if !h.requireCourseAccess(c, &course) {
		return
	}
	if err := deleteCourse(h.DB, course); err != nil {
		fail(c, http.StatusInternalServerError, "删除课程失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

// ---------- Chapters & Quizzes ----------

func adminChapterRow(ch models.Chapter, quizCount int64) gin.H {
	return gin.H{
		"id":          ch.ID,
		"course_id":   ch.CourseID,
		"title":       ch.Title,
		"slug":        ch.Slug,
		"summary":     ch.Summary,
		"sort":        ch.Sort,
		"status":      ch.Status,
		"review_note": ch.ReviewNote,
		"reviewed_by": ch.ReviewedBy,
		"reviewed_at": ch.ReviewedAt,
		"source_path": ch.SourcePath,
		"quiz_count":  quizCount,
		"updated_at":  ch.UpdatedAt,
	}
}

func (h *Handler) AdminListChapters(c *gin.Context) {
	courseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.Preload("Category").First(&course, courseID).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	if !h.requireCourseAccess(c, &course) {
		return
	}
	var total int64
	h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Count(&total)

	query := h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID)
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("(title LIKE ? ESCAPE '\\' OR slug LIKE ? ESCAPE '\\')", like, like)
	}
	var chapters []models.Chapter
	query.Order("sort asc, id asc").Find(&chapters)
	items := make([]gin.H, 0, len(chapters))
	for _, ch := range chapters {
		var quizCount int64
		h.DB.Model(&models.Quiz{}).Where("chapter_id = ?", ch.ID).Count(&quizCount)
		items = append(items, adminChapterRow(ch, quizCount))
	}
	c.JSON(http.StatusOK, gin.H{"course": courseCard(course, total), "items": items, "total": total})
}

func (h *Handler) AdminGetChapter(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var course models.Course
	_ = h.DB.Preload("Category").First(&course, chapter.CourseID).Error
	var quizzes []models.Quiz
	h.DB.Where("chapter_id = ?", chapter.ID).Order("sort asc, id asc").Find(&quizzes)
	quizRows := make([]gin.H, 0, len(quizzes))
	for _, q := range quizzes {
		quizRows = append(quizRows, gin.H{
			"id": q.ID, "question": q.Question, "options": quizOptions(q),
			"answer": q.Answer, "explanation": q.Explanation, "sort": q.Sort,
		})
	}
	c.JSON(http.StatusOK, gin.H{"chapter": chapter, "course": courseCard(course, 0), "quizzes": quizRows})
}

type adminChapterRequest struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Summary string `json:"summary"`
	Content string `json:"content"`
	Sort    int    `json:"sort"`
	Status  string `json:"status"`
}

func (h *Handler) normalizeChapterReq(req *adminChapterRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Summary = strings.TrimSpace(req.Summary)
	req.Status = strings.TrimSpace(req.Status)
	if req.Title == "" {
		return "章节标题不能为空"
	}
	if !slugPattern.MatchString(req.Slug) {
		return "Slug 只能包含小写字母、数字和短横线"
	}
	if req.Status != "" && req.Status != "draft" && req.Status != "review" && req.Status != "published" {
		return "状态不正确"
	}
	return ""
}

// resolveChapterStatus applies role rules: teachers/assistants may only save
// chapters as draft or review, while admins can publish directly.
func resolveChapterStatus(user *models.User, requested, current string, creating bool) (string, bool) {
	admin := isAdminUser(user)
	if requested == "published" && !admin {
		return "", false
	}
	if requested != "" {
		return requested, true
	}
	if admin {
		return "published", true
	}
	if creating {
		return "draft", true
	}
	if current == "published" {
		return "review", true
	}
	if current == "" {
		return "draft", true
	}
	return current, true
}

func (h *Handler) AdminCreateChapter(c *gin.Context) {
	user := currentUser(c)
	courseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "课程 ID 不正确")
		return
	}
	var course models.Course
	if err := h.DB.First(&course, courseID).Error; err != nil {
		fail(c, http.StatusNotFound, "课程不存在")
		return
	}
	if !h.requireCourseAccess(c, &course) {
		return
	}
	var req adminChapterRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizeChapterReq(&req); msg != "" {
		badRequest(c, msg)
		return
	}
	status, allowed := resolveChapterStatus(user, req.Status, "", true)
	if !allowed {
		badRequest(c, "章节发布需要管理员审核，请将状态设为「审核中」提交审核")
		return
	}
	req.Status = status
	var existing int64
	h.DB.Model(&models.Chapter{}).Where("course_id = ? AND slug = ?", course.ID, req.Slug).Count(&existing)
	if existing > 0 {
		badRequest(c, "该课程下已存在相同 Slug 的章节")
		return
	}
	sortNo := req.Sort
	if sortNo == 0 {
		var maxSort int
		h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Select("COALESCE(MAX(sort), 0)").Scan(&maxSort)
		sortNo = maxSort + 1
	}
	chapter := models.Chapter{
		CourseID: course.ID, Title: req.Title, Slug: req.Slug, Summary: req.Summary,
		Content: req.Content, Sort: sortNo, Status: req.Status,
	}
	if err := h.DB.Create(&chapter).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建章节失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, currentUser(c), "创建章节"); err != nil {
		slog.Warn("记录章节初始版本失败", "chapter_id", chapter.ID, "error", err)
	}
	if chapter.Status == "published" {
		h.emitChapterPublished(&chapter, user)
	}
	c.JSON(http.StatusCreated, gin.H{"chapter": chapter})
}

func (h *Handler) AdminUpdateChapter(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var req adminChapterRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizeChapterReq(&req); msg != "" {
		badRequest(c, msg)
		return
	}
	status, allowed := resolveChapterStatus(user, req.Status, chapter.Status, false)
	if !allowed {
		badRequest(c, "章节发布需要管理员审核，请将状态设为「审核中」提交审核")
		return
	}
	req.Status = status
	var existing int64
	h.DB.Model(&models.Chapter{}).Where("course_id = ? AND slug = ? AND id <> ?", chapter.CourseID, req.Slug, chapter.ID).Count(&existing)
	if existing > 0 {
		badRequest(c, "该课程下已存在相同 Slug 的章节")
		return
	}
	previousStatus := chapter.Status
	if err := h.DB.Model(&chapter).Updates(map[string]any{
		"title": req.Title, "slug": req.Slug, "summary": req.Summary,
		"content": req.Content, "sort": req.Sort, "status": req.Status,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新章节失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, currentUser(c), "保存章节"); err != nil {
		slog.Warn("记录章节版本失败", "chapter_id", chapter.ID, "error", err)
	}
	if req.Status == "published" && previousStatus != "published" {
		chapter.Title = req.Title
		chapter.Slug = req.Slug
		chapter.Status = req.Status
		h.emitChapterPublished(&chapter, user)
	}
	c.JSON(http.StatusOK, gin.H{"chapter": req})
}

func (h *Handler) AdminDeleteChapter(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	if err := deleteChapter(h.DB, chapter); err != nil {
		fail(c, http.StatusInternalServerError, "删除章节失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

type quizInput struct {
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation"`
}

func (h *Handler) AdminSetQuizzes(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, id).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var req struct {
		Quizzes []quizInput `json:"quizzes"`
	}
	if !bindJSON(c, &req) {
		return
	}
	for i, q := range req.Quizzes {
		if strings.TrimSpace(q.Question) == "" {
			badRequest(c, "第 "+strconv.Itoa(i+1)+" 题的题干不能为空")
			return
		}
		if len(q.Options) < 2 {
			badRequest(c, "第 "+strconv.Itoa(i+1)+" 题至少需要 2 个选项")
			return
		}
		if q.Answer < 0 || q.Answer >= len(q.Options) {
			badRequest(c, "第 "+strconv.Itoa(i+1)+" 题的正确选项不正确")
			return
		}
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Quiz{}).Error; err != nil {
			return err
		}
		for i, q := range req.Quizzes {
			options, _ := json.Marshal(q.Options)
			quiz := models.Quiz{
				ChapterID:   chapter.ID,
				Question:    strings.TrimSpace(q.Question),
				OptionsJSON: string(options),
				Answer:      q.Answer,
				Explanation: strings.TrimSpace(q.Explanation),
				Sort:        i + 1,
			}
			if err := tx.Create(&quiz).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "保存题目失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, currentUser(c), "保存题目"); err != nil {
		slog.Warn("记录章节题目版本失败", "chapter_id", chapter.ID, "error", err)
	}
	var quizzes []models.Quiz
	h.DB.Where("chapter_id = ?", chapter.ID).Order("sort asc, id asc").Find(&quizzes)
	rows := make([]gin.H, 0, len(quizzes))
	for _, q := range quizzes {
		rows = append(rows, gin.H{"id": q.ID, "question": q.Question, "options": quizOptions(q), "answer": q.Answer, "explanation": q.Explanation})
	}
	c.JSON(http.StatusOK, gin.H{"quizzes": rows})
}

// ---------- Comments ----------

func (h *Handler) AdminListComments(c *gin.Context) {
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.Comment{})
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("content LIKE ? ESCAPE '\\'", like)
	}
	var total int64
	query.Count(&total)
	var comments []models.Comment
	query.Preload("User").Order("created_at desc").Offset(offset).Limit(pageSize).Find(&comments)
	items := make([]gin.H, 0, len(comments))
	for i := range comments {
		row := commentRow(&comments[i])
		row["user_id"] = comments[i].UserID
		var chapter models.Chapter
		if err := h.DB.First(&chapter, comments[i].ChapterID).Error; err == nil {
			row["chapter_id"] = chapter.ID
			row["chapter_title"] = chapter.Title
			var course models.Course
			if err := h.DB.First(&course, chapter.CourseID).Error; err == nil {
				row["course_title"] = course.Title
				row["course_slug"] = course.Slug
				row["chapter_slug"] = chapter.Slug
			}
		}
		items = append(items, row)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) AdminUpdateCommentStatus(c *gin.Context) {
	operator := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "评论 ID 不正确")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.Status != "visible" && req.Status != "hidden" {
		badRequest(c, "状态不正确")
		return
	}
	var comment models.Comment
	if err := h.DB.First(&comment, id).Error; err != nil {
		fail(c, http.StatusNotFound, "评论不存在")
		return
	}
	previousStatus := comment.Status
	if err := h.DB.Model(&comment).Update("status", req.Status).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新评论状态失败")
		return
	}
	if previousStatus != req.Status {
		// Notify the author about the moderation decision (audit notification).
		actorID := uint(0)
		actorName := "管理员"
		if operator != nil {
			actorID = operator.ID
			actorName = operator.Username
		}
		title := "评论已被管理员隐藏"
		content := "你的评论因不符合社区规范已被管理员隐藏：" + commentExcerpt(comment.Content)
		if req.Status == "visible" {
			title = "评论已恢复展示"
			content = "你的评论已恢复展示：" + commentExcerpt(comment.Content)
		}
		chapterID := comment.ChapterID
		commentID := comment.ID
		var actorPtr *uint
		if actorID != 0 {
			actorPtr = &actorID
		}
		h.createNotification(notificationInput{
			UserID:    comment.UserID,
			Type:      notificationTypeAudit,
			ActorID:   actorPtr,
			ActorName: actorName,
			CommentID: &commentID,
			ChapterID: &chapterID,
			Title:     title,
			Content:   content,
			Link:      h.commentLink(comment.ChapterID, comment.ID),
		})
	}
	c.JSON(http.StatusOK, gin.H{"status": req.Status})
}

func (h *Handler) AdminDeleteComment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "评论 ID 不正确")
		return
	}
	ids := collectCommentSubtreeIDs(h.DB, uint(id))
	if err := h.deleteComments(ids); err != nil {
		fail(c, http.StatusInternalServerError, "删除评论失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true, "deleted_count": len(ids)})
}

// ---------- Users ----------

func (h *Handler) AdminListUsers(c *gin.Context) {
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.User{})
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("(username LIKE ? ESCAPE '\\' OR email LIKE ? ESCAPE '\\')", like, like)
	}
	var total int64
	query.Count(&total)
	var users []models.User
	query.Order("id asc").Offset(offset).Limit(pageSize).Find(&users)
	items := make([]gin.H, 0, len(users))
	for _, u := range users {
		var progressCount, favoriteCount int64
		h.DB.Model(&models.Progress{}).Where("user_id = ? AND completed = ?", u.ID, true).Count(&progressCount)
		h.DB.Model(&models.Favorite{}).Where("user_id = ?", u.ID).Count(&favoriteCount)
		items = append(items, gin.H{
			"id":             u.ID,
			"username":       u.Username,
			"email":          u.Email,
			"role":           u.Role,
			"status":         u.Status,
			"created_at":     u.CreatedAt,
			"progress_count": progressCount,
			"favorite_count": favoriteCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) AdminUpdateUser(c *gin.Context) {
	operator := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "用户 ID 不正确")
		return
	}
	var user models.User
	if err := h.DB.First(&user, id).Error; err != nil {
		fail(c, http.StatusNotFound, "用户不存在")
		return
	}
	var req struct {
		Role   string `json:"role"`
		Status string `json:"status"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.Role != "" && req.Role != "student" && req.Role != "teacher" && req.Role != "assistant" && req.Role != "admin" {
		badRequest(c, "角色不正确")
		return
	}
	if req.Status != "" && req.Status != "active" && req.Status != "disabled" {
		badRequest(c, "状态不正确")
		return
	}
	if operator != nil && operator.ID == user.ID {
		if req.Role != "" && req.Role != "admin" {
			badRequest(c, "不能取消自己的管理员权限")
			return
		}
		if req.Status == "disabled" {
			badRequest(c, "不能禁用自己")
			return
		}
	}
	updates := map[string]any{}
	if req.Role != "" {
		updates["role"] = req.Role
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if len(updates) > 0 {
		if err := h.DB.Model(&user).Updates(updates).Error; err != nil {
			fail(c, http.StatusInternalServerError, "更新用户失败")
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

// ---------- Content Sync ----------

func (h *Handler) AdminSyncContent(c *gin.Context) {
	res, err := syncer.Sync(h.DB, h.Cfg.ContentDir)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}
