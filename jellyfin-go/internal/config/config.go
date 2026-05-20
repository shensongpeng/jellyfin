package config

import (
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Paths     PathsConfig     `yaml:"paths"`
	Library   LibraryConfig   `yaml:"library"`
	Encoding  EncodingConfig  `yaml:"encoding"`
	Logging   LoggingConfig   `yaml:"logging"`
	Auth      AuthConfig      `yaml:"auth"`
	Metadata  MetadataConfig  `yaml:"metadata"`
	Branding  BrandingConfig  `yaml:"branding"`
	DLNA      DLNAConfig      `yaml:"dlna"`
	Network   NetworkConfig   `yaml:"network"`
	Trickplay TrickplayConfig `yaml:"trickplay"`
}

type ServerConfig struct {
	Port              int    `yaml:"port"`
	SSLPort           int    `yaml:"ssl_port"`
	BaseURL           string `yaml:"base_url"`
	ServerName        string `yaml:"server_name"`
	EnableHTTPS       bool   `yaml:"enable_https"`
	CertificatePath   string `yaml:"certificate_path"`
	CertificatePass   string `yaml:"certificate_password"`
	EnableMetrics     bool   `yaml:"enable_metrics"`
	EnableRemoteAccess bool  `yaml:"enable_remote_access"`
}

type PathsConfig struct {
	DataDir      string `yaml:"data_dir"`
	LogDir       string `yaml:"log_dir"`
	CacheDir     string `yaml:"cache_dir"`
	WebDir       string `yaml:"web_dir"`
	TranscodeDir string `yaml:"transcode_dir"`
	MetadataDir  string `yaml:"metadata_dir"`
	PluginDir    string `yaml:"plugin_dir"`
}

type LibraryConfig struct {
	EnableRealtimeMonitor  bool   `yaml:"enable_realtime_monitor"`
	PreferredLanguage      string `yaml:"preferred_language"`
	MetadataCountryCode    string `yaml:"metadata_country_code"`
	MinResumePct           int    `yaml:"min_resume_pct"`
	MaxResumePct           int    `yaml:"max_resume_pct"`
	MinResumeDurationSec   int    `yaml:"min_resume_duration_sec"`
	SaveArtworkInLibrary   bool   `yaml:"save_artwork_in_library"`
	ImageSavingConvention  string `yaml:"image_saving_convention"`
}

