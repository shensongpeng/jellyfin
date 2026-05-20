package entities

import (
	"time"

	"github.com/google/uuid"
)

// BaseItemKind represents the type of a media item.
type BaseItemKind string

const (
	KindMovie        BaseItemKind = "Movie"
	KindSeries       BaseItemKind = "Series"
	KindSeason       BaseItemKind = "Season"
	KindEpisode      BaseItemKind = "Episode"
	KindAudio        BaseItemKind = "Audio"
	KindMusicAlbum   BaseItemKind = "MusicAlbum"
	KindMusicArtist  BaseItemKind = "MusicArtist"
	KindFolder       BaseItemKind = "Folder"
	KindCollectionFolder BaseItemKind = "CollectionFolder"
	KindPlaylist     BaseItemKind = "Playlist"
	KindBoxSet       BaseItemKind = "BoxSet"
	KindBook         BaseItemKind = "Book"
	KindPhoto        BaseItemKind = "Photo"
	KindPhotoAlbum   BaseItemKind = "PhotoAlbum"
	KindTrailer      BaseItemKind = "Trailer"
	KindLiveTvChannel BaseItemKind = "LiveTvChannel"
	KindLiveTvProgram BaseItemKind = "LiveTvProgram"
	KindRecording    BaseItemKind = "Recording"
	KindMusicVideo   BaseItemKind = "MusicVideo"
	KindGenre        BaseItemKind = "Genre"
	KindPerson       BaseItemKind = "Person"
	KindStudio       BaseItemKind = "Studio"
	KindYear         BaseItemKind = "Year"
	KindChannel      BaseItemKind = "Channel"
	KindAudioBook    BaseItemKind = "AudioBook"
)

// BaseItem is the core entity for all library items.
type BaseItem struct {
	ID              uuid.UUID    `json:"Id" gorm:"type:uuid;primaryKey"`
	Type            BaseItemKind `json:"Type" gorm:"index"`
	Name            string       `json:"Name"`
	SortName        string       `json:"SortName" gorm:"index"`
	OriginalTitle   string       `json:"OriginalTitle,omitempty"`
	Path            string       `json:"Path,omitempty"`
	Overview        string       `json:"Overview,omitempty"`
	Tagline         string       `json:"Tagline,omitempty"`
	ShortOverview   string       `json:"ShortOverview,omitempty"`

	// Parent relationships
	ParentID        *uuid.UUID   `json:"ParentId,omitempty" gorm:"type:uuid;index"`
	TopParentID     *uuid.UUID   `json:"TopParentId,omitempty" gorm:"type:uuid"`

	// Series specific
	SeriesID        *uuid.UUID   `json:"SeriesId,omitempty" gorm:"type:uuid;index"`
	SeriesName      string       `json:"SeriesName,omitempty"`
	SeasonID        *uuid.UUID   `json:"SeasonId,omitempty" gorm:"type:uuid"`
	SeasonName      string       `json:"SeasonName,omitempty"`
	IndexNumber     *int         `json:"IndexNumber,omitempty"`
	ParentIndexNumber *int       `json:"ParentIndexNumber,omitempty"`

	// Metadata
	PremiereDate    *time.Time   `json:"PremiereDate,omitempty"`
	EndDate         *time.Time   `json:"EndDate,omitempty"`
	ProductionYear  *int         `json:"ProductionYear,omitempty"`
	OfficialRating  string       `json:"OfficialRating,omitempty"`
	CustomRating    string       `json:"CustomRating,omitempty"`
	CommunityRating *float64     `json:"CommunityRating,omitempty"`
	CriticRating    *float64     `json:"CriticRating,omitempty"`
	RunTimeTicks    *int64       `json:"RunTimeTicks,omitempty"`
	IsFolder        bool         `json:"IsFolder"`

	// Media type info
	MediaType       string       `json:"MediaType,omitempty"`
	Container       string       `json:"Container,omitempty"`
	VideoType       string       `json:"VideoType,omitempty"`

	// Status
	Status          string       `json:"Status,omitempty"`
	LocationType    string       `json:"LocationType,omitempty"`

	// External IDs
	ProviderIDs     ProviderIDs  `json:"ProviderIds,omitempty" gorm:"type:json"`

	// Timestamps
	DateCreated     time.Time    `json:"DateCreated" gorm:"autoCreateTime"`
	DateModified    time.Time    `json:"DateModified" gorm:"autoUpdateTime"`
	DateLastSaved   time.Time    `json:"DateLastSaved"`

	// Relationships
	Genres          []Genre      `json:"Genres,omitempty" gorm:"many2many:item_genres;"`
	Studios         []Studio     `json:"Studios,omitempty" gorm:"many2many:item_studios;"`
	Tags            []Tag        `json:"Tags,omitempty" gorm:"many2many:item_tags;"`
	People          []PersonLink `json:"People,omitempty" gorm:"foreignKey:ItemID"`
	MediaStreams    []MediaStream `json:"MediaStreams,omitempty" gorm:"foreignKey:ItemID"`
	Chapters       []Chapter    `json:"Chapters,omitempty" gorm:"foreignKey:ItemID"`
	Images         []ItemImage  `json:"ImageInfos,omitempty" gorm:"foreignKey:ItemID"`
}

