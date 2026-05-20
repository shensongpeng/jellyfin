package entities

import (
	"time"

	"github.com/google/uuid"
)

// User represents a Jellyfin user.
type User struct {
	ID                    uuid.UUID       `json:"Id" gorm:"type:uuid;primaryKey"`
	Name                  string          `json:"Name" gorm:"uniqueIndex"`
	ServerID              string          `json:"ServerId,omitempty"`
	HasPassword           bool            `json:"HasPassword"`
	HasConfiguredPassword bool            `json:"HasConfiguredPassword"`
	HasConfiguredEasyPassword bool        `json:"HasConfiguredEasyPassword"`
	EnableAutoLogin       bool            `json:"EnableAutoLogin"`
	LastLoginDate         *time.Time      `json:"LastLoginDate,omitempty"`
	LastActivityDate      *time.Time      `json:"LastActivityDate,omitempty"`
	DateCreated           time.Time       `json:"DateCreated" gorm:"autoCreateTime"`

	// Auth
	PasswordHash          string          `json:"-" gorm:"column:password_hash"`

	// Policy
	Policy                UserPolicy      `json:"Policy" gorm:"embedded;embeddedPrefix:policy_"`

	// Configuration
	Configuration         UserConfig      `json:"Configuration" gorm:"embedded;embeddedPrefix:config_"`
}

// UserPolicy defines what a user is allowed to do.
type UserPolicy struct {
	IsAdministrator               bool     `json:"IsAdministrator"`
	IsHidden                      bool     `json:"IsHidden"`
	IsDisabled                    bool     `json:"IsDisabled"`
	EnableUserPreferenceAccess    bool     `json:"EnableUserPreferenceAccess"`
	EnableRemoteControlOfOtherUsers bool   `json:"EnableRemoteControlOfOtherUsers"`
	EnableSharedDeviceControl     bool     `json:"EnableSharedDeviceControl"`
	EnableRemoteAccess            bool     `json:"EnableRemoteAccess"`
	EnableLiveTvManagement        bool     `json:"EnableLiveTvManagement"`
	EnableLiveTvAccess            bool     `json:"EnableLiveTvAccess"`
	EnableMediaPlayback           bool     `json:"EnableMediaPlayback"`
	EnableAudioPlaybackTranscoding bool    `json:"EnableAudioPlaybackTranscoding"`
	EnableVideoPlaybackTranscoding bool    `json:"EnableVideoPlaybackTranscoding"`
	EnablePlaybackRemuxing        bool     `json:"EnablePlaybackRemuxing"`
	EnableContentDeletion         bool     `json:"EnableContentDeletion"`
	EnableContentDownloading      bool     `json:"EnableContentDownloading"`
	EnableSubtitleDownloading     bool     `json:"EnableSubtitleDownloading"`
	EnableSubtitleManagement      bool     `json:"EnableSubtitleManagement"`
	EnableSyncTranscoding         bool     `json:"EnableSyncTranscoding"`
	EnableMediaConversion         bool     `json:"EnableMediaConversion"`
	EnableAllDevices              bool     `json:"EnableAllDevices"`
	EnableAllChannels             bool     `json:"EnableAllChannels"`
	EnableAllFolders              bool     `json:"EnableAllFolders"`
	EnablePublicSharing           bool     `json:"EnablePublicSharing"`
	EnableCollectionManagement    bool     `json:"EnableCollectionManagement"`
	ForceRemoteSourceTranscoding  bool     `json:"ForceRemoteSourceTranscoding"`
	InvalidLoginAttemptCount      int      `json:"InvalidLoginAttemptCount"`
	LoginAttemptsBeforeLockout    int      `json:"LoginAttemptsBeforeLockout"`
	MaxActiveSessions             int      `json:"MaxActiveSessions"`
	RemoteClientBitrateLimit      int      `json:"RemoteClientBitrateLimit"`
	AuthenticationProviderID      string   `json:"AuthenticationProviderId"`
	PasswordResetProviderID       string   `json:"PasswordResetProviderId"`
	SyncPlayAccess                string   `json:"SyncPlayAccess"`
}

// UserConfig holds user-specific display and playback preferences.
type UserConfig struct {
	AudioLanguagePreference    string `json:"AudioLanguagePreference,omitempty"`
	SubtitleLanguagePreference string `json:"SubtitleLanguagePreference,omitempty"`
	PlayDefaultAudioTrack      bool   `json:"PlayDefaultAudioTrack"`
	SubtitleMode               string `json:"SubtitleMode"`
	EnableNextEpisodeAutoPlay  bool   `json:"EnableNextEpisodeAutoPlay"`
	RememberAudioSelections    bool   `json:"RememberAudioSelections"`
	RememberSubtitleSelections bool   `json:"RememberSubtitleSelections"`
}

