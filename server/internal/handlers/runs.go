package handlers

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
	"baldsquad/server/internal/runner"
)

type runTotals struct {
	Runs          int64   `json:"runs"`
	Success       int64   `json:"success"`
	Error         int64   `json:"error"`
	Timeout       int64   `json:"timeout"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDurationMS float64 `json:"avg_duration_ms"`
}

type runLanguageRow struct {
	Language      string  `json:"language"`
	Runs          int64   `json:"runs"`
	Success       int64   `json:"success"`
	Error         int64   `json:"error"`
	Timeout       int64   `json:"timeout"`
	SuccessRate   float64 `json:"success_rate"`
	AvgDurationMS float64 `json:"avg_duration_ms"`
}

type runDayRow struct {
	Date          string  `json:"date"`
	Runs          int64   `json:"runs"`
	Success       int64   `json:"success"`
	Error         int64   `json:"error"`
	Timeout       int64   `json:"timeout"`
	AvgDurationMS float64 `json:"avg_duration_ms"`
}

func finalizeRuns(total runTotals, durationSum int64) runTotals {
	if total.Runs > 0 {
		total.SuccessRate = round1(float64(total.Success) / float64(total.Runs) * 100)
		total.AvgDurationMS = round1(float64(durationSum) / float64(total.Runs))
	}
	return total
}

// AdminListRuns lists recorded code runs with optional language / status / code filters.
func (h *Handler) AdminListRuns(c *gin.Context) {
	page, pageSize, offset := pageParams(c, 20)
	query := h.DB.Model(&models.RunRecord{})
	if language := runner.NormalizeLanguage(c.Query("language")); language != "" {
		query = query.Where("language = ?", language)
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		if status != "success" && status != "error" && status != "timeout" {
			badRequest(c, "状态不正确")
			return
		}
		query = query.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + escapeLike(keyword) + "%"
		query = query.Where("code LIKE ? ESCAPE '\\'", like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询运行记录失败")
		return
	}
	var records []models.RunRecord
	if err := query.Order("created_at desc, id desc").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		fail(c, http.StatusInternalServerError, "查询运行记录失败")
		return
	}

	userIDs := make([]uint, 0, len(records))
	for _, rec := range records {
		if rec.UserID != nil {
			userIDs = append(userIDs, *rec.UserID)
		}
	}
	usernames := map[uint]string{}
	if len(userIDs) > 0 {
		var users []models.User
		h.DB.Select("id", "username").Where("id IN ?", userIDs).Find(&users)
		for _, u := range users {
			usernames[u.ID] = u.Username
		}
	}

	items := make([]gin.H, 0, len(records))
	for _, rec := range records {
		row := gin.H{
			"id":          rec.ID,
			"language":    rec.Language,
			"runner":      rec.Runner,
			"code":        rec.Code,
			"stdout":      rec.Stdout,
			"stderr":      rec.Stderr,
			"status":      rec.Status,
			"duration_ms": rec.DurationMS,
			"created_at":  rec.CreatedAt,
			"username":    "",
		}
		if rec.UserID != nil {
			row["user_id"] = *rec.UserID
			row["username"] = usernames[*rec.UserID]
		}
		items = append(items, row)
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

// AdminRunStats aggregates run records for the last N days: totals, per-language
// breakdown and a daily series for charts/tables.
func (h *Handler) AdminRunStats(c *gin.Context) {
	days := analyticsDays(c, 7)
	now := time.Now()
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))

	var records []models.RunRecord
	if err := h.DB.Select("id", "language", "status", "duration_ms", "created_at").
		Where("created_at >= ?", startDay).Find(&records).Error; err != nil {
		fail(c, http.StatusInternalServerError, "统计运行记录失败")
		return
	}

	daily := make([]runDayRow, days)
	dayIndex := make(map[string]int, days)
	for i := 0; i < days; i++ {
		date := eventDate(startDay.AddDate(0, 0, i))
		daily[i] = runDayRow{Date: date}
		dayIndex[date] = i
	}
	dayDurations := make([]int64, days)

	langTotals := map[string]*runTotals{}
	langDurations := map[string]int64{}
	var totals runTotals
	var totalDuration int64

	for _, rec := range records {
		totals.Runs++
		totalDuration += rec.DurationMS
		lang := rec.Language
		if lang == "" {
			lang = "unknown"
		}
		if langTotals[lang] == nil {
			langTotals[lang] = &runTotals{}
		}
		lt := langTotals[lang]
		lt.Runs++
		lt.AvgDurationMS += float64(rec.DurationMS)
		langDurations[lang] += rec.DurationMS
		switch rec.Status {
		case "success":
			totals.Success++
			lt.Success++
		case "timeout":
			totals.Timeout++
			lt.Timeout++
		default:
			totals.Error++
			lt.Error++
		}
		if idx, ok := dayIndex[eventDate(rec.CreatedAt)]; ok {
			d := &daily[idx]
			d.Runs++
			dayDurations[idx] += rec.DurationMS
			switch rec.Status {
			case "success":
				d.Success++
			case "timeout":
				d.Timeout++
			default:
				d.Error++
			}
		}
	}
	for i := range daily {
		if daily[i].Runs > 0 {
			daily[i].AvgDurationMS = round1(float64(dayDurations[i]) / float64(daily[i].Runs))
		}
	}

	byLanguage := make([]runLanguageRow, 0, len(langTotals))
	seen := map[string]bool{}
	appendLang := func(lang string) {
		lt := langTotals[lang]
		if lt == nil || seen[lang] {
			return
		}
		seen[lang] = true
		final := finalizeRuns(*lt, langDurations[lang])
		byLanguage = append(byLanguage, runLanguageRow{
			Language:      lang,
			Runs:          final.Runs,
			Success:       final.Success,
			Error:         final.Error,
			Timeout:       final.Timeout,
			SuccessRate:   final.SuccessRate,
			AvgDurationMS: final.AvgDurationMS,
		})
	}
	for _, lang := range runner.SupportedLanguages {
		appendLang(lang.ID)
	}
	extras := make([]string, 0)
	for lang := range langTotals {
		if !seen[lang] {
			extras = append(extras, lang)
		}
	}
	sort.Strings(extras)
	for _, lang := range extras {
		appendLang(lang)
	}

	c.JSON(http.StatusOK, gin.H{
		"days":        days,
		"totals":      finalizeRuns(totals, totalDuration),
		"by_language": byLanguage,
		"daily":       daily,
		"runner":      h.Runner.Name(),
	})
}
