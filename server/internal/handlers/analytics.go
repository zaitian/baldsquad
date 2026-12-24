package handlers

import (
	"bytes"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

const (
	eventPageView   = "page_view"
	eventDwell      = "dwell"
	eventQuizStart  = "quiz_start"
	eventQuizSubmit = "quiz_submit"
	eventRunCode    = "run_code"
	eventSearch     = "search"

	maxDwellMS = int64(4 * 60 * 60 * 1000)
)

var visitorPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

func eventDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func normalizeVisitorID(raw string, c *gin.Context) string {
	raw = strings.TrimSpace(raw)
	if visitorPattern.MatchString(raw) {
		return raw
	}
	sum := sha1.Sum([]byte(c.ClientIP() + "|" + c.Request.UserAgent()))
	return "anon-" + hex.EncodeToString(sum[:8])
}

// recordEvent persists a behavioral analytics event; failures never break the main request.
func (h *Handler) recordEvent(c *gin.Context, eventType string, refID uint, value int64, meta, visitorID string) {
	event := models.AnalyticsEvent{
		Date:      eventDate(time.Now()),
		Type:      eventType,
		RefID:     refID,
		VisitorID: normalizeVisitorID(visitorID, c),
		Value:     value,
		Meta:      meta,
	}
	if user := currentUser(c); user != nil {
		uid := user.ID
		event.UserID = &uid
	}
	if err := h.DB.Create(&event).Error; err != nil {
		slog.Warn("记录统计事件失败", "type", eventType, "error", err)
	}
}

// TrackPageView records a page view for PV / UV reports.
func (h *Handler) TrackPageView(c *gin.Context) {
	var req struct {
		Path      string `json:"path"`
		VisitorID string `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	pagePath := strings.TrimSpace(req.Path)
	if i := strings.IndexAny(pagePath, "?#"); i >= 0 {
		pagePath = pagePath[:i]
	}
	if !strings.HasPrefix(pagePath, "/") || pagePath == "/api" || strings.HasPrefix(pagePath, "/api/") {
		badRequest(c, "页面路径不正确")
		return
	}
	if utf8.RuneCountInString(pagePath) > 200 {
		pagePath = string([]rune(pagePath)[:200])
	}
	h.recordEvent(c, eventPageView, 0, 0, pagePath, req.VisitorID)
	c.JSON(http.StatusOK, gin.H{"recorded": true})
}

// TrackDwell records time spent on a chapter learning page.
func (h *Handler) TrackDwell(c *gin.Context) {
	var req struct {
		ChapterID  uint  `json:"chapter_id"`
		DurationMS int64 `json:"duration_ms"`
		VisitorID  string `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.ChapterID == 0 || req.DurationMS < 1000 {
		c.JSON(http.StatusOK, gin.H{"recorded": false})
		return
	}
	var chapter models.Chapter
	if err := h.DB.Select("id").First(&chapter, req.ChapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	if req.DurationMS > maxDwellMS {
		req.DurationMS = maxDwellMS
	}
	h.recordEvent(c, eventDwell, chapter.ID, req.DurationMS, "", req.VisitorID)
	c.JSON(http.StatusOK, gin.H{"recorded": true})
}

// TrackQuizStart records that a learner started answering the chapter quiz.
func (h *Handler) TrackQuizStart(c *gin.Context) {
	var req struct {
		ChapterID uint   `json:"chapter_id"`
		VisitorID string `json:"visitor_id"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.ChapterID == 0 {
		badRequest(c, "章节 ID 不正确")
		return
	}
	var chapter models.Chapter
	if err := h.DB.Select("id").First(&chapter, req.ChapterID).Error; err != nil {
		fail(c, http.StatusNotFound, "章节不存在")
		return
	}
	h.recordEvent(c, eventQuizStart, chapter.ID, 0, "", req.VisitorID)
	c.JSON(http.StatusOK, gin.H{"recorded": true})
}

type overviewDay struct {
	Date            string  `json:"date"`
	PV              int64   `json:"pv"`
	UV              int64   `json:"uv"`
	DwellSessions   int64   `json:"dwell_sessions"`
	DwellSeconds    int64   `json:"dwell_seconds"`
	AvgDwellSeconds float64 `json:"avg_dwell_seconds"`
	Runs            int64   `json:"runs"`
	QuizStarts      int64   `json:"quiz_starts"`
	QuizSubmits     int64   `json:"quiz_submits"`
	AvgQuizScore    float64 `json:"avg_quiz_score"`
}

type overviewTotals struct {
	PV                 int64   `json:"pv"`
	UV                 int64   `json:"uv"`
	DwellSessions      int64   `json:"dwell_sessions"`
	DwellSeconds       int64   `json:"dwell_seconds"`
	AvgDwellSeconds    float64 `json:"avg_dwell_seconds"`
	Runs               int64   `json:"runs"`
	QuizStarts         int64   `json:"quiz_starts"`
	QuizSubmits        int64   `json:"quiz_submits"`
	QuizCompletionRate float64 `json:"quiz_completion_rate"`
	AvgQuizScore       float64 `json:"avg_quiz_score"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func analyticsDays(c *gin.Context, fallback int) int {
	days, err := strconv.Atoi(c.DefaultQuery("days", strconv.Itoa(fallback)))
	if err != nil || days < 1 {
		return fallback
	}
	if days > 90 {
		return 90
	}
	return days
}

func (h *Handler) buildOverview(days int) ([]overviewDay, overviewTotals) {
	now := time.Now()
	today := eventDate(now)
	startDate := eventDate(now.AddDate(0, 0, -(days - 1)))

	series := make([]overviewDay, days)
	index := make(map[string]int, days)
	for i := 0; i < days; i++ {
		d := eventDate(now.AddDate(0, 0, -(days - 1 - i)))
		series[i] = overviewDay{Date: d}
		index[d] = i
	}

	var pvRows []struct {
		Date string `gorm:"column:date"`
		PV   int64  `gorm:"column:pv"`
		UV   int64  `gorm:"column:uv"`
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("date, COUNT(*) AS pv, COUNT(DISTINCT visitor_id) AS uv").
		Where("type = ? AND date >= ? AND date <= ?", eventPageView, startDate, today).
		Group("date").Scan(&pvRows)
	for _, r := range pvRows {
		if i, ok := index[r.Date]; ok {
			series[i].PV = r.PV
			series[i].UV = r.UV
		}
	}

	var dwellRows []struct {
		Date     string `gorm:"column:date"`
		Sessions int64  `gorm:"column:sessions"`
		TotalMS  int64  `gorm:"column:total_ms"`
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("date, COUNT(*) AS sessions, COALESCE(SUM(value), 0) AS total_ms").
		Where("type = ? AND date >= ? AND date <= ?", eventDwell, startDate, today).
		Group("date").Scan(&dwellRows)
	for _, r := range dwellRows {
		if i, ok := index[r.Date]; ok {
			series[i].DwellSessions = r.Sessions
			series[i].DwellSeconds = r.TotalMS / 1000
			if r.Sessions > 0 {
				series[i].AvgDwellSeconds = round1(float64(r.TotalMS) / 1000 / float64(r.Sessions))
			}
		}
	}

	var runRows []struct {
		Date  string `gorm:"column:date"`
		Count int64  `gorm:"column:count"`
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("date, COUNT(*) AS count").
		Where("type = ? AND date >= ? AND date <= ?", eventRunCode, startDate, today).
		Group("date").Scan(&runRows)
	for _, r := range runRows {
		if i, ok := index[r.Date]; ok {
			series[i].Runs = r.Count
		}
	}

	var startRows []struct {
		Date  string `gorm:"column:date"`
		Count int64  `gorm:"column:count"`
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("date, COUNT(*) AS count").
		Where("type = ? AND date >= ? AND date <= ?", eventQuizStart, startDate, today).
		Group("date").Scan(&startRows)
	for _, r := range startRows {
		if i, ok := index[r.Date]; ok {
			series[i].QuizStarts = r.Count
		}
	}

	var submitRows []struct {
		Date     string  `gorm:"column:date"`
		Count    int64   `gorm:"column:count"`
		AvgScore float64 `gorm:"column:avg_score"`
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("date, COUNT(*) AS count, COALESCE(AVG(value), 0) AS avg_score").
		Where("type = ? AND date >= ? AND date <= ?", eventQuizSubmit, startDate, today).
		Group("date").Scan(&submitRows)
	for _, r := range submitRows {
		if i, ok := index[r.Date]; ok {
			series[i].QuizSubmits = r.Count
			series[i].AvgQuizScore = round1(r.AvgScore)
		}
	}

	totals := overviewTotals{}
	if err := h.DB.Model(&models.AnalyticsEvent{}).
		Where("type = ? AND date >= ? AND date <= ?", eventPageView, startDate, today).
		Distinct("visitor_id").Count(&totals.UV).Error; err != nil {
		slog.Warn("统计 UV 失败", "error", err)
	}
	var dwellMS int64
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("COALESCE(SUM(value), 0)").
		Where("type = ? AND date >= ? AND date <= ?", eventDwell, startDate, today).
		Scan(&dwellMS)
	totals.DwellSeconds = dwellMS / 1000
	if totals.DwellSessions > 0 {
		totals.AvgDwellSeconds = round1(float64(dwellMS) / 1000 / float64(totals.DwellSessions))
	}
	var avgScore float64
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("COALESCE(AVG(value), 0)").
		Where("type = ? AND date >= ? AND date <= ?", eventQuizSubmit, startDate, today).
		Scan(&avgScore)
	totals.AvgQuizScore = round1(avgScore)
	for _, d := range series {
		totals.PV += d.PV
		totals.DwellSessions += d.DwellSessions
		totals.Runs += d.Runs
		totals.QuizStarts += d.QuizStarts
		totals.QuizSubmits += d.QuizSubmits
	}
	if totals.QuizStarts > 0 {
		rate := float64(totals.QuizSubmits) / float64(totals.QuizStarts) * 100
		if rate > 100 {
			rate = 100
		}
		totals.QuizCompletionRate = round1(rate)
	}
	return series, totals
}

type courseCompletionRow struct {
	CourseID          uint    `json:"course_id"`
	Title             string  `json:"title"`
	Slug              string  `json:"slug"`
	ChapterCount      int     `json:"chapter_count"`
	Learners          int64   `json:"learners"`
	CompletedLearners int64   `json:"completed_learners"`
	CompletionRate    float64 `json:"completion_rate"`
	AvgProgress       float64 `json:"avg_progress"`
}

type dropoffRow struct {
	CourseID       uint    `json:"course_id"`
	CourseTitle    string  `json:"course_title"`
	CourseSlug     string  `json:"course_slug"`
	ChapterID      uint    `json:"chapter_id"`
	ChapterTitle   string  `json:"chapter_title"`
	ChapterSlug    string  `json:"chapter_slug"`
	PrevCount      int64   `json:"prev_count"`
	CompletedCount int64   `json:"completed_count"`
	DropCount      int64   `json:"drop_count"`
	DropRate       float64 `json:"drop_rate"`
}

type searchKeywordRow struct {
	Keyword string `json:"keyword" gorm:"column:keyword"`
	Count   int64  `json:"count" gorm:"column:count"`
}

type searchReport struct {
	Days               int                `json:"days"`
	TotalSearches      int64              `json:"total_searches"`
	ZeroResultSearches int64              `json:"zero_result_searches"`
	ZeroResultRate     float64            `json:"zero_result_rate"`
	NoResultKeywords   []searchKeywordRow `json:"no_result_keywords"`
	TopKeywords        []searchKeywordRow `json:"top_keywords"`
}

func (h *Handler) buildContentReport(searchDays int) ([]courseCompletionRow, []dropoffRow, searchReport) {
	var courses []models.Course
	h.DB.Where("status = ?", "published").Order("sort asc, id asc").Find(&courses)

	courseRows := make([]courseCompletionRow, 0, len(courses))
	dropoffs := make([]dropoffRow, 0)
	for _, course := range courses {
		var chapters []models.Chapter
		h.DB.Where("course_id = ? AND status = ?", course.ID, "published").Order("sort asc, id asc").Find(&chapters)
		total := len(chapters)
		if total == 0 {
			continue
		}
		chapterIDs := make([]uint, 0, total)
		for _, ch := range chapters {
			chapterIDs = append(chapterIDs, ch.ID)
		}
		var progresses []models.Progress
		h.DB.Where("chapter_id IN ?", chapterIDs).Find(&progresses)

		learnerSet := map[uint]bool{}
		completedByChapter := map[uint]int64{}
		completedByUser := map[uint]map[uint]bool{}
		for _, p := range progresses {
			learnerSet[p.UserID] = true
			if p.Completed {
				completedByChapter[p.ChapterID]++
				if completedByUser[p.UserID] == nil {
					completedByUser[p.UserID] = map[uint]bool{}
				}
				completedByUser[p.UserID][p.ChapterID] = true
			}
		}
		learners := int64(len(learnerSet))
		var completedLearners int64
		for _, done := range completedByUser {
			if len(done) >= total {
				completedLearners++
			}
		}
		row := courseCompletionRow{
			CourseID:          course.ID,
			Title:             course.Title,
			Slug:              course.Slug,
			ChapterCount:      total,
			Learners:          learners,
			CompletedLearners: completedLearners,
		}
		if learners > 0 {
			row.CompletionRate = round1(float64(completedLearners) / float64(learners) * 100)
			var totalCompleted int64
			for _, count := range completedByChapter {
				totalCompleted += count
			}
			row.AvgProgress = round1(float64(totalCompleted) / float64(int64(total)*learners) * 100)
		}
		courseRows = append(courseRows, row)

		if learners == 0 {
			continue
		}
		for i, ch := range chapters {
			var prev int64
			if i == 0 {
				prev = learners
			} else {
				prev = completedByChapter[chapters[i-1].ID]
			}
			completed := completedByChapter[ch.ID]
			drop := prev - completed
			if drop <= 0 {
				continue
			}
			rate := 0.0
			if prev > 0 {
				rate = round1(float64(drop) / float64(prev) * 100)
			}
			dropoffs = append(dropoffs, dropoffRow{
				CourseID:       course.ID,
				CourseTitle:    course.Title,
				CourseSlug:     course.Slug,
				ChapterID:      ch.ID,
				ChapterTitle:   ch.Title,
				ChapterSlug:    ch.Slug,
				PrevCount:      prev,
				CompletedCount: completed,
				DropCount:      drop,
				DropRate:       rate,
			})
		}
	}
	sort.SliceStable(dropoffs, func(i, j int) bool {
		if dropoffs[i].DropCount == dropoffs[j].DropCount {
			return dropoffs[i].DropRate > dropoffs[j].DropRate
		}
		return dropoffs[i].DropCount > dropoffs[j].DropCount
	})
	if len(dropoffs) > 10 {
		dropoffs = dropoffs[:10]
	}

	now := time.Now()
	today := eventDate(now)
	startDate := eventDate(now.AddDate(0, 0, -(searchDays - 1)))
	report := searchReport{
		Days:             searchDays,
		NoResultKeywords: make([]searchKeywordRow, 0),
		TopKeywords:      make([]searchKeywordRow, 0),
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Where("type = ? AND date >= ? AND date <= ?", eventSearch, startDate, today).
		Count(&report.TotalSearches)
	h.DB.Model(&models.AnalyticsEvent{}).
		Where("type = ? AND value = ? AND date >= ? AND date <= ?", eventSearch, 0, startDate, today).
		Count(&report.ZeroResultSearches)
	if report.TotalSearches > 0 {
		report.ZeroResultRate = round1(float64(report.ZeroResultSearches) / float64(report.TotalSearches) * 100)
	}
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("meta AS keyword, COUNT(*) AS count").
		Where("type = ? AND value = ? AND date >= ? AND date <= ?", eventSearch, 0, startDate, today).
		Group("meta").Order("count DESC, meta ASC").Limit(20).Scan(&report.NoResultKeywords)
	h.DB.Model(&models.AnalyticsEvent{}).
		Select("meta AS keyword, COUNT(*) AS count").
		Where("type = ? AND meta <> '' AND date >= ? AND date <= ?", eventSearch, startDate, today).
		Group("meta").Order("count DESC, meta ASC").Limit(20).Scan(&report.TopKeywords)
	return courseRows, dropoffs, report
}

// AdminAnalyticsOverview returns daily traffic and learning metrics for the last N days.
func (h *Handler) AdminAnalyticsOverview(c *gin.Context) {
	days := analyticsDays(c, 7)
	series, totals := h.buildOverview(days)
	c.JSON(http.StatusOK, gin.H{"days": days, "series": series, "totals": totals})
}

// AdminAnalyticsContent returns course completion, chapter drop-off and search reports.
func (h *Handler) AdminAnalyticsContent(c *gin.Context) {
	days := analyticsDays(c, 30)
	courses, dropoffs, search := h.buildContentReport(days)
	c.JSON(http.StatusOK, gin.H{"courses": courses, "dropoff": dropoffs, "search": search})
}

func formatFloat1(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// AdminAnalyticsExport exports one report as UTF-8 (BOM) CSV.
func (h *Handler) AdminAnalyticsExport(c *gin.Context) {
	kind := strings.TrimSpace(c.DefaultQuery("type", "overview"))
	fallback := 7
	if kind != "overview" {
		fallback = 30
	}
	days := analyticsDays(c, fallback)

	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	switch kind {
	case "overview":
		series, _ := h.buildOverview(days)
		_ = w.Write([]string{"date", "pv", "uv", "dwell_sessions", "dwell_seconds", "avg_dwell_seconds", "runs", "quiz_starts", "quiz_submits", "avg_quiz_score"})
		for _, row := range series {
			_ = w.Write([]string{
				row.Date,
				strconv.FormatInt(row.PV, 10),
				strconv.FormatInt(row.UV, 10),
				strconv.FormatInt(row.DwellSessions, 10),
				strconv.FormatInt(row.DwellSeconds, 10),
				formatFloat1(row.AvgDwellSeconds),
				strconv.FormatInt(row.Runs, 10),
				strconv.FormatInt(row.QuizStarts, 10),
				strconv.FormatInt(row.QuizSubmits, 10),
				formatFloat1(row.AvgQuizScore),
			})
		}
	case "courses":
		courses, _, _ := h.buildContentReport(days)
		_ = w.Write([]string{"course_id", "title", "slug", "chapter_count", "learners", "completed_learners", "completion_rate", "avg_progress"})
		for _, row := range courses {
			_ = w.Write([]string{
				strconv.FormatUint(uint64(row.CourseID), 10),
				row.Title,
				row.Slug,
				strconv.Itoa(row.ChapterCount),
				strconv.FormatInt(row.Learners, 10),
				strconv.FormatInt(row.CompletedLearners, 10),
				formatFloat1(row.CompletionRate),
				formatFloat1(row.AvgProgress),
			})
		}
	case "dropoff":
		_, dropoffs, _ := h.buildContentReport(days)
		_ = w.Write([]string{"course_id", "course_title", "chapter_id", "chapter_title", "prev_count", "completed_count", "drop_count", "drop_rate"})
		for _, row := range dropoffs {
			_ = w.Write([]string{
				strconv.FormatUint(uint64(row.CourseID), 10),
				row.CourseTitle,
				strconv.FormatUint(uint64(row.ChapterID), 10),
				row.ChapterTitle,
				strconv.FormatInt(row.PrevCount, 10),
				strconv.FormatInt(row.CompletedCount, 10),
				strconv.FormatInt(row.DropCount, 10),
				formatFloat1(row.DropRate),
			})
		}
	case "search":
		_, _, search := h.buildContentReport(days)
		_ = w.Write([]string{"keyword", "count"})
		for _, row := range search.NoResultKeywords {
			_ = w.Write([]string{row.Keyword, strconv.FormatInt(row.Count, 10)})
		}
	case "hot_search":
		_, _, search := h.buildContentReport(days)
		_ = w.Write([]string{"keyword", "count"})
		for _, row := range search.TopKeywords {
			_ = w.Write([]string{row.Keyword, strconv.FormatInt(row.Count, 10)})
		}
	default:
		badRequest(c, "不支持的导出类型")
		return
	}
	w.Flush()
	filename := fmt.Sprintf("baldsquad-%s-%s.csv", kind, time.Now().Format("20060102"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}
