package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/database"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var (
	ErrItemNotFound = errors.New("item not found")
	ErrAccessDenied = errors.New("access denied")
)

// Service handles library operations.
type Service struct {
	db  *database.Database
	cfg *config.Config
	log zerolog.Logger
}

// NewService creates a new library service.
func NewService(db *database.Database, cfg *config.Config, log zerolog.Logger) *Service {
	return &Service{
		db:  db,
		cfg: cfg,
		log: log.With().Str("service", "library").Logger(),
	}
}

// ItemQuery represents query parameters for fetching items.
type ItemQuery struct {
	UserID            uuid.UUID
	ParentID          *uuid.UUID
	IncludeItemTypes  []string
	ExcludeItemTypes  []string
	Genres            []string
	Studios           []string
	Years             []int
	Tags              []string
	PersonIDs         []uuid.UUID
	SearchTerm        string
	SortBy            string
	SortOrder         string
	StartIndex        int
	Limit             int
	Recursive         bool
	IsFavorite        *bool
	IsPlayed          *bool
	MinCommunityRating *float64
	HasOverview       *bool
	Fields            []string
}

// ItemQueryResult holds paginated query results.
type ItemQueryResult struct {
	Items            []entities.BaseItem `json:"Items"`
	TotalRecordCount int64              `json:"TotalRecordCount"`
	StartIndex       int                `json:"StartIndex"`
}

// GetItems queries items with extensive filtering.
func (s *Service) GetItems(query ItemQuery) (*ItemQueryResult, error) {
	db := s.db.DB.Model(&entities.BaseItem{})

	if query.ParentID != nil {
		if query.Recursive {
			db = db.Where("parent_id = ? OR top_parent_id = ?", query.ParentID, query.ParentID)
		} else {
			db = db.Where("parent_id = ?", query.ParentID)
		}
	}

	if len(query.IncludeItemTypes) > 0 {
		db = db.Where("type IN ?", query.IncludeItemTypes)
	}
	if len(query.ExcludeItemTypes) > 0 {
		db = db.Where("type NOT IN ?", query.ExcludeItemTypes)
	}

	if query.SearchTerm != "" {
		term := "%" + strings.ToLower(query.SearchTerm) + "%"
		db = db.Where("LOWER(name) LIKE ? OR LOWER(original_title) LIKE ?", term, term)
	}

	if len(query.Years) > 0 {
		db = db.Where("production_year IN ?", query.Years)
	}

	if query.MinCommunityRating != nil {
		db = db.Where("community_rating >= ?", *query.MinCommunityRating)
	}

	// Count total
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// Sort
	orderClause := "sort_name ASC"
	if query.SortBy != "" {
		col := sortByToColumn(query.SortBy)
		dir := "ASC"
		if strings.EqualFold(query.SortOrder, "Descending") {
			dir = "DESC"
		}
		orderClause = col + " " + dir
	}
	db = db.Order(orderClause)

	// Pagination
	if query.StartIndex > 0 {
		db = db.Offset(query.StartIndex)
	}
	if query.Limit > 0 {
		db = db.Limit(query.Limit)
	} else {
		db = db.Limit(100)
	}

	var items []entities.BaseItem
	if err := db.Preload("Images").Preload("MediaStreams").Find(&items).Error; err != nil {
		return nil, err
	}

	return &ItemQueryResult{
		Items:            items,
		TotalRecordCount: total,
		StartIndex:       query.StartIndex,
	}, nil
}

// GetItem returns a single item by ID.
func (s *Service) GetItem(itemID uuid.UUID) (*entities.BaseItem, error) {
	var item entities.BaseItem
	err := s.db.DB.
		Preload("Genres").
		Preload("Studios").
		Preload("Tags").
		Preload("People").
		Preload("MediaStreams").
		Preload("Chapters").
		Preload("Images").
		Where("id = ?", itemID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrItemNotFound
	}
	return &item, err
}

// DeleteItem removes an item and its associated data.
func (s *Service) DeleteItem(itemID uuid.UUID) error {
	return s.db.DB.Transaction(func(tx *gorm.DB) error {
		tx.Delete(&entities.MediaStream{}, "item_id = ?", itemID)
		tx.Delete(&entities.Chapter{}, "item_id = ?", itemID)
		tx.Delete(&entities.ItemImage{}, "item_id = ?", itemID)
		tx.Delete(&entities.PersonLink{}, "item_id = ?", itemID)
		tx.Delete(&entities.UserItemData{}, "item_id = ?", itemID)
		return tx.Delete(&entities.BaseItem{}, "id = ?", itemID).Error
	})
}

