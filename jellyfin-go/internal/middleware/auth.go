package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jellyfin/jellyfin-go/internal/auth"
)

const (
	// ContextKeyUserID is the context key for the authenticated user ID.
	ContextKeyUserID = "userId"
	// ContextKeyToken is the context key for the auth token.
	ContextKeyToken = "authToken"
	// ContextKeyIsAdmin is the context key for admin status.
	ContextKeyIsAdmin = "isAdmin"
)

// Auth returns a middleware that validates authentication tokens.
func Auth(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			return
		}

		authToken, err := authService.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		c.Set(ContextKeyUserID, authToken.UserID.String())
		c.Set(ContextKeyToken, authToken.AccessToken)
		c.Set(ContextKeyIsAdmin, authToken.User.Policy.IsAdministrator)
		c.Next()
	}
}

// extractToken gets the auth token from various sources.
func extractToken(c *gin.Context) string {
	// Check Authorization header
	if auth := c.GetHeader("Authorization"); auth != "" {
		// MediaBrowser Token="xxx"
		if strings.HasPrefix(auth, "MediaBrowser ") {
			params := parseMediaBrowserAuth(auth)
			if token, ok := params["Token"]; ok {
				return token
			}
		}
		// Bearer xxx
		if strings.HasPrefix(auth, "Bearer ") {
			return strings.TrimPrefix(auth, "Bearer ")
		}
	}

	// Check X-Emby-Authorization header
	if embyAuth := c.GetHeader("X-Emby-Authorization"); embyAuth != "" {
		params := parseMediaBrowserAuth(embyAuth)
		if token, ok := params["Token"]; ok {
			return token
		}
	}

	// Check X-Emby-Token header
	if token := c.GetHeader("X-Emby-Token"); token != "" {
		return token
	}

	// Check query parameter
	if token := c.Query("api_key"); token != "" {
		return token
	}
	if token := c.Query("ApiKey"); token != "" {
		return token
	}

	return ""
}

// parseMediaBrowserAuth parses a MediaBrowser authorization header.
// Format: MediaBrowser Client="name", Device="name", DeviceId="id", Version="ver", Token="token"
func parseMediaBrowserAuth(header string) map[string]string {
	result := make(map[string]string)
	// Remove prefix
	header = strings.TrimPrefix(header, "MediaBrowser ")
	header = strings.TrimPrefix(header, "Emby ")

	parts := strings.Split(header, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		eqIdx := strings.Index(part, "=")
		if eqIdx < 0 {
			continue
		}
		key := strings.TrimSpace(part[:eqIdx])
		value := strings.TrimSpace(part[eqIdx+1:])
		value = strings.Trim(value, "\"")
		result[key] = value
	}
	return result
}
