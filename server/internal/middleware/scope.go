package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Personal API token scopes. A token with no stored scopes is treated as a legacy
// token and keeps full access (wildcard).
const (
	ScopeRead          = "read"
	ScopeLearningWrite = "learning:write"
	ScopeCommentWrite  = "comment:write"
	ScopeRunWrite      = "run:write"
	ScopeManage        = "manage"
)

// ScopeCatalog lists every supported scope in display order.
var ScopeCatalog = []string{ScopeRead, ScopeLearningWrite, ScopeCommentWrite, ScopeRunWrite, ScopeManage}

func IsKnownScope(scope string) bool {
	for _, s := range ScopeCatalog {
		if s == scope {
			return true
		}
	}
	return false
}

// NormalizeScopes validates, trims and de-duplicates a list of scopes.
// It returns false when any scope is unknown or the list ends up empty.
func NormalizeScopes(scopes []string) ([]string, bool) {
	seen := map[string]bool{}
	out := make([]string, 0, len(scopes))
	for _, raw := range scopes {
		for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ' ' || r == '，' || r == '|'
		}) {
			scope := strings.TrimSpace(part)
			if scope == "" {
				continue
			}
			if !IsKnownScope(scope) {
				return nil, false
			}
			if !seen[scope] {
				seen[scope] = true
				out = append(out, scope)
			}
		}
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

// APITokenScopes returns the scopes attached by OptionalAuth and whether the
// request was authenticated with a personal API token (rather than a JWT).
func APITokenScopes(c *gin.Context) ([]string, bool) {
	v, exists := c.Get(contextAPITokenScopes)
	if !exists {
		return nil, false
	}
	scopes, _ := v.([]string)
	return scopes, true
}

func hasScope(scopes []string, scope string) bool {
	for _, s := range scopes {
		if s == "*" || s == scope {
			return true
		}
	}
	return false
}

// RequireAPITokenScope enforces personal API token scopes based on HTTP method and path.
// JWT-authenticated sessions (the web UI) are not affected.
func RequireAPITokenScope() gin.HandlerFunc {
	return func(c *gin.Context) {
		scopes, isAPIToken := APITokenScopes(c)
		if !isAPIToken {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		method := c.Request.Method

		// Account security endpoints are session-only.
		if strings.HasPrefix(path, "/api/auth/password") ||
			strings.HasPrefix(path, "/api/auth/logout") ||
			strings.HasPrefix(path, "/api/me/tokens") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "访问令牌不能用于账号安全操作，请使用登录会话"})
			return
		}

		required := ""
		switch {
		case strings.HasPrefix(path, "/api/admin/"):
			required = ScopeManage
		case method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions:
			required = ScopeRead
		case strings.HasPrefix(path, "/api/analytics/"):
			required = "" // anonymous tracking endpoints
		case (method == http.MethodPost && strings.HasSuffix(path, "/comments")) ||
			(method == http.MethodDelete && strings.HasPrefix(path, "/api/comments/")):
			required = ScopeCommentWrite
		case method == http.MethodPost && path == "/api/run":
			required = ScopeRunWrite
		default:
			required = ScopeLearningWrite
		}
		if required != "" && !hasScope(scopes, required) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "访问令牌缺少权限：" + required})
			return
		}
		c.Next()
	}
}