// GetUserData returns user-specific data for an item.
func (s *Service) GetUserData(userID, itemID uuid.UUID) (*entities.UserItemData, error) {
	var data entities.UserItemData
	err := s.db.DB.Where("user_id = ? AND item_id = ?", userID, itemID).First(&data).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &entities.UserItemData{
			UserID: userID,
			ItemID: itemID,
		}, nil
	}
	return &data, err
}

// UpdateUserData updates user-specific data for an item.
func (s *Service) UpdateUserData(data *entities.UserItemData) error {
	if data.ID == uuid.Nil {
		data.ID = uuid.New()
	}
	return s.db.DB.Save(data).Error
}

// SetFavorite marks/unmarks an item as favorite.
func (s *Service) SetFavorite(userID, itemID uuid.UUID, isFavorite bool) error {
	data, err := s.GetUserData(userID, itemID)
	if err != nil {
		return err
	}
	data.IsFavorite = isFavorite
	return s.UpdateUserData(data)
}

// GetResumeItems returns items the user hasn't finished watching.
func (s *Service) GetResumeItems(userID uuid.UUID, limit int, mediaTypes []string) (*ItemQueryResult, error) {
	db := s.db.DB.
		Joins("JOIN user_item_data ON user_item_data.item_id = base_items.id").
		Where("user_item_data.user_id = ? AND user_item_data.playback_position_ticks > 0 AND user_item_data.played = ?", userID, false)

	if len(mediaTypes) > 0 {
		db = db.Where("base_items.media_type IN ?", mediaTypes)
	}

	var total int64
	db.Model(&entities.BaseItem{}).Count(&total)

	if limit <= 0 {
		limit = 12
	}

	var items []entities.BaseItem
	err := db.Order("user_item_data.last_played_date DESC").Limit(limit).Find(&items).Error
	if err != nil {
		return nil, err
	}

	return &ItemQueryResult{
		Items:            items,
		TotalRecordCount: total,
	}, nil
}

// GetVirtualFolders returns all library folders.
func (s *Service) GetVirtualFolders() ([]entities.VirtualFolder, error) {
	var folders []entities.VirtualFolder
	err := s.db.DB.Find(&folders).Error
	return folders, err
}

// AddVirtualFolder adds a new library folder.
func (s *Service) AddVirtualFolder(name, collectionType string, paths []string) (*entities.VirtualFolder, error) {
	folder := &entities.VirtualFolder{
		ID:             uuid.New(),
		Name:           name,
		CollectionType: collectionType,
		Locations:      paths,
	}
	err := s.db.DB.Create(folder).Error
	return folder, err
}

// ScanLibrary triggers a full library scan.
func (s *Service) ScanLibrary(ctx context.Context) error {
	s.log.Info().Msg("starting library scan")

	folders, err := s.GetVirtualFolders()
	if err != nil {
		return err
	}

	for _, folder := range folders {
		for _, location := range folder.Locations {
			if err := s.scanDirectory(ctx, location, folder.ID, folder.CollectionType, nil); err != nil {
				s.log.Error().Err(err).Str("path", location).Msg("error scanning directory")
			}
		}
	}

	s.log.Info().Msg("library scan complete")
	return nil
}

// scanDirectory recursively scans a directory for media files.
func (s *Service) scanDirectory(ctx context.Context, path string, folderID uuid.UUID, collectionType string, parentID *uuid.UUID) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())

		if entry.IsDir() {
			// Create folder item
			item := s.createFolderItem(entry.Name(), fullPath, folderID, parentID, collectionType)
			if err := s.db.DB.Save(item).Error; err != nil {
				s.log.Error().Err(err).Str("path", fullPath).Msg("error saving folder")
				continue
			}
			// Recurse into subdirectory
			if err := s.scanDirectory(ctx, fullPath, folderID, collectionType, &item.ID); err != nil {
				s.log.Error().Err(err).Str("path", fullPath).Msg("error scanning subdirectory")
			}
		} else {
			if isMediaFile(fullPath, collectionType) {
				item := s.createMediaItem(entry.Name(), fullPath, folderID, parentID, collectionType)
				if err := s.db.DB.Save(item).Error; err != nil {
					s.log.Error().Err(err).Str("path", fullPath).Msg("error saving item")
				}
			}
		}
	}

	return nil
}

