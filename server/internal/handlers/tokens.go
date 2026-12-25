package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/middleware"
	"baldsquad/server/internal/models"
)

const maxAPITokensPerUser = 10

func generateAPIToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return "bs_" + hex.EncodeToString(buf)
}

func apiTokenRow(t *models.APIToken) gin.H {
	scopes := middleware.ParseStoredScopes(t.Scopes)
	if len(scopes) == 1 && scopes[0] == "*" {
		scopes = middleware.ScopeCatalog
	}
	return gin.H{
		"id":           t.ID,
		"name":         t.Name,
		"prefix":       t.Prefix,
		"scopes":       scopes,
		"last_used_at": t.LastUsedAt,
		"created_at":   t.CreatedAt,
	}
}

// ListAPITokens lists the current user's personal access tokens (without secrets).
func (h *Handler) ListAPITokens(c *gin.Context) {
	user := currentUser(c)
	var tokens []models.APIToken
	h.DB.Where("user_id = ?", user.ID).Order("created_at desc, id desc").Find(&tokens)
	items := make([]gin.H, 0, len(tokens))
	for i := range tokens {
		items = append(items, apiTokenRow(&tokens[i]))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// CreateAPIToken creates a new personal access token and returns the plaintext once.
func (h *Handler) CreateAPIToken(c *gin.Context) {
	user := currentUser(c)
	var req struct {
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
	}
	if !bindJSON(c, &req) {
		return
	}
	name, msg := validatePlainText(req.Name, "令牌名称", 40, false)
	if msg != "" {
		badRequest(c, msg)
		return
	}
	requested := req.Scopes
	if len(requested) == 0 {
		requested = []string{middleware.ScopeRead}
	}
	scopes, ok := middleware.NormalizeScopes(requested)
	if !ok {
		badRequest(c, "包含不支持的权限范围")
		return
	}
	var count int64
	h.DB.Model(&models.APIToken{}).Where("user_id = ?", user.ID).Count(&count)
	if count >= maxAPITokensPerUser {
		badRequest(c, "最多创建 10 个访问令牌，请先删除不再使用的令牌")
		return
	}
	token := generateAPIToken()
	if token == "" {
		fail(c, http.StatusInternalServerError, "生成令牌失败")
		return
	}
	record := models.APIToken{
		UserID:    user.ID,
		Name:      name,
		Prefix:    token[:11],
		TokenHash: middleware.HashAPIToken(token),
		Scopes:    strings.Join(scopes, ","),
	}
	if err := h.DB.Create(&record).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建令牌失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"item":  apiTokenRow(&record),
	})
}

// DeleteAPIToken revokes one of the current user's personal access tokens.
func (h *Handler) DeleteAPIToken(c *gin.Context) {
	user := currentUser(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		badRequest(c, "令牌 ID 不正确")
		return
	}
	res := h.DB.Where("id = ? AND user_id = ?", id, user.ID).Delete(&models.APIToken{})
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, "删除令牌失败")
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "令牌不存在")
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
