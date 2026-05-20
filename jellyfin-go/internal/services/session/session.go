package session

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jellyfin/jellyfin-go/internal/config"
	"github.com/jellyfin/jellyfin-go/internal/models/entities"
	"github.com/rs/zerolog"
)

// Service manages active sessions.
type Service struct {
	cfg      *config.Config
	log      zerolog.Logger
	mu       sync.RWMutex
	sessions map[string]*entities.Session
}

// NewService creates a new session service.
func NewService(cfg *config.Config, log zerolog.Logger) *Service {
	return &Service{
		cfg:      cfg,
		log:      log.With().Str("service", "session").Logger(),
		sessions: make(map[string]*entities.Session),
	}
}

// Start starts the session cleanup goroutine.
func (s *Service) Start(ctx context.Context) {
	go s.cleanupLoop(ctx)
}

// GetOrCreate gets an existing session or creates a new one.
func (s *Service) GetOrCreate(userID uuid.UUID, userName, client, deviceID, deviceName, appVersion, remoteAddr string) *entities.Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Key by device ID
	key := deviceID
	if sess, ok := s.sessions[key]; ok {
		sess.LastActivityDate = time.Now()
		sess.RemoteEndPoint = remoteAddr
		return sess
	}

	sess := &entities.Session{
		ID:                 uuid.New().String(),
		UserID:             userID,
		UserName:           userName,
		Client:             client,
		DeviceID:           deviceID,
		DeviceName:         deviceName,
		ApplicationVersion: appVersion,
		RemoteEndPoint:     remoteAddr,
		LastActivityDate:   time.Now(),
		IsActive:           true,
		SupportsRemoteControl: true,
	}
	s.sessions[key] = sess
	return sess
}

// GetAll returns all active sessions.
func (s *Service) GetAll() []*entities.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*entities.Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		if sess.IsActive {
			result = append(result, sess)
		}
	}
	return result
}

// GetByID returns a session by ID.
func (s *Service) GetByID(sessionID string) *entities.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, sess := range s.sessions {
		if sess.ID == sessionID {
			return sess
		}
	}
	return nil
}

// ReportPlaybackStart updates session with playback start info.
func (s *Service) ReportPlaybackStart(deviceID string, item *entities.BaseItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if sess, ok := s.sessions[deviceID]; ok {
		sess.NowPlayingItem = item
		sess.PlayState = &entities.PlayState{
			CanSeek: true,
		}
		sess.LastActivityDate = time.Now()
	}
}

// ReportPlaybackProgress updates session with progress info.
func (s *Service) ReportPlaybackProgress(deviceID string, positionTicks *int64, isPaused bool, isMuted bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if sess, ok := s.sessions[deviceID]; ok {
		if sess.PlayState == nil {
			sess.PlayState = &entities.PlayState{}
		}
		sess.PlayState.PositionTicks = positionTicks
		sess.PlayState.IsPaused = isPaused
		sess.PlayState.IsMuted = isMuted
		sess.LastActivityDate = time.Now()
	}
}

// ReportPlaybackStopped clears playback info from session.
func (s *Service) ReportPlaybackStopped(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if sess, ok := s.sessions[deviceID]; ok {
		sess.NowPlayingItem = nil
		sess.PlayState = nil
		sess.LastActivityDate = time.Now()
	}
}

// Remove removes a session.
func (s *Service) Remove(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, deviceID)
}

// cleanupLoop periodically removes inactive sessions.
func (s *Service) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	timeout := time.Duration(s.cfg.Auth.SessionTimeout) * time.Minute

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()
			for key, sess := range s.sessions {
				if now.Sub(sess.LastActivityDate) > timeout {
					delete(s.sessions, key)
				}
			}
			s.mu.Unlock()
		}
	}
}
