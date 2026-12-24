package handlers

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

type pathCourseInfo struct {
	Course   models.Course
	Chapters []models.Chapter
}

func (h *Handler) loadPathCourseInfos(pathID uint) []pathCourseInfo {
	var relations []models.LearningPathCourse
	h.DB.Where("path_id = ?", pathID).Order("sort asc, id asc").Find(&relations)
	infos := make([]pathCourseInfo, 0, len(relations))
	for _, rel := range relations {
		var course models.Course
		if err := h.DB.Preload("Category").Where("id = ? AND status = ?", rel.CourseID, "published").First(&course).Error; err != nil {
			continue
		}
		var chapters []models.Chapter
		h.DB.Where("course_id = ? AND status = ?", course.ID, "published").Order("sort asc, id asc").Find(&chapters)
		infos = append(infos, pathCourseInfo{Course: course, Chapters: chapters})
	}
	return infos
}

func (h *Handler) buildPathPayload(path models.LearningPath, user *models.User) gin.H {
	infos := h.loadPathCourseInfos(path.ID)
	totalChapters := 0
	for _, info := range infos {
		totalChapters += len(info.Chapters)
	}
	completed := map[uint]bool{}
	if user != nil && totalChapters > 0 {
		chapterIDs := make([]uint, 0, totalChapters)
		for _, info := range infos {
			for _, ch := range info.Chapters {
				chapterIDs = append(chapterIDs, ch.ID)
			}
		}
		var progresses []models.Progress
		h.DB.Where("user_id = ? AND completed = ? AND chapter_id IN ?", user.ID, true, chapterIDs).Find(&progresses)
		for _, p := range progresses {
			completed[p.ChapterID] = true
		}
	}

	courseRows := make([]gin.H, 0, len(infos))
	completedTotal := 0
	var nextStep gin.H
	for idx, info := range infos {
		done := 0
		for _, ch := range info.Chapters {
			if completed[ch.ID] {
				done++
			} else if nextStep == nil {
				nextStep = gin.H{
					"course_id":     info.Course.ID,
					"course_title":  info.Course.Title,
					"course_slug":   info.Course.Slug,
					"chapter_id":    ch.ID,
					"chapter_title": ch.Title,
					"chapter_slug":  ch.Slug,
				}
			}
		}
		completedTotal += done
		row := courseCard(info.Course, int64(len(info.Chapters)))
		row["order"] = idx + 1
		row["completed_count"] = done
		percent := 0
		if len(info.Chapters) > 0 {
			percent = int(math.Round(float64(done) / float64(len(info.Chapters)) * 100))
		}
		row["progress_percent"] = percent
		courseRows = append(courseRows, row)
	}

	payload := gin.H{
		"id":                 path.ID,
		"title":              path.Title,
		"slug":               path.Slug,
		"summary":            path.Summary,
		"cover":              path.Cover,
		"level":              path.Level,
		"sort":               path.Sort,
		"status":             path.Status,
		"course_count":       len(courseRows),
		"total_chapters":     totalChapters,
		"completed_chapters": completedTotal,
		"progress_percent":   0,
		"is_logged_in":       user != nil,
		"courses":            courseRows,
		"next_step":          nextStep,
		"created_at":         path.CreatedAt,
		"updated_at":         path.UpdatedAt,
	}
	if user != nil && totalChapters > 0 {
		payload["progress_percent"] = int(math.Round(float64(completedTotal) / float64(totalChapters) * 100))
	}
	return payload
}

