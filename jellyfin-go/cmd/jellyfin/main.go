package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/server"
	"github.com/jellyfin/jellyfin-go/pkg/logger"
)

var (
	version   = "dev"
	buildDate = "unknown"
)

func main() {
	var (
		configPath string
		dataDir    string
		logDir     string
		cacheDir   string
		webDir     string
		port       int
		showVer    bool
	)

	flag.StringVar(&configPath, "config", "", "path to configuration file")
	flag.StringVar(&dataDir, "datadir", "", "path to data directory")
	flag.StringVar(&logDir, "logdir", "", "path to log directory")
	flag.StringVar(&cacheDir, "cachedir", "", "path to cache directory")
	flag.StringVar(&webDir, "webdir", "", "path to web client directory")
	flag.IntVar(&port, "port", 0, "HTTP port (overrides config)")
	flag.BoolVar(&showVer, "version", false, "show version and exit")
	flag.Parse()

	if showVer {
		fmt.Printf("Jellyfin (Go) %s (built %s)\n", version, buildDate)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(configPath, dataDir, logDir, cacheDir, webDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	if port > 0 {
		cfg.Server.Port = port
	}

	// Initialize logger
	log := logger.New(cfg.Logging.Level, cfg.Paths.LogDir)
	log.Info().
		Str("version", version).
		Str("data_dir", cfg.Paths.DataDir).
		Int("port", cfg.Server.Port).
		Msg("starting Jellyfin server")

	// Create and start the server
	srv, err := server.New(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create server")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Info().Str("signal", sig.String()).Msg("shutdown signal received")
		cancel()
	}()

	if err := srv.Run(ctx); err != nil {
		log.Fatal().Err(err).Msg("server error")
	}

	log.Info().Msg("server stopped")
}