type EncodingConfig struct {
	FFmpegPath            string `yaml:"ffmpeg_path"`
	FFprobePath           string `yaml:"ffprobe_path"`
	HWAcceleration        string `yaml:"hw_acceleration"`
	EnableHWDecoding      bool   `yaml:"enable_hw_decoding"`
	EnableHWEncoding      bool   `yaml:"enable_hw_encoding"`
	EnableTonemapping     bool   `yaml:"enable_tonemapping"`
	TonemappingAlgorithm  string `yaml:"tonemapping_algorithm"`
	TranscodingThreads    int    `yaml:"transcoding_threads"`
	EncoderPreset         string `yaml:"encoder_preset"`
	H264CRF              int    `yaml:"h264_crf"`
	H265CRF              int    `yaml:"h265_crf"`
	DeinterlaceMethod     string `yaml:"deinterlace_method"`
	DownmixAlgorithm      string `yaml:"downmix_algorithm"`
	MaxMuxingQueueSize    int    `yaml:"max_muxing_queue_size"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
}

type AuthConfig struct {
	EnableQuickConnect    bool `yaml:"enable_quick_connect"`
	LoginAttemptsBeforeLockout int `yaml:"login_attempts_before_lockout"`
	SessionTimeout       int  `yaml:"session_timeout_minutes"`
}

type MetadataConfig struct {
	Providers          []string `yaml:"providers"`
	EnableAutoFetch    bool     `yaml:"enable_auto_fetch"`
	DisabledFetchers   []string `yaml:"disabled_fetchers"`
}

type BrandingConfig struct {
	LoginDisclaimer string `yaml:"login_disclaimer"`
	CustomCSS       string `yaml:"custom_css"`
	SplashscreenURL string `yaml:"splashscreen_url"`
}

type DLNAConfig struct {
	Enabled            bool `yaml:"enabled"`
	EnablePlayTo       bool `yaml:"enable_play_to"`
	EnableDebugLog     bool `yaml:"enable_debug_log"`
	BlastAliveMessages bool `yaml:"blast_alive_messages"`
}

type NetworkConfig struct {
	EnableIPv4     bool     `yaml:"enable_ipv4"`
	EnableIPv6     bool     `yaml:"enable_ipv6"`
	PublicHTTPPort int      `yaml:"public_http_port"`
	PublicHTTPSPort int     `yaml:"public_https_port"`
	KnownProxies   []string `yaml:"known_proxies"`
	CORSHosts      []string `yaml:"cors_hosts"`
	LocalSubnets   []string `yaml:"local_subnets"`
}

type TrickplayConfig struct {
	Enabled      bool `yaml:"enabled"`
	Interval     int  `yaml:"interval_ms"`
	TileWidth    int  `yaml:"tile_width"`
	TileHeight   int  `yaml:"tile_height"`
	TileColumns  int  `yaml:"tile_columns"`
	TileRows     int  `yaml:"tile_rows"`
	Quality      int  `yaml:"quality"`
	WidthOptions []int `yaml:"width_options"`
}

// Load reads configuration from file and applies overrides.
func Load(configPath, dataDir, logDir, cacheDir, webDir string) (*Config, error) {
	cfg := defaultConfig()

	// Apply directory overrides
	if dataDir != "" {
		cfg.Paths.DataDir = dataDir
	}
	if logDir != "" {
		cfg.Paths.LogDir = logDir
	}
	if cacheDir != "" {
		cfg.Paths.CacheDir = cacheDir
	}
	if webDir != "" {
		cfg.Paths.WebDir = webDir
	}

	// Determine config file path
	if configPath == "" {
		configPath = filepath.Join(cfg.Paths.DataDir, "config.yaml")
	}

	// Read config file if it exists
	data, err := os.ReadFile(configPath)
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	// Re-apply CLI overrides (they take priority over config file)
	if dataDir != "" {
		cfg.Paths.DataDir = dataDir
	}
	if logDir != "" {
		cfg.Paths.LogDir = logDir
	}
	if cacheDir != "" {
		cfg.Paths.CacheDir = cacheDir
	}
	if webDir != "" {
		cfg.Paths.WebDir = webDir
	}

	// Derive paths
	if cfg.Paths.TranscodeDir == "" {
		cfg.Paths.TranscodeDir = filepath.Join(cfg.Paths.CacheDir, "transcodes")
	}
	if cfg.Paths.MetadataDir == "" {
		cfg.Paths.MetadataDir = filepath.Join(cfg.Paths.DataDir, "metadata")
	}
	if cfg.Paths.PluginDir == "" {
		cfg.Paths.PluginDir = filepath.Join(cfg.Paths.DataDir, "plugins")
	}

	// Ensure directories exist
	dirs := []string{
		cfg.Paths.DataDir,
		cfg.Paths.LogDir,
		cfg.Paths.CacheDir,
		cfg.Paths.TranscodeDir,
		cfg.Paths.MetadataDir,
		cfg.Paths.PluginDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

// Save persists the configuration to disk.
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func defaultConfig() *Config {
	defaultDataDir := defaultDataDirectory()
	return &Config{
		Server: ServerConfig{
			Port:               8096,
			SSLPort:            8920,
			ServerName:         "Jellyfin Server",
			EnableRemoteAccess: true,
		},
		Paths: PathsConfig{
			DataDir:  defaultDataDir,
			LogDir:   filepath.Join(defaultDataDir, "log"),
			CacheDir: filepath.Join(defaultDataDir, "cache"),
			WebDir:   "web",
		},
		Library: LibraryConfig{
			EnableRealtimeMonitor: true,
			PreferredLanguage:     "en",
			MetadataCountryCode:   "US",
			MinResumePct:          5,
			MaxResumePct:          90,
			MinResumeDurationSec:  300,
			ImageSavingConvention: "compatible",
		},
		Encoding: EncodingConfig{
			FFmpegPath:           "ffmpeg",
			FFprobePath:          "ffprobe",
			TranscodingThreads:   0,
			EncoderPreset:        "veryfast",
			H264CRF:             23,
			H265CRF:             28,
			DeinterlaceMethod:    "yadif",
			DownmixAlgorithm:     "none",
			MaxMuxingQueueSize:   2048,
		},
		Logging: LoggingConfig{
			Level: "info",
		},
		Auth: AuthConfig{
			EnableQuickConnect:          true,
			LoginAttemptsBeforeLockout: 5,
			SessionTimeout:             43200,
		},
		Metadata: MetadataConfig{
			EnableAutoFetch: true,
		},
		Network: NetworkConfig{
			EnableIPv4:      true,
			EnableIPv6:      false,
			PublicHTTPPort:  8096,
			PublicHTTPSPort: 8920,
			CORSHosts:      []string{"*"},
		},
		Trickplay: TrickplayConfig{
			Enabled:      true,
			Interval:     10000,
			TileWidth:    320,
			TileHeight:   180,
			TileColumns:  10,
			TileRows:     10,
			Quality:      75,
			WidthOptions: []int{320},
		},
	}
}

func defaultDataDirectory() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "jellyfin")
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".local", "share", "jellyfin")
	default: // linux
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "jellyfin")
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".local", "share", "jellyfin")
	}
}
