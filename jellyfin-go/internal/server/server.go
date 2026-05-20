package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jellyfin/jellyfin-go/internal/auth"
	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/database"
	"github.com/jellyfin/jellyfin-go/internal/handlers/api"
	"github.com/jellyfin/jellyfin-go/internal/middleware"
	"github.com/jellyfin/jellyfin-go/internal/services/library"
	"github.com/jellyfin/jellyfin-go/internal/services/media"
	"github.com/jellyfin/jellyfin-go/internal/services/session"
	"github.com/jellyfin/jellyfin-go/internal/services/users"
	"github.com/rs/zerolog"
)

// Server represents the Jellyfin application server.
type Server struct {
	cfg        *config.Config
	log        zerolog.Logger
	httpServer *http.Server
	router     *gin.Engine
	db         *database.Database
	services   *Services
}

// Services holds all application services.
type Services struct {
	Users    *users.Service
	Library  *library.Service
	Session  *session.Service
	Media    *media.Service
	Auth     *auth.Service
}

// New creates a new server instance.
func New(cfg *config.Config, log zerolog.Logger) (*Server, error) {
	// Initialize database
	db, err := database.New(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("database init: %w", err)
	}

	// Initialize auth service
	authService := auth.NewService(db, cfg, log)

	// Initialize services
	svc := &Services{
		Users:   users.NewService(db, cfg, log),
		Library: library.NewService(db, cfg, log),
		Session: session.NewService(cfg, log),
		Media:   media.NewService(cfg, log),
		Auth:    authService,
	}

	// Set up Gin router
	if cfg.Logging.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()

	s := &Server{
		cfg:      cfg,
		log:      log,
		router:   router,
		db:       db,
		services: svc,
	}

	s.setupMiddleware()
	s.setupRoutes()

	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0, // No timeout for streaming
		IdleTimeout:  120 * time.Second,
	}

	return s, nil
}

