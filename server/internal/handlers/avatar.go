package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"baldsquad/server/internal/models"
)

func validateAvatar(avatar string) string {
	avatar = strings.TrimSpace(avatar)
	if avatar == "" {
		return ""
	}
	if strings.HasPrefix(avatar, "/api/uploads/") {
		name := strings.TrimPrefix(avatar, "/api/uploads/")
		if !uploadNamePattern.MatchString(name) || strings.Contains(name, "..") {
			return "头像地址不正确"
		}
		return ""
	}
	return validateCover(avatar)
}

// UpdateAvatar sets the current user's avatar to an emoji/short text icon or an image URL.
func (h *Handler) UpdateAvatar(c *gin.Context) {
	user := currentUser(c)
	var req struct {
		Avatar string `json:"avatar"`
	}
	if !bindJSON(c, &req) {
		return
	}
	avatar := cleanUserText(req.Avatar)
	if msg := validateAvatar(avatar); msg != "" {
		badRequest(c, msg)
		return
	}
	if err := h.DB.Model(&models.User{}).Where("id = ?", user.ID).Update("avatar", avatar).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新头像失败")
		return
	}
	var updated models.User
	if err := h.DB.First(&updated, user.ID).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新头像失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": authUserPayload(updated)})
}

// UploadAvatar uploads an image and uses it as the current user's avatar.
func (h *Handler) UploadAvatar(c *gin.Context) {
	user := currentUser(c)
	url, _, _, _, ok := h.storeUploadedImage(c)
	if !ok {
		return
	}
	if err := h.DB.Model(&models.User{}).Where("id = ?", user.ID).Update("avatar", url).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新头像失败")
		return
	}
	var updated models.User
	if err := h.DB.First(&updated, user.ID).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新头像失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": url, "user": authUserPayload(updated)})
}
