package api

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/auth"
	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/middleware"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/jellyfin/jellyfin-go/internal/services/session"
	"github.com/jellyfin/jellyfin-go/internal/services/users"
)

// AuthenticateByName handles username/password authentication.
func AuthenticateByName(authSvc *auth.Service, userSvc *users.Service, sessSvc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"Username"`
			Pw       string `json:"Pw"`
			Password string `json:"Password"` // legacy
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		password := req.Pw
		if password == "" {
			password = req.Password
		}

		// Extract client info from headers
		authHeader := c.GetHeader("X-Emby-Authorization")
		if authHeader == "" {
			authHeader = c.GetHeader("Authorization")
		}
		params := parseAuthHeader(authHeader)

		token, err := authSvc.AuthenticateByName(
			req.Username,
			password,
			params["Client"],
			params["DeviceId"],
			params["Device"],
			params["Version"],
		)
		if err != nil {
			switch err {
			case auth.ErrInvalidCredentials:
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user or password"})
			case auth.ErrUserDisabled:
				c.JSON(http.StatusForbidden, gin.H{"error": "User account is disabled"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Authentication failed"})
			}
			return
		}

		// Create session
		sessSvc.GetOrCreate(
			token.UserID,
			token.User.Name,
			params["Client"],
			params["DeviceId"],
			params["Device"],
			params["Version"],
			c.ClientIP(),
		)

		c.JSON(http.StatusOK, gin.H{
			"User":        sanitizeUser(&token.User),
			"AccessToken": token.AccessToken,
			"ServerId":    getServerID(nil),
		})
	}
}

// AuthenticateWithQuickConnect handles Quick Connect authentication.
func AuthenticateWithQuickConnect(authSvc *auth.Service, sessSvc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement Quick Connect flow
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Quick Connect not yet implemented"})
	}
}

// QuickConnectInitiate initiates a Quick Connect session.
func QuickConnectInitiate(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement Quick Connect
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Quick Connect not yet implemented"})
	}
}

// GetUsers returns all users.
func GetUsers(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		allUsers, err := svc.GetAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		result := make([]gin.H, 0, len(allUsers))
		for _, u := range allUsers {
			result = append(result, sanitizeUser(&u))
		}
		c.JSON(http.StatusOK, result)
	}
}

// GetCurrentUser returns the currently authenticated user.
func GetCurrentUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		user, err := svc.GetByID(userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		c.JSON(http.StatusOK, sanitizeUser(user))
	}
}

// GetUser returns a user by ID.
func GetUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := uuid.Parse(c.Param("userId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		user, err := svc.GetByID(userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		c.JSON(http.StatusOK, sanitizeUser(user))
	}
}

// CreateUser creates a new user.
func CreateUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, _ := c.Get(middleware.ContextKeyIsAdmin)
		if !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}

		var req struct {
			Name     string `json:"Name"`
			Password string `json:"Password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		user, err := svc.Create(req.Name, req.Password)
		if err != nil {
			if err == users.ErrUserExists {
				c.JSON(http.StatusConflict, gin.H{"error": "user already exists"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, sanitizeUser(user))
	}
}

// UpdateUser updates user information.
func UpdateUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement full user update
		c.Status(http.StatusNoContent)
	}
}

// DeleteUser deletes a user.
func DeleteUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, _ := c.Get(middleware.ContextKeyIsAdmin)
		if !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}

		userID, err := uuid.Parse(c.Param("userId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		if err := svc.Delete(userID); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		c.Status(http.StatusNoContent)
	}
}

// UpdatePassword updates a user's password.
func UpdatePassword(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := uuid.Parse(c.Param("userId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		var req struct {
			CurrentPw    string `json:"CurrentPw"`
			NewPw        string `json:"NewPw"`
			ResetPassword bool  `json:"ResetPassword"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		if req.ResetPassword {
			req.NewPw = ""
		}

		if err := svc.UpdatePassword(userID, req.CurrentPw, req.NewPw); err != nil {
			if err == users.ErrInvalidPassword {
				c.JSON(http.StatusForbidden, gin.H{"error": "invalid current password"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.Status(http.StatusNoContent)
	}
}

// UpdatePolicy updates a user's policy.
func UpdatePolicy(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, _ := c.Get(middleware.ContextKeyIsAdmin)
		if !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			return
		}

		// TODO: implement policy update
		c.Status(http.StatusNoContent)
	}
}

// UpdateUserConfig updates user configuration.
func UpdateUserConfig(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement user config update
		c.Status(http.StatusNoContent)
	}
}

// GetDisplayPreferences returns display preferences.
func GetDisplayPreferences(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Id":                c.Param("displayPrefsId"),
			"SortBy":           "SortName",
			"SortOrder":        "Ascending",
			"RememberIndexing": false,
			"RememberSorting":  false,
			"CustomPrefs":      gin.H{},
		})
	}
}

// UpdateDisplayPreferences updates display preferences.
func UpdateDisplayPreferences(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Startup handlers

// GetStartupConfig returns startup configuration.
func GetStartupConfig(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"UICulture":          cfg.Library.PreferredLanguage,
			"MetadataCountryCode": cfg.Library.MetadataCountryCode,
			"PreferredMetadataLanguage": cfg.Library.PreferredLanguage,
		})
	}
}

// UpdateStartupConfig updates startup configuration.
func UpdateStartupConfig(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			UICulture                 string `json:"UICulture"`
			MetadataCountryCode       string `json:"MetadataCountryCode"`
			PreferredMetadataLanguage string `json:"PreferredMetadataLanguage"`
		}
		if err := c.ShouldBindJSON(&req); err == nil {
			if req.PreferredMetadataLanguage != "" {
				cfg.Library.PreferredLanguage = req.PreferredMetadataLanguage
			}
			if req.MetadataCountryCode != "" {
				cfg.Library.MetadataCountryCode = req.MetadataCountryCode
			}
		}
		c.Status(http.StatusNoContent)
	}
}

// CompleteStartup marks the setup wizard as complete.
func CompleteStartup(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create marker file
		f, err := createSetupMarker(cfg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		f.Close()
		c.Status(http.StatusNoContent)
	}
}

// GetStartupUser returns the initial user during setup.
func GetStartupUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Name":     "",
			"Password": "",
		})
	}
}

// SetStartupUser creates the initial admin user during setup.
func SetStartupUser(svc *users.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name     string `json:"Name"`
			Password string `json:"Password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		user, err := svc.Create(req.Name, req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user.Policy.IsAdministrator = true
		svc.Update(user)

		c.Status(http.StatusNoContent)
	}
}

// Helper functions

func sanitizeUser(u *entities.User) gin.H {
	if u == nil {
		return nil
	}
	return gin.H{
		"Id":                    u.ID,
		"Name":                  u.Name,
		"ServerId":              getServerID(nil),
		"HasPassword":           u.HasPassword,
		"HasConfiguredPassword": u.HasConfiguredPassword,
		"EnableAutoLogin":       u.EnableAutoLogin,
		"LastLoginDate":         u.LastLoginDate,
		"LastActivityDate":      u.LastActivityDate,
		"DateCreated":           u.DateCreated,
		"Policy":                u.Policy,
		"Configuration":         u.Configuration,
	}
}

func parseAuthHeader(header string) map[string]string {
	result := make(map[string]string)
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

func createSetupMarker(cfg *config.Config) (*os.File, error) {
	return os.Create(cfg.Paths.DataDir + "/.setup_complete")
}
