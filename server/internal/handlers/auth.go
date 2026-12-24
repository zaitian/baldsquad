package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"baldsquad/server/internal/middleware"
	"baldsquad/server/internal/models"
)

const tokenTTL = 7 * 24 * time.Hour

func loginKey(c *gin.Context, account string) string {
	return c.ClientIP() + "|" + strings.ToLower(strings.TrimSpace(account))
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if !bindJSON(c, &req) {
		return
	}
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	if len(username) < 3 || len(username) > 32 {
		badRequest(c, "用户名长度需要在 3-32 个字符之间")
		return
	}
	if len(req.Password) < 6 || len(req.Password) > 64 {
		badRequest(c, "密码长度需要在 6-64 个字符之间")
		return
	}
	if email != "" && !validEmail(email) {
		badRequest(c, "邮箱格式不正确")
		return
	}
	var existing int64
	h.DB.Model(&models.User{}).Where("username = ?", username).Count(&existing)
	if existing > 0 {
		fail(c, http.StatusConflict, "用户名已被占用")
		return
	}
	if email != "" {
		h.DB.Model(&models.User{}).Where("email = ?", email).Count(&existing)
		if existing > 0 {
			fail(c, http.StatusConflict, "邮箱已被注册")
			return
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, http.StatusInternalServerError, "注册失败")
		return
	}
	user := models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "student",
		Status:       "active",
	}
	if err := h.DB.Create(&user).Error; err != nil {
		fail(c, http.StatusInternalServerError, "注册失败")
		return
	}
	h.emitWebhook("user.registered", gin.H{"user_id": user.ID, "username": user.Username, "email": user.Email})
	h.respondWithToken(c, user, "注册成功")
}

type loginRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if !bindJSON(c, &req) {
		return
	}
	account := strings.TrimSpace(req.Account)
	if account == "" || req.Password == "" {
		badRequest(c, "请输入账号和密码")
		return
	}
	key := loginKey(c, account)
	if blocked, wait := h.loginGuard.Blocked(key, time.Now()); blocked {
		minutes := int(wait.Minutes()) + 1
		fail(c, http.StatusTooManyRequests, fmt.Sprintf("登录失败次数过多，请 %d 分钟后再试", minutes))
		return
	}
	var user models.User
	if err := h.DB.Where("username = ? OR email = ?", account, strings.ToLower(account)).First(&user).Error; err != nil {
		h.loginGuard.RecordFailure(key, time.Now())
		fail(c, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		h.loginGuard.RecordFailure(key, time.Now())
		fail(c, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	if user.Status != "active" {
		fail(c, http.StatusForbidden, "账号已被禁用，请联系管理员")
		return
	}
	h.loginGuard.Reset(key)
	h.respondWithToken(c, user, "登录成功")
}

func (h *Handler) Logout(c *gin.Context) {
	user := currentUser(c)
	if user == nil {
		fail(c, http.StatusUnauthorized, "请先登录")
		return
	}
	if err := h.DB.Model(&models.User{}).Where("id = ?", user.ID).
		UpdateColumn("token_version", gorm.Expr("token_version + 1")).Error; err != nil {
		fail(c, http.StatusInternalServerError, "退出登录失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已退出登录"})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	user := currentUser(c)
	if user == nil {
		fail(c, http.StatusUnauthorized, "请先登录")
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.OldPassword == "" || req.NewPassword == "" {
		badRequest(c, "请输入原密码和新密码")
		return
	}
	if len(req.NewPassword) < 6 || len(req.NewPassword) > 64 {
		badRequest(c, "新密码长度需要在 6-64 个字符之间")
		return
	}
	if req.OldPassword == req.NewPassword {
		badRequest(c, "新密码不能与原密码相同")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)) != nil {
		fail(c, http.StatusBadRequest, "原密码不正确")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		fail(c, http.StatusInternalServerError, "修改密码失败")
		return
	}
	err = h.DB.Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
		"password_hash":        string(hash),
		"must_change_password": false,
		"token_version":        gorm.Expr("token_version + 1"),
	}).Error
	if err != nil {
		fail(c, http.StatusInternalServerError, "修改密码失败")
		return
	}
	var updated models.User
	if err := h.DB.First(&updated, user.ID).Error; err != nil {
		fail(c, http.StatusInternalServerError, "修改密码失败")
		return
	}
	h.respondWithToken(c, updated, "密码修改成功")
}

func (h *Handler) respondWithToken(c *gin.Context, user models.User, message string) {
	token, err := middleware.GenerateToken(user, h.Cfg.JWTSecret, tokenTTL)
	if err != nil {
		fail(c, http.StatusInternalServerError, "生成登录凭证失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": message,
		"token":   token,
		"user":    authUserPayload(user),
	})
}

func authUserPayload(user models.User) gin.H {
	return gin.H{
		"id":                   user.ID,
		"username":             user.Username,
		"email":                user.Email,
		"avatar":               user.Avatar,
		"role":                 user.Role,
		"must_change_password": user.MustChangePassword,
		"created_at":           user.CreatedAt,
	}
}

func (h *Handler) Me(c *gin.Context) {
	user := currentUser(c)
	if user == nil {
		fail(c, http.StatusUnauthorized, "请先登录")
		return
	}
	c.JSON(http.StatusOK, authUserPayload(*user))
}
