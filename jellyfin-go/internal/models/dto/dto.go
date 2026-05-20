package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
)

// BaseItemDTO is the DTO sent to API clients for media items.
type BaseItemDTO struct {
	ID                  uuid.UUID              `json:"Id"`
	Name                string                 `json:"Name"`
	OriginalTitle       string                 `json:"OriginalTitle,omitempty"`
	ServerID            string                 `json:"ServerId"`
	Type                entities.BaseItemKind  `json:"Type"`
	MediaType           string                 `json:"MediaType,omitempty"`
	Overview            string                 `json:"Overview,omitempty"`
	Tagline             string                 `json:"Tagline,omitempty"`
	Path                string                 `json:"Path,omitempty"`
	SortName            string                 `json:"SortName,omitempty"`
	PremiereDate        *time.Time             `json:"PremiereDate,omitempty"`
	ProductionYear      *int                   `json:"ProductionYear,omitempty"`
	OfficialRating      string                 `json:"OfficialRating,omitempty"`
	CommunityRating     *float64               `json:"CommunityRating,omitempty"`
	CriticRating        *float64               `json:"CriticRating,omitempty"`
	RunTimeTicks        *int64                 `json:"RunTimeTicks,omitempty"`
	IsFolder            bool                   `json:"IsFolder"`
	ParentID            *uuid.UUID             `json:"ParentId,omitempty"`
	Container           string                 `json:"Container,omitempty"`
	VideoType           string                 `json:"VideoType,omitempty"`
	IndexNumber         *int                   `json:"IndexNumber,omitempty"`
	ParentIndexNumber   *int                   `json:"ParentIndexNumber,omitempty"`
	SeriesID            *uuid.UUID             `json:"SeriesId,omitempty"`
	SeriesName          string                 `json:"SeriesName,omitempty"`
	SeasonID            *uuid.UUID             `json:"SeasonId,omitempty"`
	SeasonName          string                 `json:"SeasonName,omitempty"`
	DateCreated         time.Time              `json:"DateCreated"`
	Genres              []string               `json:"Genres,omitempty"`
	Studios             []NameIDPair           `json:"Studios,omitempty"`
	Tags                []string               `json:"Tags,omitempty"`
	People              []BaseItemPerson       `json:"People,omitempty"`
	ProviderIDs         map[string]string      `json:"ProviderIds,omitempty"`
	ImageTags           map[string]string      `json:"ImageTags,omitempty"`
	BackdropImageTags   []string               `json:"BackdropImageTags,omitempty"`
	MediaSources        []entities.MediaSourceInfo `json:"MediaSources,omitempty"`
	MediaStreams         []entities.MediaStream `json:"MediaStreams,omitempty"`
	Chapters            []entities.Chapter     `json:"Chapters,omitempty"`
	UserData            *UserItemDataDTO       `json:"UserData,omitempty"`
	Status              string                 `json:"Status,omitempty"`
	LocationType        string                 `json:"LocationType,omitempty"`
}

// UserItemDataDTO is the DTO for user-specific item data.
type UserItemDataDTO struct {
	PlaybackPositionTicks int64      `json:"PlaybackPositionTicks"`
	PlayCount             int        `json:"PlayCount"`
	IsFavorite            bool       `json:"IsFavorite"`
	Played                bool       `json:"Played"`
	Rating                *float64   `json:"Rating,omitempty"`
	LastPlayedDate        *time.Time `json:"LastPlayedDate,omitempty"`
	PlayedPercentage      *float64   `json:"PlayedPercentage,omitempty"`
}

// UserDTO is the DTO for user information.
type UserDTO struct {
	ID                    uuid.UUID            `json:"Id"`
	Name                  string               `json:"Name"`
	ServerID              string               `json:"ServerId"`
	HasPassword           bool                 `json:"HasPassword"`
	HasConfiguredPassword bool                 `json:"HasConfiguredPassword"`
	EnableAutoLogin       bool                 `json:"EnableAutoLogin"`
	LastLoginDate         *time.Time           `json:"LastLoginDate,omitempty"`
	LastActivityDate      *time.Time           `json:"LastActivityDate,omitempty"`
	DateCreated           time.Time            `json:"DateCreated"`
	Policy                entities.UserPolicy  `json:"Policy"`
	Configuration         entities.UserConfig  `json:"Configuration"`
}

