package users

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/database"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrUserExists      = errors.New("user already exists")
	ErrInvalidPassword = errors.New("invalid password")
)

// Service handles user management operations.
type Service struct {
	db  *database.Database
	cfg *config.Config
	log zerolog.Logger
}

// NewService creates a new user service.
func NewService(db *database.Database, cfg *config.Config, log zerolog.Logger) *Service {
	return &Service{
		db:  db,
		cfg: cfg,
		log: log.With().Str("service", "users").Logger(),
	}
}

// GetAll returns all users.
func (s *Service) GetAll() ([]entities.User, error) {
	var users []entities.User
	err := s.db.DB.Find(&users).Error
	return users, err
}

// GetPublicUsers returns users visible on the login screen.
func (s *Service) GetPublicUsers() ([]entities.User, error) {
	var users []entities.User
	err := s.db.DB.Where("policy_is_hidden = ? AND policy_is_disabled = ?", false, false).Find(&users).Error
	return users, err
}

// GetByID returns a user by ID.
func (s *Service) GetByID(id uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := s.db.DB.Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

// GetByName returns a user by username.
func (s *Service) GetByName(name string) (*entities.User, error) {
	var user entities.User
	err := s.db.DB.Where("name = ?", name).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

// Create creates a new user.
func (s *Service) Create(name, password string) (*entities.User, error) {
	// Check if user exists
	var count int64
	s.db.DB.Model(&entities.User{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		return nil, ErrUserExists
	}

	user := &entities.User{
		ID:          uuid.New(),
		Name:        name,
		HasPassword: password != "",
		DateCreated: time.Now(),
		Policy: entities.UserPolicy{
			EnableUserPreferenceAccess:     true,
			EnableRemoteControlOfOtherUsers: true,
			EnableSharedDeviceControl:      true,
			EnableRemoteAccess:             true,
			EnableLiveTvManagement:         true,
			EnableLiveTvAccess:             true,
			EnableMediaPlayback:            true,
			EnableAudioPlaybackTranscoding: true,
			EnableVideoPlaybackTranscoding: true,
			EnablePlaybackRemuxing:         true,
			EnableContentDownloading:       true,
			EnableSubtitleDownloading:      true,
			EnableSubtitleManagement:       true,
			EnableAllDevices:               true,
			EnableAllChannels:              true,
			EnableAllFolders:               true,
			EnablePublicSharing:            true,
			EnableCollectionManagement:     false,
			LoginAttemptsBeforeLockout:     s.cfg.Auth.LoginAttemptsBeforeLockout,
			SyncPlayAccess:                 "CreateAndJoinGroups",
		},
		Configuration: entities.UserConfig{
			PlayDefaultAudioTrack:      true,
			SubtitleMode:               "Default",
			EnableNextEpisodeAutoPlay:  true,
			RememberAudioSelections:    true,
			RememberSubtitleSelections: true,
		},
	}

	if password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
		user.HasConfiguredPassword = true
	}

	if err := s.db.DB.Create(user).Error; err != nil {
		return nil, err
	}

	s.log.Info().Str("user", name).Msg("user created")
	return user, nil
}

// Delete removes a user.
func (s *Service) Delete(id uuid.UUID) error {
	result := s.db.DB.Delete(&entities.User{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	// Clean up user data
	s.db.DB.Delete(&entities.UserItemData{}, "user_id = ?", id)
	s.db.DB.Delete(&entities.AuthToken{}, "user_id = ?", id)
	s.db.DB.Delete(&entities.DisplayPreferences{}, "user_id = ?", id)
	return result.Error
}

// Update updates user info.
func (s *Service) Update(user *entities.User) error {
	return s.db.DB.Save(user).Error
}

// UpdatePassword changes a user's password.
func (s *Service) UpdatePassword(userID uuid.UUID, currentPassword, newPassword string) error {
	user, err := s.GetByID(userID)
	if err != nil {
		return err
	}

	// Verify current password if set
	if user.HasPassword && currentPassword != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
			return ErrInvalidPassword
		}
	}

	if newPassword == "" {
		user.PasswordHash = ""
		user.HasPassword = false
		user.HasConfiguredPassword = false
	} else {
		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hash)
		user.HasPassword = true
		user.HasConfiguredPassword = true
	}

	return s.db.DB.Save(user).Error
}

// UpdatePolicy updates a user's policy.
func (s *Service) UpdatePolicy(userID uuid.UUID, policy entities.UserPolicy) error {
	return s.db.DB.Model(&entities.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"policy_is_administrator":                  policy.IsAdministrator,
		"policy_is_hidden":                         policy.IsHidden,
		"policy_is_disabled":                       policy.IsDisabled,
		"policy_enable_remote_access":              policy.EnableRemoteAccess,
		"policy_enable_media_playback":             policy.EnableMediaPlayback,
		"policy_enable_audio_playback_transcoding": policy.EnableAudioPlaybackTranscoding,
		"policy_enable_video_playback_transcoding": policy.EnableVideoPlaybackTranscoding,
		"policy_enable_content_deletion":           policy.EnableContentDeletion,
		"policy_enable_content_downloading":        policy.EnableContentDownloading,
		"policy_remote_client_bitrate_limit":       policy.RemoteClientBitrateLimit,
		"policy_max_active_sessions":               policy.MaxActiveSessions,
	}).Error
}

// GetUserCount returns the total number of users.
func (s *Service) GetUserCount() (int64, error) {
	var count int64
	err := s.db.DB.Model(&entities.User{}).Count(&count).Error
	return count, err
}

// EnsureAdminUser creates a default admin user if no users exist.
func (s *Service) EnsureAdminUser() error {
	count, err := s.GetUserCount()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	user, err := s.Create("admin", "")
	if err != nil {
		return err
	}

	user.Policy.IsAdministrator = true
	return s.Update(user)
}
