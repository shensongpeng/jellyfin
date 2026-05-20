package api

import (
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/services/media"
	"github.com/jellyfin/jellyfin-go/internal/services/session"
)

// GetPlaybackInfo returns playback information for an item.
func GetPlaybackInfo(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: look up item from library and return full media source info
		c.JSON(http.StatusOK, gin.H{
			"MediaSources":  []interface{}{},
			"PlaySessionId": uuid.New().String(),
		})
	}
}

// PostPlaybackInfo handles playback info with device profile.
func PostPlaybackInfo(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"MediaSources":  []interface{}{},
			"PlaySessionId": uuid.New().String(),
		})
	}
}

// OpenLiveStream opens a live stream.
func OpenLiveStream(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"MediaSource": nil})
	}
}

// CloseLiveStream closes a live stream.
func CloseLiveStream(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// StreamAudio handles audio streaming (direct play or transcode).
func StreamAudio(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		streamMedia(c, svc, "audio")
	}
}

// StreamVideo handles video streaming (direct play or transcode).
func StreamVideo(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		streamMedia(c, svc, "video")
	}
}

// GetMasterPlaylist returns the HLS master playlist.
func GetMasterPlaylist(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: generate HLS master playlist with quality variants
		playlist := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=2000000,RESOLUTION=1280x720
main.m3u8
`
		c.Data(http.StatusOK, "application/x-mpegURL", []byte(playlist))
	}
}

// GetMainPlaylist returns the HLS media playlist.
func GetMainPlaylist(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: generate HLS segment playlist
		c.Data(http.StatusOK, "application/x-mpegURL", []byte("#EXTM3U\n#EXT-X-ENDLIST\n"))
	}
}

// GetSubtitleStream returns a subtitle stream.
func GetSubtitleStream(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement subtitle extraction/conversion
		c.Status(http.StatusNotFound)
	}
}

// SearchRemoteSubtitles searches for subtitles from remote providers.
func SearchRemoteSubtitles(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, []interface{}{})
	}
}

// DownloadRemoteSubtitle downloads a subtitle from a remote provider.
func DownloadRemoteSubtitle(svc *media.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// Session/Playstate handlers

// ReportPlaybackStart reports playback start.
func ReportPlaybackStart(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: get device ID from auth context and report to session
		c.Status(http.StatusNoContent)
	}
}

// ReportPlaybackProgress reports playback progress.
func ReportPlaybackProgress(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// ReportPlaybackStopped reports playback stopped.
func ReportPlaybackStopped(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// GetSessions returns all active sessions.
func GetSessions(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessions := svc.GetAll()
		c.JSON(http.StatusOK, sessions)
	}
}

// SendSessionCommand sends a general command to a session.
func SendSessionCommand(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement WebSocket message delivery
		c.Status(http.StatusNoContent)
	}
}

// SendPlayCommand sends a play command to a session.
func SendPlayCommand(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// SendSystemCommand sends a system command to a session.
func SendSystemCommand(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// GetDevices returns all registered devices.
func GetDevices(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"Items": []interface{}{}, "TotalRecordCount": 0})
	}
}

// DeleteDevice removes a device registration.
func DeleteDevice(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
}

// GetDeviceInfo returns device info.
func GetDeviceInfo(svc *session.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{})
	}
}

// streamMedia handles the core media streaming logic.
func streamMedia(c *gin.Context, svc *media.Service, mediaType string) {
	// For direct play, serve the file directly
	// For transcoding, pipe through ffmpeg

	// TODO: Get item from library by ID and check media source
	// For now, try to serve directly if we can find the file

	itemID := c.Param("itemId")
	_ = itemID

	// Check for static (direct play) query param
	isStatic := c.Query("static") == "true"

	if isStatic {
		// Direct play - serve file as-is
		// TODO: look up file path from item
		c.Status(http.StatusNotFound)
		return
	}

	// Transcode
	opts := media.TranscodeOptions{
		Container:  c.Query("container"),
		AudioCodec: c.Query("audioCodec"),
		VideoCodec: c.Query("videoCodec"),
	}

	if maxWidth := c.Query("maxWidth"); maxWidth != "" {
		opts.MaxWidth, _ = strconv.Atoi(maxWidth)
	}
	if maxHeight := c.Query("maxHeight"); maxHeight != "" {
		opts.MaxHeight, _ = strconv.Atoi(maxHeight)
	}
	if vbr := c.Query("videoBitRate"); vbr != "" {
		opts.VideoBitRate, _ = strconv.Atoi(vbr)
	}
	if abr := c.Query("audioBitRate"); abr != "" {
		opts.AudioBitRate, _ = strconv.Atoi(abr)
	}
	if startTicks := c.Query("startTimeTicks"); startTicks != "" {
		opts.StartTimeTicks, _ = strconv.ParseInt(startTicks, 10, 64)
	}

	// TODO: look up source file path
	sourcePath := ""
	if sourcePath == "" {
		c.Status(http.StatusNotFound)
		return
	}

	cmd := svc.BuildTranscodeCommand(sourcePath, opts)
	cmd.Stderr = os.Stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transcode"})
		return
	}

	if err := cmd.Start(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start ffmpeg"})
		return
	}

	// Set appropriate content type
	contentType := "video/mp4"
	if mediaType == "audio" {
		contentType = "audio/mp4"
	}
	if opts.Container == "ts" {
		contentType = "video/mp2t"
	}
	if opts.Container == "webm" {
		contentType = "video/webm"
	}

	c.Header("Content-Type", contentType)
	c.Header("Transfer-Encoding", "chunked")
	c.Status(http.StatusOK)

	io.Copy(c.Writer, stdout)
	cmd.Wait()
}
