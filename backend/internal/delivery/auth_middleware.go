package delivery

import (
	"net/http"
	"strconv"
	"strings"

	"edumatch/config"
	"edumatch/pkg/jwt_util"
	"github.com/gin-gonic/gin"
)

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			return strings.TrimSpace(parts[1])
		}
	}
	return c.Query("token")
}

// AuthMiddleware validates JWT and populates userID and userRole in Gin context.
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
			return
		}
		userID, role, err := jwt_util.ValidateAccessTokenClaims(cfg, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Недействительный или истекший токен", "details": err.Error()})
			return
		}
		c.Set("userID", strconv.FormatInt(userID, 10))
		c.Set("userRole", role)
		c.Next()
	}
}

// OptionalAuthMiddleware populates userID and userRole if a valid token is provided.
func OptionalAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token != "" {
			if userID, role, err := jwt_util.ValidateAccessTokenClaims(cfg, token); err == nil {
				c.Set("userID", strconv.FormatInt(userID, 10))
				c.Set("userRole", role)
			}
		}
		c.Next()
	}
}

// RequireRoles ensures the authenticated user has one of the allowed roles.
func RequireRoles(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]bool, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = true
	}
	return func(c *gin.Context) {
		roleVal, exists := c.Get("userRole")
		role, _ := roleVal.(string)
		if !exists || !allowedSet[role] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав для выполнения этого действия"})
			return
		}
		c.Next()
	}
}