// UserItemData represents user-specific data for an item (play state, favorites, etc).
type UserItemData struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID             uuid.UUID  `gorm:"type:uuid;index:idx_user_item,unique"`
	ItemID             uuid.UUID  `gorm:"type:uuid;index:idx_user_item,unique"`
	PlaybackPositionTicks int64   `json:"PlaybackPositionTicks"`
	PlayCount          int        `json:"PlayCount"`
	IsFavorite         bool       `json:"IsFavorite"`
	Played             bool       `json:"Played"`
	Rating             *float64   `json:"Rating,omitempty"`
	LastPlayedDate     *time.Time `json:"LastPlayedDate,omitempty"`
}

// Session represents an active client session.
type Session struct {
	ID               string     `json:"Id"`
	UserID           uuid.UUID  `json:"UserId"`
	UserName         string     `json:"UserName"`
	Client           string     `json:"Client"`
	DeviceID         string     `json:"DeviceId"`
	DeviceName       string     `json:"DeviceName"`
	ApplicationVersion string   `json:"ApplicationVersion"`
	RemoteEndPoint   string     `json:"RemoteEndPoint"`
	LastActivityDate time.Time  `json:"LastActivityDate"`
	NowPlayingItem   *BaseItem  `json:"NowPlayingItem,omitempty"`
	PlayState        *PlayState `json:"PlayState,omitempty"`
	IsActive         bool       `json:"IsActive"`
	SupportsRemoteControl bool  `json:"SupportsRemoteControl"`
}

// PlayState represents the current playback state of a session.
type PlayState struct {
	PositionTicks  *int64 `json:"PositionTicks,omitempty"`
	CanSeek        bool   `json:"CanSeek"`
	IsPaused       bool   `json:"IsPaused"`
	IsMuted        bool   `json:"IsMuted"`
	VolumeLevel    *int   `json:"VolumeLevel,omitempty"`
	AudioStreamIndex *int `json:"AudioStreamIndex,omitempty"`
	SubtitleStreamIndex *int `json:"SubtitleStreamIndex,omitempty"`
	MediaSourceID  string `json:"MediaSourceId,omitempty"`
	PlayMethod     string `json:"PlayMethod,omitempty"`
	RepeatMode     string `json:"RepeatMode,omitempty"`
}

// AuthToken represents an authentication token.
type AuthToken struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	AccessToken string    `gorm:"uniqueIndex"`
	UserID      uuid.UUID `gorm:"type:uuid;index"`
	DeviceID    string    `json:"DeviceId"`
	DeviceName  string    `json:"DeviceName"`
	Client      string    `json:"Client"`
	AppVersion  string    `json:"AppVersion"`
	IsActive    bool      `json:"IsActive"`
	DateCreated time.Time `json:"DateCreated" gorm:"autoCreateTime"`
	DateRevoked *time.Time `json:"DateRevoked,omitempty"`
	User        User      `gorm:"foreignKey:UserID"`
}

// VirtualFolder represents a library folder.
type VirtualFolder struct {
	ID             uuid.UUID `json:"Id" gorm:"type:uuid;primaryKey"`
	Name           string    `json:"Name"`
	CollectionType string    `json:"CollectionType,omitempty"`
	Locations      []string  `json:"Locations" gorm:"type:json"`
	RefreshStatus  string    `json:"RefreshStatus,omitempty"`
}

// DisplayPreferences holds user display preferences.
type DisplayPreferences struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID `gorm:"type:uuid;index:idx_display_pref,unique"`
	ItemID         string    `gorm:"index:idx_display_pref,unique"`
	Client         string    `gorm:"index:idx_display_pref,unique"`
	ViewType       string    `json:"ViewType,omitempty"`
	SortBy         string    `json:"SortBy,omitempty"`
	SortOrder      string    `json:"SortOrder,omitempty"`
	RememberIndexing bool    `json:"RememberIndexing"`
	RememberSorting  bool    `json:"RememberSorting"`
	ScrollDirection  string  `json:"ScrollDirection,omitempty"`
	CustomPrefs    map[string]string `json:"CustomPrefs,omitempty" gorm:"type:json"`
}