// ProviderIDs stores external provider identifiers (IMDb, TMDb, etc).
type ProviderIDs map[string]string

// Genre represents a genre entity.
type Genre struct {
	ID   uuid.UUID `json:"Id" gorm:"type:uuid;primaryKey"`
	Name string    `json:"Name" gorm:"uniqueIndex"`
}

// Studio represents a studio entity.
type Studio struct {
	ID   uuid.UUID `json:"Id" gorm:"type:uuid;primaryKey"`
	Name string    `json:"Name" gorm:"uniqueIndex"`
}

// Tag represents a tag entity.
type Tag struct {
	ID   uuid.UUID `json:"Id" gorm:"type:uuid;primaryKey"`
	Name string    `json:"Name" gorm:"uniqueIndex"`
}

// PersonLink links a person to an item with a role.
type PersonLink struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	ItemID   uuid.UUID `gorm:"type:uuid;index"`
	PersonID uuid.UUID `gorm:"type:uuid;index"`
	Name     string    `json:"Name"`
	Role     string    `json:"Role,omitempty"`
	Type     string    `json:"Type"` // Actor, Director, Writer, etc.
	SortOrder *int     `json:"SortOrder,omitempty"`
}

// Person represents a person entity.
type Person struct {
	ID          uuid.UUID `json:"Id" gorm:"type:uuid;primaryKey"`
	Name        string    `json:"Name" gorm:"uniqueIndex"`
	Overview    string    `json:"Overview,omitempty"`
	PremiereDate *time.Time `json:"PremiereDate,omitempty"`
	ProviderIDs ProviderIDs `json:"ProviderIds,omitempty" gorm:"type:json"`
}

// ItemImage stores image info for an item.
type ItemImage struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ItemID    uuid.UUID `gorm:"type:uuid;index"`
	Type      ImageType `json:"Type"`
	Path      string    `json:"Path"`
	BlurHash  string    `json:"BlurHash,omitempty"`
	Width     int       `json:"Width,omitempty"`
	Height    int       `json:"Height,omitempty"`
	Index     int       `json:"ImageIndex"`
}

// ImageType represents the type of image.
type ImageType string

const (
	ImagePrimary   ImageType = "Primary"
	ImageArt       ImageType = "Art"
	ImageBackdrop  ImageType = "Backdrop"
	ImageBanner    ImageType = "Banner"
	ImageLogo      ImageType = "Logo"
	ImageThumb     ImageType = "Thumb"
	ImageDisc      ImageType = "Disc"
	ImageBox       ImageType = "Box"
	ImageScreenshot ImageType = "Screenshot"
	ImageMenu      ImageType = "Menu"
	ImageChapter   ImageType = "Chapter"
)