// Run starts the server and blocks until context is cancelled.
func (s *Server) Run(ctx context.Context) error {
	// Run database migrations
	if err := s.db.Migrate(); err != nil {
		return fmt.Errorf("database migration: %w", err)
	}

	// Start background services
	s.services.Session.Start(ctx)
	s.services.Library.StartWatcher(ctx)

	errChan := make(chan error, 1)
	go func() {
		s.log.Info().Str("addr", s.httpServer.Addr).Msg("HTTP server listening")
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		s.log.Info().Msg("shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(shutdownCtx)
	case err := <-errChan:
		return err
	}
}

func (s *Server) setupMiddleware() {
	s.router.Use(gin.Recovery())
	s.router.Use(middleware.Logger(s.log))
	s.router.Use(middleware.CORS(s.cfg.Network.CORSHosts))
	s.router.Use(middleware.ResponseTime())
}

func (s *Server) setupRoutes() {
	// Public endpoints (no auth required)
	s.router.GET("/System/Ping", api.Ping)
	s.router.POST("/System/Ping", api.Ping)
	s.router.GET("/System/Info/Public", api.PublicSystemInfo(s.cfg))
	s.router.GET("/Branding/Configuration", api.BrandingConfig(s.cfg))
	s.router.GET("/Branding/Css", api.BrandingCSS(s.cfg))

	// Authentication endpoints
	s.router.POST("/Users/AuthenticateByName", api.AuthenticateByName(s.services.Auth, s.services.Users, s.services.Session))
	s.router.POST("/Users/AuthenticateWithQuickConnect", api.AuthenticateWithQuickConnect(s.services.Auth, s.services.Session))
	s.router.POST("/QuickConnect/Initiate", api.QuickConnectInitiate(s.services.Auth))

	// Startup/wizard endpoints
	startup := s.router.Group("/Startup")
	{
		startup.GET("/Configuration", api.GetStartupConfig(s.cfg))
		startup.POST("/Configuration", api.UpdateStartupConfig(s.cfg))
		startup.POST("/Complete", api.CompleteStartup(s.cfg))
		startup.GET("/User", api.GetStartupUser(s.services.Users))
		startup.POST("/User", api.SetStartupUser(s.services.Users))
	}

	// Authenticated endpoints
	authenticated := s.router.Group("/")
	authenticated.Use(middleware.Auth(s.services.Auth))
	{
		// System
		authenticated.GET("/System/Info", api.SystemInfo(s.cfg))
		authenticated.POST("/System/Restart", api.Restart())
		authenticated.POST("/System/Shutdown", api.Shutdown())
		authenticated.GET("/System/Logs", api.GetLogFiles(s.cfg))
		authenticated.GET("/System/Logs/Log", api.GetLogFile(s.cfg))

		// Users
		authenticated.GET("/Users", api.GetUsers(s.services.Users))
		authenticated.GET("/Users/Me", api.GetCurrentUser(s.services.Users))
		authenticated.GET("/Users/:userId", api.GetUser(s.services.Users))
		authenticated.POST("/Users", api.UpdateUser(s.services.Users))
		authenticated.POST("/Users/New", api.CreateUser(s.services.Users))
		authenticated.DELETE("/Users/:userId", api.DeleteUser(s.services.Users))
		authenticated.POST("/Users/:userId/Password", api.UpdatePassword(s.services.Users))
		authenticated.POST("/Users/:userId/Policy", api.UpdatePolicy(s.services.Users))
		authenticated.POST("/Users/:userId/Configuration", api.UpdateUserConfig(s.services.Users))

		// Library / Items
		authenticated.GET("/Items", api.GetItems(s.services.Library))
		authenticated.GET("/Items/:itemId", api.GetItem(s.services.Library))
		authenticated.DELETE("/Items/:itemId", api.DeleteItem(s.services.Library))
		authenticated.POST("/Items/:itemId/Refresh", api.RefreshItem(s.services.Library))
		authenticated.GET("/UserItems/Resume", api.GetResumeItems(s.services.Library))

		// User library
		authenticated.GET("/UserItems/:itemId", api.GetUserItem(s.services.Library))
		authenticated.POST("/UserItems/:itemId/Favorite", api.MarkFavorite(s.services.Library))
		authenticated.DELETE("/UserItems/:itemId/Favorite", api.UnmarkFavorite(s.services.Library))
		authenticated.GET("/UserItems/:itemId/Intros", api.GetIntros(s.services.Library))

		// Views
		authenticated.GET("/UserViews", api.GetUserViews(s.services.Library))

		// Genres / Studios / Persons / Artists / Years
		authenticated.GET("/Genres", api.GetGenres(s.services.Library))
		authenticated.GET("/Studios", api.GetStudios(s.services.Library))
		authenticated.GET("/Persons", api.GetPersons(s.services.Library))
		authenticated.GET("/Artists", api.GetArtists(s.services.Library))
		authenticated.GET("/Years", api.GetYears(s.services.Library))

		// TV Shows
		authenticated.GET("/Shows/NextUp", api.GetNextUp(s.services.Library))
		authenticated.GET("/Shows/Upcoming", api.GetUpcoming(s.services.Library))
		authenticated.GET("/Shows/:seriesId/Seasons", api.GetSeasons(s.services.Library))
		authenticated.GET("/Shows/:seriesId/Episodes", api.GetEpisodes(s.services.Library))

		// Movies
		authenticated.GET("/Movies/Recommendations", api.GetRecommendations(s.services.Library))

		// Search
		authenticated.GET("/Search/Hints", api.SearchHints(s.services.Library))

		// Playstate
		authenticated.POST("/PlayingItems/:itemId", api.ReportPlaybackStart(s.services.Session))
		authenticated.POST("/PlayingItems/:itemId/Progress", api.ReportPlaybackProgress(s.services.Session))
		authenticated.DELETE("/PlayingItems/:itemId", api.ReportPlaybackStopped(s.services.Session))
		authenticated.POST("/UserItems/:itemId/UserData", api.UpdateUserData(s.services.Library))
		authenticated.GET("/UserItems/:itemId/UserData", api.GetUserData(s.services.Library))

		// Playlists
		authenticated.POST("/Playlists", api.CreatePlaylist(s.services.Library))
		authenticated.GET("/Playlists/:playlistId/Items", api.GetPlaylistItems(s.services.Library))
		authenticated.POST("/Playlists/:playlistId/Items", api.AddToPlaylist(s.services.Library))
		authenticated.DELETE("/Playlists/:playlistId/Items", api.RemoveFromPlaylist(s.services.Library))

		// Collections
		authenticated.POST("/Collections", api.CreateCollection(s.services.Library))
		authenticated.POST("/Collections/:collectionId/Items", api.AddToCollection(s.services.Library))
		authenticated.DELETE("/Collections/:collectionId/Items", api.RemoveFromCollection(s.services.Library))

		// Images
		authenticated.GET("/Items/:itemId/Images/:imageType", api.GetItemImage(s.services.Library))
		authenticated.GET("/Items/:itemId/Images/:imageType/:imageIndex", api.GetItemImageByIndex(s.services.Library))

		// Media info and playback
		authenticated.GET("/Items/:itemId/PlaybackInfo", api.GetPlaybackInfo(s.services.Media))
		authenticated.POST("/Items/:itemId/PlaybackInfo", api.PostPlaybackInfo(s.services.Media))
		authenticated.POST("/LiveStreams/Open", api.OpenLiveStream(s.services.Media))
		authenticated.POST("/LiveStreams/Close", api.CloseLiveStream(s.services.Media))

		// Audio/Video streaming
		authenticated.GET("/Audio/:itemId/stream", api.StreamAudio(s.services.Media))
		authenticated.GET("/Audio/:itemId/stream.:container", api.StreamAudio(s.services.Media))
		authenticated.GET("/Videos/:itemId/stream", api.StreamVideo(s.services.Media))
		authenticated.GET("/Videos/:itemId/stream.:container", api.StreamVideo(s.services.Media))
		authenticated.GET("/Videos/:itemId/master.m3u8", api.GetMasterPlaylist(s.services.Media))
		authenticated.GET("/Videos/:itemId/main.m3u8", api.GetMainPlaylist(s.services.Media))

		// Subtitles
		authenticated.GET("/Videos/:itemId/:mediaSourceId/Subtitles/:subtitleIndex/Stream.:format", api.GetSubtitleStream(s.services.Media))
		authenticated.POST("/Items/:itemId/RemoteSearch/Subtitles/:language", api.SearchRemoteSubtitles(s.services.Media))
		authenticated.POST("/Items/:itemId/RemoteSearch/Subtitles/:subtitleId", api.DownloadRemoteSubtitle(s.services.Media))

		// Sessions
		authenticated.GET("/Sessions", api.GetSessions(s.services.Session))
		authenticated.POST("/Sessions/:sessionId/Command", api.SendSessionCommand(s.services.Session))
		authenticated.POST("/Sessions/:sessionId/Playing", api.SendPlayCommand(s.services.Session))
		authenticated.POST("/Sessions/:sessionId/System/:command", api.SendSystemCommand(s.services.Session))

		// Scheduled Tasks
		authenticated.GET("/ScheduledTasks", api.GetScheduledTasks())
		authenticated.GET("/ScheduledTasks/:taskId", api.GetScheduledTask())
		authenticated.POST("/ScheduledTasks/Running/:taskId", api.StartTask())
		authenticated.DELETE("/ScheduledTasks/Running/:taskId", api.StopTask())

		// Plugins
		authenticated.GET("/Plugins", api.GetPlugins())
		authenticated.POST("/Plugins/:pluginId/Enable", api.EnablePlugin())
		authenticated.POST("/Plugins/:pluginId/Disable", api.DisablePlugin())
		authenticated.DELETE("/Plugins/:pluginId", api.UninstallPlugin())

		// Configuration
		authenticated.GET("/System/Configuration", api.GetConfiguration(s.cfg))
		authenticated.POST("/System/Configuration", api.UpdateConfiguration(s.cfg))
		authenticated.GET("/System/Configuration/:key", api.GetNamedConfiguration(s.cfg))
		authenticated.POST("/System/Configuration/:key", api.UpdateNamedConfiguration(s.cfg))

		// Activity log
		authenticated.GET("/System/ActivityLog/Entries", api.GetActivityLog())

		// Devices
		authenticated.GET("/Devices", api.GetDevices(s.services.Session))
		authenticated.DELETE("/Devices", api.DeleteDevice(s.services.Session))
		authenticated.GET("/Devices/Info", api.GetDeviceInfo(s.services.Session))

		// Display preferences
		authenticated.GET("/DisplayPreferences/:displayPrefsId", api.GetDisplayPreferences(s.services.Users))
		authenticated.POST("/DisplayPreferences/:displayPrefsId", api.UpdateDisplayPreferences(s.services.Users))

		// Localization
		authenticated.GET("/Localization/Cultures", api.GetCultures())
		authenticated.GET("/Localization/Countries", api.GetCountries())
		authenticated.GET("/Localization/ParentalRatings", api.GetParentalRatings())
		authenticated.GET("/Localization/Options", api.GetLocalizationOptions())
	}

	// Static files (web client)
	if s.cfg.Paths.WebDir != "" {
		s.router.Static("/web", s.cfg.Paths.WebDir)
	}
}
