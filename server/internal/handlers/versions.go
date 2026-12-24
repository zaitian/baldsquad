package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

const maxChapterVersions = 50

type versionQuiz struct {
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation"`
}

func loadVersionQuizzes(db *gorm.DB, chapterID uint) ([]versionQuiz, error) {
	var quizzes []models.Quiz
	if err := db.Where("chapter_id = ?", chapterID).Order("sort asc, id asc").Find(&quizzes).Error; err != nil {
		return nil, err
	}
	out := make([]versionQuiz, 0, len(quizzes))
	for _, q := range quizzes {
		out = append(out, versionQuiz{
			Question:    q.Question,
			Options:     quizOptions(q),
			Answer:      q.Answer,
			Explanation: q.Explanation,
		})
	}
	return out, nil
}

// snapshotChapter stores an immutable snapshot of the chapter content and quizzes.
func snapshotChapter(db *gorm.DB, chapterID uint, operator *models.User, note string) error {
	var chapter models.Chapter
	if err := db.First(&chapter, chapterID).Error; err != nil {
		return err
	}
	quizzes, err := loadVersionQuizzes(db, chapter.ID)
	if err != nil {
		return err
	}
	quizzesJSON, err := json.Marshal(quizzes)
	if err != nil {
		return err
	}
	var maxVersion int
	if err := db.Model(&models.ChapterVersion{}).Where("chapter_id = ?", chapter.ID).
		Select("COALESCE(MAX(version), 0)").Scan(&maxVersion).Error; err != nil {
		return err
	}
	next := maxVersion + 1
	version := models.ChapterVersion{
		ChapterID:   chapter.ID,
		Version:     next,
		Title:       chapter.Title,
		Summary:     chapter.Summary,
		Content:     chapter.Content,
		Status:      chapter.Status,
		QuizzesJSON: string(quizzesJSON),
		Note:        note,
	}
	if operator != nil {
		version.OperatorID = operator.ID
		version.OperatorName = operator.Username
	}
	if err := db.Create(&version).Error; err != nil {
		return err
	}
	if next > maxChapterVersions {
		cutoff := next - maxChapterVersions
		db.Where("chapter_id = ? AND version <= ?", chapter.ID, cutoff).Delete(&models.ChapterVersion{})
	}
	return nil
}

func (h *Handler) AdminListChapterVersions(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, chapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var versions []models.ChapterVersion
	h.DB.Where("chapter_id = ?", chapter.ID).Order("version desc").Find(&versions)
	items := make([]gin.H, 0, len(versions))
	for _, v := range versions {
		var quizzes []versionQuiz
		_ = json.Unmarshal([]byte(v.QuizzesJSON), &quizzes)
		items = append(items, gin.H{
			"id":            v.ID,
			"version":       v.Version,
			"title":         v.Title,
			"status":        v.Status,
			"note":          v.Note,
			"operator_name": v.OperatorName,
			"created_at":    v.CreatedAt,
			"quiz_count":    len(quizzes),
			"excerpt":       truncateRunes(v.Content, 80),
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AdminGetChapterVersion(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	versionID, err := strconv.ParseUint(c.Param("vid"), 10, 64)
	if err != nil {
		badRequest(c, "版本 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, chapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var version models.ChapterVersion
	if err := h.DB.Where("id = ? AND chapter_id = ?", versionID, chapterID).First(&version).Error; err != nil {
		fail(c, http.StatusNotFound, "版本不存在")
		return
	}
	var quizzes []versionQuiz
	_ = json.Unmarshal([]byte(version.QuizzesJSON), &quizzes)
	c.JSON(http.StatusOK, gin.H{
		"version": gin.H{
			"id":            version.ID,
			"chapter_id":    version.ChapterID,
			"version":       version.Version,
			"title":         version.Title,
			"summary":       version.Summary,
			"content":       version.Content,
			"status":        version.Status,
			"quizzes":       quizzes,
			"note":          version.Note,
			"operator_name": version.OperatorName,
			"created_at":    version.CreatedAt,
		},
	})
}

func (h *Handler) AdminRestoreChapterVersion(c *gin.Context) {
	chapterID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "章节 ID 不正确")
		return
	}
	versionID, err := strconv.ParseUint(c.Param("vid"), 10, 64)
	if err != nil {
		badRequest(c, "版本 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.First(&chapter, chapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if _, ok := h.requireChapterAccess(c, &chapter); !ok {
		return
	}
	var version models.ChapterVersion
	if err := h.DB.Where("id = ? AND chapter_id = ?", versionID, chapter.ID).First(&version).Error; err != nil {
		fail(c, http.StatusNotFound, "版本不存在")
		return
	}
	restoredStatus := version.Status
	if !isAdminUser(currentUser(c)) && restoredStatus == "published" {
		// Restoring published content as staff re-enters the review flow.
		restoredStatus = "review"
	}
	var quizzes []versionQuiz
	if err := json.Unmarshal([]byte(version.QuizzesJSON), &quizzes); err != nil {
		quizzes = nil
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&chapter).Updates(map[string]any{
			"title":   version.Title,
			"summary": version.Summary,
			"content": version.Content,
			"status":  restoredStatus,
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("chapter_id = ?", chapter.ID).Delete(&models.Quiz{}).Error; err != nil {
			return err
		}
		for i, q := range quizzes {
			options, _ := json.Marshal(q.Options)
			quiz := models.Quiz{
				ChapterID:   chapter.ID,
				Question:    q.Question,
				OptionsJSON: string(options),
				Answer:      q.Answer,
				Explanation: q.Explanation,
				Sort:        i + 1,
			}
			if err := tx.Create(&quiz).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "回滚版本失败")
		return
	}
	if err := snapshotChapter(h.DB, chapter.ID, currentUser(c), fmt.Sprintf("回滚到 v%d", version.Version)); err != nil {
		fail(c, http.StatusInternalServerError, "记录回滚版本失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"restored": true, "from_version": version.Version})
}
