package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Scheduled Tasks handlers

// GetScheduledTasks returns all scheduled tasks.
func GetScheduledTasks() gin.HandlerFunc {
	return func(c *gin.Context) {
		tasks := []gin.H{
			{
				"Name":            "Scan Media Library",
				"Id":              "library-scan",
				"Description":     "Scans media library folders for new or updated content",
				"Category":        "Library",
				"State":           "Idle",
				"CurrentProgress": nil,
			},
			{
				"Name":            "Refresh Metadata",
				"Id":              "metadata-refresh",
				"Description":     "Downloads missing metadata from the internet",
				"Category":        "Library",
				"State":           "Idle",
				"CurrentProgress": nil,
			},
			{
				"Name":            "Generate Trickplay Images",
				"Id":              "trickplay-gen",
				"Description":     "Generates trickplay (preview) thumbnail images",
				"Category":        "Library",
				"State":           "Idle",
				"CurrentProgress": nil,
			},
			{
				"Name":            "Clean Cache",
				"Id":              "cache-clean",
				"Description":     "Removes old cache files",
				"Category":        "Maintenance",
				"State":           "Idle",
				"CurrentProgress": nil,
			},
			{
				"Name":            "Optimize Database",
				"Id":              "db-optimize",
				"Description":     "Runs optimization on the database",
				"Category":        "Maintenance",
				"State":           "Idle",
				"CurrentProgress": nil,
			},
		}
		c.JSON(http.StatusOK, tasks)
	}
}

// GetScheduledTask returns a specific task.
func GetScheduledTask() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Id":    c.Param("taskId"),
			"State": "Idle",
		})
	}
}

// StartTask starts a scheduled task.
func StartTask() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement task execution
		c.Status(http.StatusNoContent)
	}
}

// StopTask stops a running task.
func StopTask() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Plugin handlers

// GetPlugins returns installed plugins.
func GetPlugins() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, []interface{}{})
	}
}

// EnablePlugin enables a plugin.
func EnablePlugin() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// DisablePlugin disables a plugin.
func DisablePlugin() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// UninstallPlugin removes a plugin.
func UninstallPlugin() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Activity log handler

// GetActivityLog returns activity log entries.
func GetActivityLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Items":            []interface{}{},
			"TotalRecordCount": 0,
		})
	}
}

// Localization handlers

// GetCultures returns available cultures/languages.
func GetCultures() gin.HandlerFunc {
	return func(c *gin.Context) {
		cultures := []gin.H{
			{"Name": "English", "DisplayName": "English", "TwoLetterISOLanguageName": "en", "ThreeLetterISOLanguageName": "eng"},
			{"Name": "Chinese", "DisplayName": "中文", "TwoLetterISOLanguageName": "zh", "ThreeLetterISOLanguageName": "chi"},
			{"Name": "French", "DisplayName": "Français", "TwoLetterISOLanguageName": "fr", "ThreeLetterISOLanguageName": "fre"},
			{"Name": "German", "DisplayName": "Deutsch", "TwoLetterISOLanguageName": "de", "ThreeLetterISOLanguageName": "ger"},
			{"Name": "Spanish", "DisplayName": "Español", "TwoLetterISOLanguageName": "es", "ThreeLetterISOLanguageName": "spa"},
			{"Name": "Japanese", "DisplayName": "日本語", "TwoLetterISOLanguageName": "ja", "ThreeLetterISOLanguageName": "jpn"},
			{"Name": "Korean", "DisplayName": "한국어", "TwoLetterISOLanguageName": "ko", "ThreeLetterISOLanguageName": "kor"},
			{"Name": "Russian", "DisplayName": "Русский", "TwoLetterISOLanguageName": "ru", "ThreeLetterISOLanguageName": "rus"},
			{"Name": "Portuguese", "DisplayName": "Português", "TwoLetterISOLanguageName": "pt", "ThreeLetterISOLanguageName": "por"},
			{"Name": "Italian", "DisplayName": "Italiano", "TwoLetterISOLanguageName": "it", "ThreeLetterISOLanguageName": "ita"},
		}
		c.JSON(http.StatusOK, cultures)
	}
}

// GetCountries returns available countries.
func GetCountries() gin.HandlerFunc {
	return func(c *gin.Context) {
		countries := []gin.H{
			{"Name": "United States", "DisplayName": "United States", "TwoLetterISORegionName": "US"},
			{"Name": "United Kingdom", "DisplayName": "United Kingdom", "TwoLetterISORegionName": "GB"},
			{"Name": "Canada", "DisplayName": "Canada", "TwoLetterISORegionName": "CA"},
			{"Name": "Australia", "DisplayName": "Australia", "TwoLetterISORegionName": "AU"},
			{"Name": "Germany", "DisplayName": "Germany", "TwoLetterISORegionName": "DE"},
			{"Name": "France", "DisplayName": "France", "TwoLetterISORegionName": "FR"},
			{"Name": "Japan", "DisplayName": "Japan", "TwoLetterISORegionName": "JP"},
			{"Name": "China", "DisplayName": "China", "TwoLetterISORegionName": "CN"},
		}
		c.JSON(http.StatusOK, countries)
	}
}

// GetParentalRatings returns parental rating systems.
func GetParentalRatings() gin.HandlerFunc {
	return func(c *gin.Context) {
		ratings := []gin.H{
			{"Name": "G", "Value": 1},
			{"Name": "PG", "Value": 5},
			{"Name": "PG-13", "Value": 7},
			{"Name": "R", "Value": 9},
			{"Name": "NC-17", "Value": 10},
			{"Name": "TV-Y", "Value": 1},
			{"Name": "TV-Y7", "Value": 3},
			{"Name": "TV-G", "Value": 4},
			{"Name": "TV-PG", "Value": 5},
			{"Name": "TV-14", "Value": 7},
			{"Name": "TV-MA", "Value": 9},
		}
		c.JSON(http.StatusOK, ratings)
	}
}

// GetLocalizationOptions returns localization options.
func GetLocalizationOptions() gin.HandlerFunc {
	return func(c *gin.Context) {
		options := []gin.H{
			{"Name": "English (United States)", "Value": "en-US"},
			{"Name": "中文 (简体)", "Value": "zh-CN"},
			{"Name": "中文 (繁體)", "Value": "zh-TW"},
			{"Name": "Français", "Value": "fr"},
			{"Name": "Deutsch", "Value": "de"},
			{"Name": "Español", "Value": "es"},
			{"Name": "日本語", "Value": "ja"},
			{"Name": "한국어", "Value": "ko"},
			{"Name": "Русский", "Value": "ru"},
			{"Name": "Português (Brasil)", "Value": "pt-BR"},
		}
		c.JSON(http.StatusOK, options)
	}
}
