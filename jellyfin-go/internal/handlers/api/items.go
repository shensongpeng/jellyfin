package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/middleware"
	"github.com/jellyfin/jellyfin-go/internal/services/library"
)

// GetItems queries items with filtering.
func GetItems(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))

		query := library.ItemQuery{
			UserID:     userID,
			SearchTerm: c.Query("searchTerm"),
			SortBy:     c.Query("sortBy"),
			SortOrder:  c.Query("sortOrder"),
			Recursive:  c.Query("recursive") == "true",
		}

		if parentID := c.Query("parentId"); parentID != "" {
			if id, err := uuid.Parse(parentID); err == nil {
				query.ParentID = &id
			}
		}

		if types := c.Query("includeItemTypes"); types != "" {
			query.IncludeItemTypes = strings.Split(types, ",")
		}
		if types := c.Query("excludeItemTypes"); types != "" {
			query.ExcludeItemTypes = strings.Split(types, ",")
		}
		if genres := c.Query("genres"); genres != "" {
			query.Genres = strings.Split(genres, ",")
		}

		if limit := c.Query("limit"); limit != "" {
			if n, err := strconv.Atoi(limit); err == nil {
				query.Limit = n
			}
		}
		if startIndex := c.Query("startIndex"); startIndex != "" {
			if n, err := strconv.Atoi(startIndex); err == nil {
				query.StartIndex = n
			}
		}

		if isFav := c.Query("isFavorite"); isFav != "" {
			val := isFav == "true"
			query.IsFavorite = &val
		}

		result, err := svc.GetItems(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// GetItem returns a single item by ID.
func GetItem(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		item, err := svc.GetItem(itemID)
		if err != nil {
			if err == library.ErrItemNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

// DeleteItem removes an item from the library.
func DeleteItem(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		if err := svc.DeleteItem(itemID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	}
}

// RefreshItem triggers metadata refresh for an item.
func RefreshItem(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement metadata refresh
		c.Status(http.StatusNoContent)
	}
}

// GetResumeItems returns items the user hasn't finished.
func GetResumeItems(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))

		limit := 12
		if l := c.Query("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil {
				limit = n
			}
		}

		var mediaTypes []string
		if mt := c.Query("mediaTypes"); mt != "" {
			mediaTypes = strings.Split(mt, ",")
		}

		result, err := svc.GetResumeItems(userID, limit, mediaTypes)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// GetUserItem returns a single item with user data.
func GetUserItem(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		item, err := svc.GetItem(itemID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
			return
		}

		c.JSON(http.StatusOK, item)
	}
}

// MarkFavorite marks an item as favorite.
func MarkFavorite(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		if err := svc.SetFavorite(userID, itemID, true); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"IsFavorite": true})
	}
}

// UnmarkFavorite removes favorite status from an item.
func UnmarkFavorite(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		if err := svc.SetFavorite(userID, itemID, false); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"IsFavorite": false})
	}
}

// GetIntros returns intro items (cinematic intros before playback).
func GetIntros(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"Items":            []interface{}{},
			"TotalRecordCount": 0,
		})
	}
}

// GetUserViews returns user library views/folders.
func GetUserViews(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		folders, err := svc.GetVirtualFolders()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		items := make([]gin.H, 0, len(folders))
		for _, f := range folders {
			items = append(items, gin.H{
				"Id":             f.ID,
				"Name":           f.Name,
				"CollectionType": f.CollectionType,
				"Type":           "CollectionFolder",
				"IsFolder":       true,
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"Items":            items,
			"TotalRecordCount": len(items),
		})
	}
}

// GetGenres returns genres.
func GetGenres(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetStudios returns studios.
func GetStudios(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetPersons returns persons.
func GetPersons(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetArtists returns artists.
func GetArtists(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetYears returns years.
func GetYears(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetNextUp returns next up episodes.
func GetNextUp(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetUpcoming returns upcoming episodes.
func GetUpcoming(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// GetSeasons returns seasons for a series.
func GetSeasons(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		seriesID, err := uuid.Parse(c.Param("seriesId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid series ID"})
			return
		}

		result, err := svc.GetItems(library.ItemQuery{
			ParentID:         &seriesID,
			IncludeItemTypes: []string{"Season"},
			SortBy:           "SortName",
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// GetEpisodes returns episodes for a series.
func GetEpisodes(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		seriesID, err := uuid.Parse(c.Param("seriesId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid series ID"})
			return
		}

		query := library.ItemQuery{
			IncludeItemTypes: []string{"Episode"},
			SortBy:           "SortName",
			Recursive:        true,
		}
		query.ParentID = &seriesID

		if seasonID := c.Query("seasonId"); seasonID != "" {
			if id, err := uuid.Parse(seasonID); err == nil {
				query.ParentID = &id
			}
		}

		result, err := svc.GetItems(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// GetRecommendations returns movie recommendations.
func GetRecommendations(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, []interface{}{})
	}
}

// SearchHints provides search suggestions.
func SearchHints(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))

		term := c.Query("searchTerm")
		if term == "" {
			c.JSON(http.StatusOK, gin.H{"SearchHints": []interface{}{}, "TotalRecordCount": 0})
			return
		}

		limit := 20
		if l := c.Query("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil {
				limit = n
			}
		}

		result, err := svc.GetItems(library.ItemQuery{
			UserID:     userID,
			SearchTerm: term,
			Limit:      limit,
			Recursive:  true,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		hints := make([]gin.H, 0, len(result.Items))
		for _, item := range result.Items {
			hints = append(hints, gin.H{
				"ItemId": item.ID,
				"Id":     item.ID,
				"Name":   item.Name,
				"Type":   item.Type,
				"MediaType": item.MediaType,
				"RunTimeTicks": item.RunTimeTicks,
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"SearchHints":      hints,
			"TotalRecordCount": result.TotalRecordCount,
		})
	}
}

// GetUserData returns user data for an item.
func GetUserData(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := c.Get(middleware.ContextKeyUserID)
		userID, _ := uuid.Parse(userIDStr.(string))
		itemID, err := uuid.Parse(c.Param("itemId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
			return
		}

		data, err := svc.GetUserData(userID, itemID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, data)
	}
}

// UpdateUserData updates user data for an item.
func UpdateUserData(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement
		c.Status(http.StatusNoContent)
	}
}

// Playlist handlers

// CreatePlaylist creates a new playlist.
func CreatePlaylist(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement
		c.JSON(http.StatusOK, gin.H{"Id": uuid.New()})
	}
}

// GetPlaylistItems returns items in a playlist.
func GetPlaylistItems(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// AddToPlaylist adds items to a playlist.
func AddToPlaylist(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// RemoveFromPlaylist removes items from a playlist.
func RemoveFromPlaylist(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Collection handlers

// CreateCollection creates a new collection.
func CreateCollection(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Id": uuid.New()})
	}
}

// AddToCollection adds items to a collection.
func AddToCollection(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// RemoveFromCollection removes items from a collection.
func RemoveFromCollection(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Image handlers

// GetItemImage returns an item image.
func GetItemImage(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement image serving with resizing
		c.Status(http.StatusNotFound)
	}
}

// GetItemImageByIndex returns an item image by index.
func GetItemImageByIndex(svc *library.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement
		c.Status(http.StatusNotFound)
	}
}
