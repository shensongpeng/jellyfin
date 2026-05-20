package media

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/rs/zerolog"
)

// Service handles media analysis and transcoding.
type Service struct {
	cfg *config.Config
	log zerolog.Logger
}

// NewService creates a new media service.
func NewService(cfg *config.Config, log zerolog.Logger) *Service {
	return &Service{
		cfg: cfg,
		log: log.With().Str("service", "media").Logger(),
	}
}

// ProbeResult holds the result of probing a media file.
type ProbeResult struct {
	MediaStreams []entities.MediaStream
	Container   string
	Bitrate     int64
	Duration    int64 // in ticks (100ns units)
	Size        int64
}

// ProbeFile analyzes a media file and returns its stream information.
func (s *Service) ProbeFile(path string) (*ProbeResult, error) {
	ffprobe := s.cfg.Encoding.FFprobePath
	if ffprobe == "" {
		ffprobe = "ffprobe"
	}

	args := []string{
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	}

	cmd := exec.Command(ffprobe, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	return parseFFprobeOutput(output)
}

// GetPlaybackInfo returns playback information for an item.
func (s *Service) GetPlaybackInfo(item *entities.BaseItem) (*PlaybackInfo, error) {
	mediaSources := []entities.MediaSourceInfo{
		{
			ID:                  item.ID.String(),
			Path:                item.Path,
			Protocol:            entities.ProtocolFile,
			Name:                item.Name,
			Container:           item.Container,
			RunTimeTicks:        item.RunTimeTicks,
			SupportsDirectPlay:  true,
			SupportsDirectStream: true,
			SupportsTranscoding: true,
			Type:                "Default",
			MediaStreams:        item.MediaStreams,
		},
	}

	return &PlaybackInfo{
		MediaSources: mediaSources,
		PlaySessionID: generatePlaySessionID(),
	}, nil
}

// PlaybackInfo holds playback information response.
type PlaybackInfo struct {
	MediaSources  []entities.MediaSourceInfo `json:"MediaSources"`
	PlaySessionID string                     `json:"PlaySessionId"`
}

// TranscodeOptions holds transcoding parameters.
type TranscodeOptions struct {
	ItemID             string
	MediaSourceID      string
	Container          string
	AudioCodec         string
	VideoCodec         string
	MaxWidth           int
	MaxHeight          int
	VideoBitRate       int
	AudioBitRate       int
	AudioChannels      int
	StartTimeTicks     int64
	SubtitleStreamIndex int
	AudioStreamIndex   int
	SegmentLength      int
	EnableHLS          bool
}

// BuildTranscodeCommand creates an ffmpeg command for transcoding.
func (s *Service) BuildTranscodeCommand(sourcePath string, opts TranscodeOptions) *exec.Cmd {
	ffmpeg := s.cfg.Encoding.FFmpegPath
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}

	args := []string{"-y"}

	// HW acceleration
	if s.cfg.Encoding.EnableHWDecoding {
		switch s.cfg.Encoding.HWAcceleration {
		case "vaapi":
			args = append(args, "-hwaccel", "vaapi", "-hwaccel_output_format", "vaapi")
		case "nvdec", "cuda":
			args = append(args, "-hwaccel", "cuda", "-hwaccel_output_format", "cuda")
		case "qsv":
			args = append(args, "-hwaccel", "qsv", "-hwaccel_output_format", "qsv")
		}
	}

	// Seek
	if opts.StartTimeTicks > 0 {
		startSeconds := float64(opts.StartTimeTicks) / 10000000.0
		args = append(args, "-ss", fmt.Sprintf("%.3f", startSeconds))
	}

	// Input
	args = append(args, "-i", sourcePath)

	// Map streams
	args = append(args, "-map", "0:v:0")
	args = append(args, "-map", fmt.Sprintf("0:a:%d", opts.AudioStreamIndex))

	// Video codec
	videoCodec := opts.VideoCodec
	if videoCodec == "" {
		videoCodec = "libx264"
	}
	args = append(args, "-c:v", videoCodec)

	// Video settings
	if videoCodec == "libx264" || videoCodec == "libx265" {
		args = append(args, "-preset", s.cfg.Encoding.EncoderPreset)
		if videoCodec == "libx264" {
			args = append(args, "-crf", fmt.Sprintf("%d", s.cfg.Encoding.H264CRF))
		} else {
			args = append(args, "-crf", fmt.Sprintf("%d", s.cfg.Encoding.H265CRF))
		}
	}

	if opts.MaxWidth > 0 && opts.MaxHeight > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease", opts.MaxWidth, opts.MaxHeight))
	}

	if opts.VideoBitRate > 0 {
		args = append(args, "-b:v", fmt.Sprintf("%dk", opts.VideoBitRate/1000))
		args = append(args, "-maxrate", fmt.Sprintf("%dk", opts.VideoBitRate/1000))
		args = append(args, "-bufsize", fmt.Sprintf("%dk", opts.VideoBitRate/500))
	}

	// Audio codec
	audioCodec := opts.AudioCodec
	if audioCodec == "" {
		audioCodec = "aac"
	}
	args = append(args, "-c:a", audioCodec)

	if opts.AudioBitRate > 0 {
		args = append(args, "-b:a", fmt.Sprintf("%dk", opts.AudioBitRate/1000))
	}
	if opts.AudioChannels > 0 {
		args = append(args, "-ac", fmt.Sprintf("%d", opts.AudioChannels))
	}

	// HLS output
	if opts.EnableHLS {
		segLen := opts.SegmentLength
		if segLen <= 0 {
			segLen = 6
		}
		args = append(args,
			"-f", "hls",
			"-hls_time", fmt.Sprintf("%d", segLen),
			"-hls_list_size", "0",
			"-hls_segment_type", "mpegts",
			"-hls_flags", "temp_file",
		)
	} else {
		container := opts.Container
		if container == "" {
			container = "mp4"
		}
		args = append(args, "-f", container)
		if container == "mp4" {
			args = append(args, "-movflags", "frag_keyframe+empty_moov+faststart")
		}
	}

	return exec.Command(ffmpeg, args...)
}

// GetFFmpegVersion returns the installed ffmpeg version.
func (s *Service) GetFFmpegVersion() string {
	ffmpeg := s.cfg.Encoding.FFmpegPath
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	cmd := exec.Command(ffmpeg, "-version")
	output, err := cmd.Output()
	if err != nil {
		return "not found"
	}
	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		return lines[0]
	}
	return "unknown"
}

func generatePlaySessionID() string {
	return fmt.Sprintf("%x", uint64(0xDEADBEEF))
}

// parseFFprobeOutput is a placeholder for JSON parsing of ffprobe output.
func parseFFprobeOutput(data []byte) (*ProbeResult, error) {
	// TODO: implement full ffprobe JSON parsing
	_ = data
	return &ProbeResult{}, nil
}
