package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"

	"baldsquad/server/internal/models"
)

const (
	siteKeyName         = "site_name"
	siteKeyDescription  = "site_description"
	siteKeyFooter       = "site_footer"
	siteKeyAnnouncement = "site_announcement"
	siteKeyTheme        = "theme_preset"
)

var defaultSiteSettings = map[string]string{
	siteKeyName:         "BaldSquad",
	siteKeyDescription:  "面向编程初学者的在线教程学习平台",
	siteKeyFooter:       "图文教程 · 在线运行代码 · 测验练习 · 学习进度记录",
	siteKeyAnnouncement: "",
	siteKeyTheme:        "blue",
}

var allowedThemePresets = map[string]bool{
	"blue": true, "emerald": true, "violet": true, "amber": true,
}

func (h *Handler) siteSettings() map[string]string {
	out := make(map[string]string, len(defaultSiteSettings))
	for key, value := range defaultSiteSettings {
		out[key] = value
	}
	var rows []models.SiteSetting
	h.DB.Find(&rows)
	for _, row := range rows {
		if _, ok := defaultSiteSettings[row.Key]; ok {
			out[row.Key] = row.Value
		}
	}
	return out
}

func siteConfigPayload(settings map[string]string) gin.H {
	return gin.H{
		"site_name":    settings[siteKeyName],
		"description":  settings[siteKeyDescription],
		"footer_text":  settings[siteKeyFooter],
		"announcement": settings[siteKeyAnnouncement],
		"theme_preset": settings[siteKeyTheme],
	}
}

// GetSiteConfig returns public site branding and theme settings.
func (h *Handler) GetSiteConfig(c *gin.Context) {
	if cached, ok := h.cache.Get("site_config"); ok {
		c.JSON(http.StatusOK, cached)
		return
	}
	payload := gin.H{"config": siteConfigPayload(h.siteSettings())}
	h.cache.Set("site_config", payload)
	c.JSON(http.StatusOK, payload)
}

// AdminGetSiteConfig returns the current site settings for editing.
func (h *Handler) AdminGetSiteConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"config": siteConfigPayload(h.siteSettings()), "themes": []string{"blue", "emerald", "violet", "amber"}})
}

// AdminUpdateSiteConfig updates site branding and theme settings.
func (h *Handler) AdminUpdateSiteConfig(c *gin.Context) {
	var req struct {
		SiteName     string `json:"site_name"`
		Description  string `json:"description"`
		FooterText   string `json:"footer_text"`
		Announcement string `json:"announcement"`
		ThemePreset  string `json:"theme_preset"`
	}
	if !bindJSON(c, &req) {
		return
	}
	name, msg := validatePlainText(req.SiteName, "站点名称", 40, false)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	description, msg := validatePlainText(req.Description, "站点简介", 200, true)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	footer, msg := validatePlainText(req.FooterText, "页脚文案", 200, true)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	announcement, msg := validatePlainText(req.Announcement, "公告内容", 200, true)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	theme := strings.ToLower(strings.TrimSpace(req.ThemePreset))
	if theme == "" {
		theme = "blue"
	}
	if !allowedThemePresets[theme] {
		badRequest(c, "主题预设不正确")
		return
	}

	updates := map[string]string{
		siteKeyName:         name,
		siteKeyDescription:  description,
		siteKeyFooter:       footer,
		siteKeyAnnouncement: announcement,
		siteKeyTheme:        theme,
	}
	for key, value := range updates {
		setting := models.SiteSetting{Key: key, Value: value, UpdatedAt: time.Now()}
		if err := h.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "key"}},
			DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
		}).Create(&setting).Error; err != nil {
			fail(c, http.StatusInternalServerError, "保存站点配置失败")
			return
		}
	}
	h.cache.Delete("site_config")
	c.JSON(http.StatusOK, gin.H{"config": siteConfigPayload(h.siteSettings())})
}