// SessionInfoDTO is the DTO for active sessions.
type SessionInfoDTO struct {
	ID                 string               `json:"Id"`
	UserID             uuid.UUID            `json:"UserId"`
	UserName           string               `json:"UserName"`
	Client             string               `json:"Client"`
	DeviceID           string               `json:"DeviceId"`
	DeviceName         string               `json:"DeviceName"`
	ApplicationVersion string               `json:"ApplicationVersion"`
	RemoteEndPoint     string               `json:"RemoteEndPoint"`
	LastActivityDate   time.Time            `json:"LastActivityDate"`
	NowPlayingItem     *BaseItemDTO         `json:"NowPlayingItem,omitempty"`
	PlayState          *PlayStateDTO        `json:"PlayState,omitempty"`
	IsActive           bool                 `json:"IsActive"`
	SupportsRemoteControl bool              `json:"SupportsRemoteControl"`
}

// PlayStateDTO is the DTO for playback state.
type PlayStateDTO struct {
	PositionTicks       *int64 `json:"PositionTicks,omitempty"`
	CanSeek             bool   `json:"CanSeek"`
	IsPaused            bool   `json:"IsPaused"`
	IsMuted             bool   `json:"IsMuted"`
	VolumeLevel         *int   `json:"VolumeLevel,omitempty"`
	AudioStreamIndex    *int   `json:"AudioStreamIndex,omitempty"`
	SubtitleStreamIndex *int   `json:"SubtitleStreamIndex,omitempty"`
	MediaSourceID       string `json:"MediaSourceId,omitempty"`
	PlayMethod          string `json:"PlayMethod,omitempty"`
	RepeatMode          string `json:"RepeatMode,omitempty"`
}

// AuthenticationResult is the response after successful authentication.
type AuthenticationResult struct {
	User        UserDTO `json:"User"`
	AccessToken string  `json:"AccessToken"`
	ServerID    string  `json:"ServerId"`
}

// PlaybackInfoResponse is the response for playback info requests.
type PlaybackInfoResponse struct {
	MediaSources  []entities.MediaSourceInfo `json:"MediaSources"`
	PlaySessionID string                     `json:"PlaySessionId"`
}

// QueryResult is a generic paginated result.
type QueryResult[T any] struct {
	Items            []T   `json:"Items"`
	TotalRecordCount int64 `json:"TotalRecordCount"`
	StartIndex       int   `json:"StartIndex"`
}

// NameIDPair is a generic name+ID pair.
type NameIDPair struct {
	Name string    `json:"Name"`
	ID   uuid.UUID `json:"Id"`
}

// BaseItemPerson represents a person associated with an item.
type BaseItemPerson struct {
	Name string    `json:"Name"`
	ID   uuid.UUID `json:"Id"`
	Role string    `json:"Role,omitempty"`
	Type string    `json:"Type"`
}

// SystemInfo holds full system information.
type SystemInfo struct {
	LocalAddress               string `json:"LocalAddress"`
	ServerName                 string `json:"ServerName"`
	Version                    string `json:"Version"`
	ProductName                string `json:"ProductName"`
	OperatingSystem            string `json:"OperatingSystem"`
	OperatingSystemDisplayName string `json:"OperatingSystemDisplayName"`
	ID                         string `json:"Id"`
	StartupWizardCompleted     bool   `json:"StartupWizardCompleted"`
	HasPendingRestart          bool   `json:"HasPendingRestart"`
	IsShuttingDown             bool   `json:"IsShuttingDown"`
	SupportsLibraryMonitor     bool   `json:"SupportsLibraryMonitor"`
	WebSocketPortNumber        int    `json:"WebSocketPortNumber"`
	HasUpdateAvailable         bool   `json:"HasUpdateAvailable"`
	ProgramDataPath            string `json:"ProgramDataPath"`
	LogPath                    string `json:"LogPath"`
	InternalMetadataPath       string `json:"InternalMetadataPath"`
	CachePath                  string `json:"CachePath"`
	TranscodingTempPath        string `json:"TranscodingTempPath"`
	SystemArchitecture         string `json:"SystemArchitecture"`
}

// PublicSystemInfo holds the publicly-visible system info.
type PublicSystemInfo struct {
	LocalAddress           string `json:"LocalAddress"`
	ServerName             string `json:"ServerName"`
	Version                string `json:"Version"`
	ProductName            string `json:"ProductName"`
	OperatingSystem        string `json:"OperatingSystem"`
	ID                     string `json:"Id"`
	StartupWizardCompleted bool   `json:"StartupWizardCompleted"`
}
