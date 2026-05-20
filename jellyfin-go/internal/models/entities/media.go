package entities

import "github.com/google/uuid"

// MediaStreamType represents the type of media stream.
type MediaStreamType string

const (
	StreamTypeVideo    MediaStreamType = "Video"
	StreamTypeAudio    MediaStreamType = "Audio"
	StreamTypeSubtitle MediaStreamType = "Subtitle"
	StreamTypeData     MediaStreamType = "Data"
	StreamTypeLyric    MediaStreamType = "Lyric"
	StreamTypeEmbeddedImage MediaStreamType = "EmbeddedImage"
)

// MediaStream represents a single audio, video, or subtitle stream in a media file.
type MediaStream struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey"`
	ItemID     uuid.UUID       `gorm:"type:uuid;index"`
	Type       MediaStreamType `json:"Type"`
	Index      int             `json:"Index"`
	Codec      string          `json:"Codec,omitempty"`
	CodecTag   string          `json:"CodecTag,omitempty"`
	Language   string          `json:"Language,omitempty"`
	Title      string          `json:"Title,omitempty"`
	IsDefault  bool            `json:"IsDefault"`
	IsForced   bool            `json:"IsForced"`
	IsExternal bool            `json:"IsExternal"`
	Path       string          `json:"Path,omitempty"`

	// Video properties
	Width           *int     `json:"Width,omitempty"`
	Height          *int     `json:"Height,omitempty"`
	BitRate         *int64   `json:"BitRate,omitempty"`
	BitDepth        *int     `json:"BitDepth,omitempty"`
	AspectRatio     string   `json:"AspectRatio,omitempty"`
	AverageFrameRate *float64 `json:"AverageFrameRate,omitempty"`
	RealFrameRate   *float64 `json:"RealFrameRate,omitempty"`
	Profile         string   `json:"Profile,omitempty"`
	Level           *float64 `json:"Level,omitempty"`
	PixelFormat     string   `json:"PixelFormat,omitempty"`
	RefFrames       *int     `json:"RefFrames,omitempty"`
	IsInterlaced    bool     `json:"IsInterlaced"`
	IsAnamorphic    bool     `json:"IsAnamorphic"`
	VideoRange      string   `json:"VideoRange,omitempty"`
	VideoRangeType  string   `json:"VideoRangeType,omitempty"`
	ColorSpace      string   `json:"ColorSpace,omitempty"`
	ColorTransfer   string   `json:"ColorTransfer,omitempty"`
	ColorPrimaries  string   `json:"ColorPrimaries,omitempty"`

	// Audio properties
	Channels       *int    `json:"Channels,omitempty"`
	SampleRate     *int    `json:"SampleRate,omitempty"`
	ChannelLayout  string  `json:"ChannelLayout,omitempty"`
	AudioSpatialFormat string `json:"AudioSpatialFormat,omitempty"`

	// Subtitle properties
	SubtitleLocationType string `json:"SubtitleLocationType,omitempty"`
	DeliveryMethod       string `json:"DeliveryMethod,omitempty"`
	DeliveryURL          string `json:"DeliveryUrl,omitempty"`
}

// Chapter represents a chapter marker in a media file.
type Chapter struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey"`
	ItemID             uuid.UUID `gorm:"type:uuid;index"`
	StartPositionTicks int64     `json:"StartPositionTicks"`
	Name               string    `json:"Name,omitempty"`
	ImagePath          string    `json:"ImagePath,omitempty"`
	ImageTag           string    `json:"ImageTag,omitempty"`
}

// MediaSourceInfo represents a playable media source.
type MediaSourceInfo struct {
	ID                  string        `json:"Id"`
	Path                string        `json:"Path,omitempty"`
	Protocol            string        `json:"Protocol"`
	Name                string        `json:"Name,omitempty"`
	Container           string        `json:"Container,omitempty"`
	Size                *int64        `json:"Size,omitempty"`
	Bitrate             *int64        `json:"Bitrate,omitempty"`
	RunTimeTicks        *int64        `json:"RunTimeTicks,omitempty"`
	Type                string        `json:"Type"`
	IsRemote            bool          `json:"IsRemote"`
	IsInfiniteStream    bool          `json:"IsInfiniteStream"`
	RequiresOpening     bool          `json:"RequiresOpening"`
	RequiresClosing     bool          `json:"RequiresClosing"`
	RequiresLooping     bool          `json:"RequiresLooping"`
	SupportsDirectPlay  bool          `json:"SupportsDirectPlay"`
	SupportsDirectStream bool         `json:"SupportsDirectStream"`
	SupportsTranscoding bool          `json:"SupportsTranscoding"`
	VideoType           string        `json:"VideoType,omitempty"`
	MediaStreams        []MediaStream `json:"MediaStreams,omitempty"`
	ReadAtNativeFramerate bool        `json:"ReadAtNativeFramerate"`
	TranscodingURL      string        `json:"TranscodingUrl,omitempty"`
	TranscodingSubProtocol string     `json:"TranscodingSubProtocol,omitempty"`
	TranscodingContainer string       `json:"TranscodingContainer,omitempty"`
	DefaultAudioStreamIndex *int      `json:"DefaultAudioStreamIndex,omitempty"`
	DefaultSubtitleStreamIndex *int   `json:"DefaultSubtitleStreamIndex,omitempty"`
}

// VideoType enum
const (
	VideoTypeFile   = "VideoFile"
	VideoTypeISO    = "Iso"
	VideoTypeDVD    = "Dvd"
	VideoTypeBluRay = "BluRay"
)

// MediaProtocol enum
const (
	ProtocolFile  = "File"
	ProtocolHTTP  = "Http"
	ProtocolRTSP  = "Rtsp"
	ProtocolRTMP  = "Rtmp"
	ProtocolUDP   = "Udp"
)
