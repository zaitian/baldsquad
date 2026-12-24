package handlers

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

type noteItem struct {
	Note    models.Note
	Chapter models.Chapter
	Course  models.Course
}

func (h *Handler) collectUserNotes(userID uint) []noteItem {
	var notes []models.Note
	h.DB.Where("user_id = ? AND content <> ''", userID).Order("updated_at desc, id desc").Limit(500).Find(&notes)
	items := make([]noteItem, 0, len(notes))
	for _, note := range notes {
		var chapter models.Chapter
		if err := h.DB.First(&chapter, note.ChapterID).Error; err != nil {
			continue
		}
		var course models.Course
		if err := h.DB.First(&course, chapter.CourseID).Error; err != nil {
			continue
		}
		items = append(items, noteItem{Note: note, Chapter: chapter, Course: course})
	}
	return items
}

// MyNotes returns the user's notes grouped by course, optionally filtered by keyword.
func (h *Handler) MyNotes(c *gin.Context) {
	user := currentUser(c)
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	items := h.collectUserNotes(user.ID)

	type group struct {
		course models.Course
		notes  []gin.H
	}
	order := make([]uint, 0)
	groups := map[uint]*group{}
	total := 0
	for _, item := range items {
		if keyword != "" {
			haystack := strings.ToLower(item.Note.Content + " " + item.Chapter.Title + " " + item.Course.Title)
			if !strings.Contains(haystack, keyword) {
				continue
			}
		}
		g := groups[item.Course.ID]
		if g == nil {
			g = &group{course: item.Course}
			groups[item.Course.ID] = g
			order = append(order, item.Course.ID)
		}
		g.notes = append(g.notes, gin.H{
			"id":            item.Note.ID,
			"chapter_id":    item.Chapter.ID,
			"chapter_title": item.Chapter.Title,
			"chapter_slug":  item.Chapter.Slug,
			"course_slug":   item.Course.Slug,
			"content":       item.Note.Content,
			"updated_at":    item.Note.UpdatedAt,
		})
		total++
	}
	rows := make([]gin.H, 0, len(order))
	for _, id := range order {
		g := groups[id]
		rows = append(rows, gin.H{
			"course_id":    id,
			"course_title": g.course.Title,
			"course_slug":  g.course.Slug,
			"notes":        g.notes,
		})
	}
	c.JSON(http.StatusOK, gin.H{"keyword": keyword, "total": total, "groups": rows})
}

// ExportNotes downloads all notes as a Markdown document grouped by course.
func (h *Handler) ExportNotes(c *gin.Context) {
	user := currentUser(c)
	items := h.collectUserNotes(user.ID)

	var b strings.Builder
	b.WriteString("# 我的学习笔记\n\n")
	b.WriteString("> 导出时间：" + time.Now().Format("2006-01-02 15:04") + "\n>\n")
	b.WriteString(fmt.Sprintf("> 共计 %d 条笔记\n\n", len(items)))

	order := make([]uint, 0)
	byCourse := map[uint][]noteItem{}
	courses := map[uint]models.Course{}
	for _, item := range items {
		if byCourse[item.Course.ID] == nil {
			order = append(order, item.Course.ID)
			courses[item.Course.ID] = item.Course
		}
		byCourse[item.Course.ID] = append(byCourse[item.Course.ID], item)
	}
	if len(order) == 0 {
		b.WriteString("暂无笔记。\n")
	}
	for _, courseID := range order {
		course := courses[courseID]
		b.WriteString("## " + course.Title + "\n\n")
		for _, item := range byCourse[courseID] {
			b.WriteString("### " + item.Chapter.Title + "\n\n")
			b.WriteString(fmt.Sprintf("> 更新时间：%s · 章节：`%s/%s`\n\n",
				item.Note.UpdatedAt.Format("2006-01-02 15:04"), item.Course.Slug, item.Chapter.Slug))
			b.WriteString(strings.TrimSpace(item.Note.Content) + "\n\n---\n\n")
		}
	}
	filename := "notes-" + time.Now().Format("20060102") + ".md"
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(b.String()))
}

// MyCalendar returns recent study activity, current/longest streaks based on
// completed chapters, quiz attempts and note updates.
func (h *Handler) MyCalendar(c *gin.Context) {
	user := currentUser(c)
	days := 70
	if raw, err := strconv.Atoi(c.DefaultQuery("days", "70")); err == nil && raw >= 7 {
		days = raw
	}
	if days > 120 {
		days = 120
	}

	type dayData struct {
		Completed int
		Quizzes   int
		Notes     int
	}
	activity := map[string]*dayData{}
	get := func(date string) *dayData {
		d := activity[date]
		if d == nil {
			d = &dayData{}
			activity[date] = d
		}
		return d
	}

	var progresses []models.Progress
	h.DB.Where("user_id = ? AND completed = ?", user.ID, true).Find(&progresses)
	for _, p := range progresses {
		get(eventDate(p.UpdatedAt)).Completed++
	}
	var attempts []models.QuizAttempt
	h.DB.Where("user_id = ?", user.ID).Find(&attempts)
	for _, a := range attempts {
		get(eventDate(a.CreatedAt)).Quizzes++
	}
	var notes []models.Note
	h.DB.Where("user_id = ? AND content <> ''", user.ID).Find(&notes)
	for _, n := range notes {
		get(eventDate(n.UpdatedAt)).Notes++
	}

	dates := make([]string, 0, len(activity))
	for d := range activity {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	longest, run := 0, 0
	var prev time.Time
	for _, d := range dates {
		t, err := time.ParseInLocation("2006-01-02", d, time.Local)
		if err != nil {
			continue
		}
		if !prev.IsZero() && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = t
	}

	now := time.Now()
	activeOn := func(t time.Time) bool { return activity[eventDate(t)] != nil }
	cursor := now
	if !activeOn(cursor) {
		cursor = now.AddDate(0, 0, -1)
	}
	current := 0
	for activeOn(cursor) {
		current++
		cursor = cursor.AddDate(0, 0, -1)
	}

	calendar := make([]gin.H, 0, days)
	for i := days - 1; i >= 0; i-- {
		date := eventDate(now.AddDate(0, 0, -i))
		if d := activity[date]; d != nil {
			calendar = append(calendar, gin.H{
				"date": date, "active": true,
				"completed_chapters": d.Completed, "quizzes": d.Quizzes, "notes": d.Notes,
			})
		} else {
			calendar = append(calendar, gin.H{
				"date": date, "active": false,
				"completed_chapters": 0, "quizzes": 0, "notes": 0,
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"days":              days,
		"streak_current":    current,
		"streak_longest":    longest,
		"total_active_days": len(dates),
		"calendar":          calendar,
	})
}