func (h *Handler) ListPaths(c *gin.Context) {
	var paths []models.LearningPath
	h.DB.Where("status = ?", "published").Order("sort asc, id asc").Find(&paths)
	user := currentUser(c)
	items := make([]gin.H, 0, len(paths))
	for _, path := range paths {
		items = append(items, h.buildPathPayload(path, user))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) GetPath(c *gin.Context) {
	slug := c.Param("slug")
	var path models.LearningPath
	if err := h.DB.Where("slug = ? AND status = ?", slug, "published").First(&path).Error; err != nil {
		if isNotFound(err) {
			fail(c, http.StatusNotFound, "学习路径不存在或尚未发布")
			return
		}
		fail(c, http.StatusInternalServerError, "查询学习路径失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"path": h.buildPathPayload(path, currentUser(c))})
}

// ---------- Admin ----------

type pathRequest struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Summary string `json:"summary"`
	Cover   string `json:"cover"`
	Level   string `json:"level"`
	Status  string `json:"status"`
	Sort    int    `json:"sort"`
}

func (h *Handler) normalizePathReq(req *pathRequest, selfID uint) string {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Summary = strings.TrimSpace(req.Summary)
	req.Cover = strings.TrimSpace(req.Cover)
	req.Level = strings.TrimSpace(req.Level)
	req.Status = strings.TrimSpace(req.Status)
	if req.Title == "" {
		return "路径标题不能为空"
	}
	if !slugPattern.MatchString(req.Slug) {
		return "Slug 只能包含小写字母、数字和短横线"
	}
	var existing int64
	query := h.DB.Model(&models.LearningPath{}).Where("slug = ?", req.Slug)
	if selfID > 0 {
		query = query.Where("id <> ?", selfID)
	}
	query.Count(&existing)
	if existing > 0 {
		return "路径 Slug 已存在"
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
	if msg := validateCover(req.Cover); msg != "" {
		return msg
	}
	return ""
}

func (h *Handler) AdminListPaths(c *gin.Context) {
	var paths []models.LearningPath
	h.DB.Order("sort asc, id asc").Find(&paths)
	items := make([]gin.H, 0, len(paths))
	for _, path := range paths {
		var courseCount int64
		h.DB.Model(&models.LearningPathCourse{}).Where("path_id = ?", path.ID).Count(&courseCount)
		items = append(items, gin.H{
			"id":           path.ID,
			"title":        path.Title,
			"slug":         path.Slug,
			"summary":      path.Summary,
			"cover":        path.Cover,
			"level":        path.Level,
			"status":       path.Status,
			"sort":         path.Sort,
			"course_count": courseCount,
			"created_at":   path.CreatedAt,
			"updated_at":   path.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminCreatePath(c *gin.Context) {
	var req pathRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizePathReq(&req, 0); msg != "" {
		badRequest(c, msg)
		return
	}
	path := models.LearningPath{
		Title: req.Title, Slug: req.Slug, Summary: req.Summary, Cover: req.Cover,
		Level: req.Level, Status: req.Status, Sort: req.Sort,
	}
	if err := h.DB.Create(&path).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建学习路径失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"path": path})
}

func (h *Handler) AdminUpdatePath(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "路径 ID 不正确")
		return
	}
	var path models.LearningPath
	if err := h.DB.First(&path, id).Error; err != nil {
		fail(c, http.StatusNotFound, "学习路径不存在")
		return
	}
	var req pathRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.normalizePathReq(&req, path.ID); msg != "" {
		badRequest(c, msg)
		return
	}
	if err := h.DB.Model(&path).Updates(map[string]any{
		"title": req.Title, "slug": req.Slug, "summary": req.Summary, "cover": req.Cover,
		"level": req.Level, "status": req.Status, "sort": req.Sort,
	}).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新学习路径失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"path": req})
}

func (h *Handler) AdminDeletePath(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "路径 ID 不正确")
		return
	}
	var path models.LearningPath
	if err := h.DB.First(&path, id).Error; err != nil {
		fail(c, http.StatusNotFound, "学习路径不存在")
		return
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("path_id = ?", path.ID).Delete(&models.LearningPathCourse{}).Error; err != nil {
			return err
		}
		return tx.Delete(&path).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除学习路径失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (h *Handler) AdminGetPath(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "路径 ID 不正确")
		return
	}
	var path models.LearningPath
	if err := h.DB.First(&path, id).Error; err != nil {
		fail(c, http.StatusNotFound, "学习路径不存在")
		return
	}
	var relations []models.LearningPathCourse
	h.DB.Where("path_id = ?", path.ID).Order("sort asc, id asc").Find(&relations)
	rows := make([]gin.H, 0, len(relations))
	for _, rel := range relations {
		var course models.Course
		if err := h.DB.First(&course, rel.CourseID).Error; err != nil {
			continue
		}
		var chapterCount int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Count(&chapterCount)
		rows = append(rows, gin.H{
			"course_id": course.ID, "title": course.Title, "slug": course.Slug,
			"status": course.Status, "level": course.Level, "chapter_count": chapterCount,
		})
	}
	var courses []models.Course
	h.DB.Order("sort asc, id asc").Find(&courses)
	options := make([]gin.H, 0, len(courses))
	for _, course := range courses {
		var chapterCount int64
		h.DB.Model(&models.Chapter{}).Where("course_id = ?", course.ID).Count(&chapterCount)
		options = append(options, gin.H{
			"id": course.ID, "title": course.Title, "slug": course.Slug,
			"status": course.Status, "chapter_count": chapterCount,
		})
	}
	c.JSON(http.StatusOK, gin.H{"path": path, "courses": rows, "options": options})
}

