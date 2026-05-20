package api

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jellyfin/jellyfin-go/internal/config"
)

// Ping handles the system ping endpoint.
func Ping(c *gin.Context) {
	c.String(http.StatusOK, "Jellyfin Server")
}

// PublicSystemInfo returns public system information (no auth required).
func PublicSystemInfo(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"LocalAddress":            "",
			"ServerName":              cfg.Server.ServerName,
			"Version":                 "10.10.0",
			"ProductName":             "Jellyfin Server (Go)",
			"OperatingSystem":         runtime.GOOS,
			"Id":                      getServerID(cfg),
			"StartupWizardCompleted":  isSetupComplete(cfg),
		})
	}
}

// SystemInfo returns full system information (auth required).
func SystemInfo(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		hostname, _ := os.Hostname()
		c.JSON(http.StatusOK, gin.H{
			"LocalAddress":             "",
			"ServerName":               cfg.Server.ServerName,
			"Version":                  "10.10.0",
			"ProductName":              "Jellyfin Server (Go)",
			"OperatingSystem":          runtime.GOOS,
			"OperatingSystemDisplayName": runtime.GOOS + " " + runtime.GOARCH,
			"Id":                       getServerID(cfg),
			"StartupWizardCompleted":   isSetupComplete(cfg),
			"HasPendingRestart":        false,
			"IsShuttingDown":           false,
			"WebSocketPortNumber":      cfg.Server.Port,
			"HasUpdateAvailable":       false,
			"SupportsLibraryMonitor":   true,
			"ProgramDataPath":          cfg.Paths.DataDir,
			"LogPath":                  cfg.Paths.LogDir,
			"InternalMetadataPath":     cfg.Paths.MetadataDir,
			"CachePath":               cfg.Paths.CacheDir,
			"TranscodingTempPath":      cfg.Paths.TranscodeDir,
			"SystemArchitecture":       runtime.GOARCH,
			"PackageName":              "jellyfin-go",
			"ServerHostname":           hostname,
		})
	}
}

// Restart triggers a server restart.
func Restart() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement graceful restart
		c.Status(http.StatusNoContent)
	}
}

// Shutdown triggers a server shutdown.
func Shutdown() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement graceful shutdown
		c.Status(http.StatusNoContent)
	}
}

// GetLogFiles returns a list of available log files.
func GetLogFiles(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		entries, err := os.ReadDir(cfg.Paths.LogDir)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var files []gin.H
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			files = append(files, gin.H{
				"DateCreated":  info.ModTime().Format(time.RFC3339),
				"DateModified": info.ModTime().Format(time.RFC3339),
				"Name":         entry.Name(),
				"Size":         info.Size(),
			})
		}

		c.JSON(http.StatusOK, files)
	}
}

// GetLogFile returns the content of a specific log file.
func GetLogFile(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Query("name")
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}
		// Prevent path traversal
		if containsPathTraversal(name) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file name"})
			return
		}
		filePath := cfg.Paths.LogDir + "/" + name
		c.File(filePath)
	}
}

// GetConfiguration returns the full server configuration.
func GetConfiguration(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, cfg)
	}
}

// UpdateConfiguration updates the server configuration.
func UpdateConfiguration(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement configuration update with validation
		c.Status(http.StatusNoContent)
	}
}

// GetNamedConfiguration returns a specific named configuration section.
func GetNamedConfiguration(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.Param("key")
		switch key {
		case "encoding":
			c.JSON(http.StatusOK, cfg.Encoding)
		case "dlna":
			c.JSON(http.StatusOK, cfg.DLNA)
		case "network":
			c.JSON(http.StatusOK, cfg.Network)
		case "branding":
			c.JSON(http.StatusOK, cfg.Branding)
		case "trickplay":
			c.JSON(http.StatusOK, cfg.Trickplay)
		default:
			c.JSON(http.StatusNotFound, gin.H{"error": "configuration not found"})
		}
	}
}

// UpdateNamedConfiguration updates a specific named configuration section.
func UpdateNamedConfiguration(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement
		c.Status(http.StatusNoContent)
	}
}

// BrandingConfig returns branding configuration.
func BrandingConfig(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"LoginDisclaimer": cfg.Branding.LoginDisclaimer,
			"CustomCss":       cfg.Branding.CustomCSS,
			"SplashscreenUrl": cfg.Branding.SplashscreenURL,
		})
	}
}

// BrandingCSS returns the custom CSS.
func BrandingCSS(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "text/css", []byte(cfg.Branding.CustomCSS))
	}
}

func getServerID(cfg *config.Config) string {
	// In a real implementation, this would be persisted
	return "00000000000000000000000000000001"
}

func isSetupComplete(cfg *config.Config) bool {
	// Check if the setup wizard has been completed
	_, err := os.Stat(cfg.Paths.DataDir + "/.setup_complete")
	return err == nil
}

func containsPathTraversal(path string) bool {
	return len(path) > 0 && (path[0] == '/' || path[0] == '\\' ||
		containsDotDot(path))
}

func containsDotDot(s string) bool {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '.' && s[i+1] == '.' {
			return true
		}
	}
	return false
}
