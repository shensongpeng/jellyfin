package auth

import (
	"crypto/rand"
	"encoding/hex"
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
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserDisabled       = errors.New("user account is disabled")
	ErrTokenRevoked       = errors.New("token has been revoked")
	ErrTokenNotFound      = errors.New("token not found")
)

// Service handles authentication and authorization.
type Service struct {
	db  *database.Database
	cfg *config.Config
	log zerolog.Logger
}

// NewService creates a new auth service.
func NewService(db *database.Database, cfg *config.Config, log zerolog.Logger) *Service {
	return &Service{
		db:  db,
		cfg: cfg,
		log: log.With().Str("service", "auth").Logger(),
	}
}

// AuthenticateByName authenticates a user by username and password.
func (s *Service) AuthenticateByName(username, password, client, deviceID, deviceName, appVersion string) (*entities.AuthToken, error) {
	var user entities.User
	if err := s.db.DB.Where("name = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if user.Policy.IsDisabled {
		return nil, ErrUserDisabled
	}

	// Verify password
	if user.HasPassword {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			// Increment failed login count
			s.db.DB.Model(&user).Update("policy_invalid_login_attempt_count", user.Policy.InvalidLoginAttemptCount+1)
			return nil, ErrInvalidCredentials
		}
	}

	// Reset failed login count on success
	if user.Policy.InvalidLoginAttemptCount > 0 {
		s.db.DB.Model(&user).Update("policy_invalid_login_attempt_count", 0)
	}

	// Update last login
	now := time.Now()
	s.db.DB.Model(&user).Updates(map[string]interface{}{
		"last_login_date":    &now,
		"last_activity_date": &now,
	})

	// Generate token
	token, err := s.createToken(user.ID, client, deviceID, deviceName, appVersion)
	if err != nil {
		return nil, err
	}

	token.User = user
	return token, nil
}

// ValidateToken checks if a token is valid and returns the associated auth token with user.
func (s *Service) ValidateToken(accessToken string) (*entities.AuthToken, error) {
	var token entities.AuthToken
	err := s.db.DB.Preload("User").Where("access_token = ? AND is_active = ?", accessToken, true).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTokenNotFound
		}
		return nil, err
	}

	if token.DateRevoked != nil {
		return nil, ErrTokenRevoked
	}

	return &token, nil
}

// RevokeToken revokes an authentication token.
func (s *Service) RevokeToken(accessToken string) error {
	now := time.Now()
	return s.db.DB.Model(&entities.AuthToken{}).
		Where("access_token = ?", accessToken).
		Updates(map[string]interface{}{
			"is_active":    false,
			"date_revoked": &now,
		}).Error
}

// RevokeAllUserTokens revokes all tokens for a user.
func (s *Service) RevokeAllUserTokens(userID uuid.UUID) error {
	now := time.Now()
	return s.db.DB.Model(&entities.AuthToken{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Updates(map[string]interface{}{
			"is_active":    false,
			"date_revoked": &now,
		}).Error
}

// HashPassword creates a bcrypt hash of a password.
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// createToken generates a new authentication token.
func (s *Service) createToken(userID uuid.UUID, client, deviceID, deviceName, appVersion string) (*entities.AuthToken, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}

	token := &entities.AuthToken{
		ID:          uuid.New(),
		AccessToken: hex.EncodeToString(tokenBytes),
		UserID:      userID,
		DeviceID:    deviceID,
		DeviceName:  deviceName,
		Client:      client,
		AppVersion:  appVersion,
		IsActive:    true,
	}

	if err := s.db.DB.Create(token).Error; err != nil {
		return nil, err
	}

	return token, nil
}