func (h *Handler) AdminSetPathCourses(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "路径 ID 不正确")
		return
	}
	var path models.LearningPath
	if err := h.DB.First(&path, id).Error; err != nil {
		fail(c, http.StatusNotFound, "学习路径不存在")
		return
	}
	var req struct {
		CourseIDs []uint `json:"course_ids"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if len(req.CourseIDs) > 50 {
		badRequest(c, "学习路径最多包含 50 门课程")
		return
	}
	seen := map[uint]bool{}
	ordered := make([]uint, 0, len(req.CourseIDs))
	for _, cid := range req.CourseIDs {
		if cid == 0 || seen[cid] {
			continue
		}
		seen[cid] = true
		ordered = append(ordered, cid)
	}
	if len(ordered) > 0 {
		var count int64
		h.DB.Model(&models.Course{}).Where("id IN ?", ordered).Count(&count)
		if int(count) != len(ordered) {
			badRequest(c, "包含不存在的课程")
			return
		}
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("path_id = ?", path.ID).Delete(&models.LearningPathCourse{}).Error; err != nil {
			return err
		}
		for i, cid := range ordered {
			if err := tx.Create(&models.LearningPathCourse{PathID: path.ID, CourseID: cid, Sort: i + 1}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "保存路径课程失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true, "course_count": len(ordered)})
}

// chapterPathPositions returns published learning paths that contain the given course,
// together with the chapter's position inside each path.
func (h *Handler) chapterPathPositions(courseID, chapterID uint) []gin.H {
	var pathRows []struct {
		PathID uint `gorm:"column:path_id"`
	}
	h.DB.Table("learning_path_courses").
		Select("DISTINCT learning_path_courses.path_id AS path_id").
		Joins("JOIN learning_paths ON learning_paths.id = learning_path_courses.path_id").
		Where("learning_path_courses.course_id = ? AND learning_paths.status = ?", courseID, "published").
		Scan(&pathRows)

	positions := make([]gin.H, 0, len(pathRows))
	for _, row := range pathRows {
		var path models.LearningPath
		if err := h.DB.First(&path, row.PathID).Error; err != nil {
			continue
		}
		var relations []models.LearningPathCourse
		h.DB.Where("path_id = ?", path.ID).Order("sort asc, id asc").Find(&relations)
		total := 0
		chapterIndex := 0
		courseIndex := 0
		courseCount := 0
		for _, rel := range relations {
			var course models.Course
			if err := h.DB.Where("id = ? AND status = ?", rel.CourseID, "published").First(&course).Error; err != nil {
				continue
			}
			courseCount++
			if course.ID == courseID {
				courseIndex = courseCount
			}
			var chapters []models.Chapter
			h.DB.Where("course_id = ? AND status = ?", course.ID, "published").Order("sort asc, id asc").Find(&chapters)
			for _, ch := range chapters {
				total++
				if course.ID == courseID && ch.ID == chapterID {
					chapterIndex = total
				}
			}
		}
		if chapterIndex == 0 {
			continue
		}
		positions = append(positions, gin.H{
			"id":            path.ID,
			"title":         path.Title,
			"slug":          path.Slug,
			"chapter_index": chapterIndex,
			"chapter_total": total,
			"course_index":  courseIndex,
			"course_count":  courseCount,
		})
	}
	return positions
}