func (s *Service) createFolderItem(name, path string, folderID uuid.UUID, parentID *uuid.UUID, collectionType string) *entities.BaseItem {
	id := uuid.NewSHA1(folderID, []byte(path))
	kind := entities.KindFolder
	if collectionType == "tvshows" && parentID != nil {
		kind = entities.KindSeason
	}
	return &entities.BaseItem{
		ID:          id,
		Type:        kind,
		Name:        name,
		SortName:    strings.ToLower(name),
		Path:        path,
		ParentID:    parentID,
		TopParentID: &folderID,
		IsFolder:    true,
		LocationType: "FileSystem",
		DateCreated: time.Now(),
	}
}

func (s *Service) createMediaItem(name, path string, folderID uuid.UUID, parentID *uuid.UUID, collectionType string) *entities.BaseItem {
	id := uuid.NewSHA1(folderID, []byte(path))
	kind := inferItemKind(path, collectionType)
	mediaType := inferMediaType(kind)

	cleanName := strings.TrimSuffix(name, filepath.Ext(name))

	return &entities.BaseItem{
		ID:           id,
		Type:         kind,
		Name:         cleanName,
		SortName:     strings.ToLower(cleanName),
		Path:         path,
		ParentID:     parentID,
		TopParentID:  &folderID,
		IsFolder:     false,
		MediaType:    mediaType,
		Container:    strings.TrimPrefix(filepath.Ext(path), "."),
		LocationType: "FileSystem",
		DateCreated:  time.Now(),
	}
}

func inferItemKind(path, collectionType string) entities.BaseItemKind {
	switch collectionType {
	case "movies":
		return entities.KindMovie
	case "tvshows":
		return entities.KindEpisode
	case "music":
		return entities.KindAudio
	case "books":
		return entities.KindBook
	case "photos":
		return entities.KindPhoto
	default:
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".mp3", ".flac", ".ogg", ".wav", ".aac", ".wma", ".m4a", ".opus":
			return entities.KindAudio
		case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp":
			return entities.KindPhoto
		default:
			return entities.KindMovie
		}
	}
}

func inferMediaType(kind entities.BaseItemKind) string {
	switch kind {
	case entities.KindMovie, entities.KindEpisode, entities.KindMusicVideo, entities.KindTrailer:
		return "Video"
	case entities.KindAudio:
		return "Audio"
	case entities.KindPhoto:
		return "Photo"
	case entities.KindBook:
		return "Book"
	default:
		return "Video"
	}
}

func isMediaFile(path, collectionType string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	videoExts := map[string]bool{
		".mkv": true, ".mp4": true, ".avi": true, ".mov": true, ".wmv": true,
		".flv": true, ".webm": true, ".m4v": true, ".ts": true, ".m2ts": true,
		".mpg": true, ".mpeg": true, ".ogv": true, ".3gp": true, ".iso": true,
	}
	audioExts := map[string]bool{
		".mp3": true, ".flac": true, ".ogg": true, ".wav": true, ".aac": true,
		".wma": true, ".m4a": true, ".opus": true, ".ape": true, ".dsf": true,
		".dff": true, ".wv": true,
	}
	photoExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true,
		".webp": true, ".tiff": true, ".raw": true, ".cr2": true, ".nef": true,
	}

	switch collectionType {
	case "movies", "tvshows":
		return videoExts[ext]
	case "music":
		return audioExts[ext]
	case "photos":
		return photoExts[ext]
	default:
		return videoExts[ext] || audioExts[ext]
	}
}

func sortByToColumn(sortBy string) string {
	switch strings.ToLower(sortBy) {
	case "name", "sortname":
		return "sort_name"
	case "datecreated":
		return "date_created"
	case "datemodified":
		return "date_modified"
	case "premieredate":
		return "premiere_date"
	case "productionyear":
		return "production_year"
	case "communityrating":
		return "community_rating"
	case "criticrating":
		return "critic_rating"
	case "runtime":
		return "run_time_ticks"
	case "random":
		return "RANDOM()"
	default:
		return "sort_name"
	}
}

// StartWatcher starts the file system watcher for real-time monitoring.
func (s *Service) StartWatcher(ctx context.Context) {
	if !s.cfg.Library.EnableRealtimeMonitor {
		return
	}
	s.log.Info().Msg("file system watcher enabled (placeholder)")
	// TODO: implement fsnotify-based file watcher
}
