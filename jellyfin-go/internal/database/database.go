package database

import (
	"fmt"
	"path/filepath"

	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/rs/zerolog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database wraps the GORM database connection.
type Database struct {
	DB  *gorm.DB
	cfg *config.Config
	log zerolog.Logger
}

// New creates a new database connection.
func New(cfg *config.Config, log zerolog.Logger) (*Database, error) {
	dbPath := filepath.Join(cfg.Paths.DataDir, "jellyfin.db")

	gormLogger := logger.Default.LogMode(logger.Silent)
	if cfg.Logging.Level == "debug" {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	db, err := gorm.Open(sqlite.Open(dbPath+"?_journal_mode=WAL&_busy_timeout=5000"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	// SQLite optimizations
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	log.Info().Str("path", dbPath).Msg("database opened")

	return &Database{
		DB:  db,
		cfg: cfg,
		log: log,
	}, nil
}

// Migrate runs auto-migration for all models.
func (d *Database) Migrate() error {
	d.log.Info().Msg("running database migrations")
	return d.DB.AutoMigrate(
		&entities.BaseItem{},
		&entities.Genre{},
		&entities.Studio{},
		&entities.Tag{},
		&entities.Person{},
		&entities.PersonLink{},
		&entities.MediaStream{},
		&entities.Chapter{},
		&entities.ItemImage{},
		&entities.User{},
		&entities.UserItemData{},
		&entities.AuthToken{},
		&entities.VirtualFolder{},
		&entities.DisplayPreferences{},
		&entities.ActivityLogEntry{},
		&entities.ScheduledTask{},
	)
}

// Close closes the database connection.
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
