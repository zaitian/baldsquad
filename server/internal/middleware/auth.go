package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"baldsquad/server/internal/models"
)

type Claims struct {
	UserID       uint   `json:"uid"`
	Username     string `json:"username"`
	TokenVersion uint   `json:"ver"`
	jwt.RegisteredClaims
}

// TokenVersion normalizes the legacy zero value to 1.
func TokenVersion(user models.User) uint {
	if user.TokenVersion == 0 {
		return 1
	}
	return user.TokenVersion
}

func GenerateToken(user models.User, secret string, ttl time.Duration) (string, error) {
	claims := Claims{
		UserID:       user.ID,
		Username:     user.Username,
		TokenVersion: TokenVersion(user),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func bearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	if q := c.Query("token"); q != "" {
		return q
	}
	return ""
}

// IsStaffRole reports whether the role can manage course content.
func IsStaffRole(role string) bool {
	return role == "admin" || role == "teacher" || role == "assistant"
}

// HashAPIToken returns the storage hash for a personal access token.
func HashAPIToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

const contextAPITokenScopes = "api_token_scopes"

// ParseStoredScopes converts a stored comma-separated scope list into a slice.
// Tokens created before scopes existed have an empty value and keep full access.
func ParseStoredScopes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{"*"}
	}
	scopes, ok := NormalizeScopes([]string{raw})
	if !ok {
		return []string{ScopeRead}
	}
	return scopes
}

// OptionalAuth attaches the authenticated user when a valid JWT or personal API
// token (Authorization: Bearer bs_... or X-API-Key) is present.
func OptionalAuth(secret string, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := bearerToken(c)
		if tokenStr == "" {
			tokenStr = strings.TrimSpace(c.GetHeader("X-API-Key"))
		}
		if tokenStr != "" {
			authenticated := false
			if claims, err := ParseToken(tokenStr, secret); err == nil {
				var user models.User
				if err := db.First(&user, claims.UserID).Error; err == nil && user.Status == "active" && claims.TokenVersion == TokenVersion(user) {
					c.Set("user", &user)
					authenticated = true
				}
			}
			if !authenticated && strings.HasPrefix(tokenStr, "bs_") {
				var apiToken models.APIToken
				if err := db.Where("token_hash = ?", HashAPIToken(tokenStr)).First(&apiToken).Error; err == nil {
					var user models.User
					if err := db.First(&user, apiToken.UserID).Error; err == nil && user.Status == "active" {
						c.Set("user", &user)
						c.Set(contextAPITokenScopes, ParseStoredScopes(apiToken.Scopes))
						now := time.Now()
						db.Model(&models.APIToken{}).Where("id = ?", apiToken.ID).Update("last_used_at", now)
					}
				}
			}
		}
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, exists := c.Get("user"); !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil || user.Role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			return
		}
		c.Next()
	}
}

// RequireStaff allows admins, teachers and assistants to access content management APIs.
func RequireStaff() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil || !IsStaffRole(user.Role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "需要教师或管理员权限"})
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *models.User {
	v, exists := c.Get("user")
	if !exists {
		return nil
	}
	user, _ := v.(*models.User)
	return user
}
