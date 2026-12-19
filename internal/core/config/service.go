package config

import (
	"fmt"
	"sync"
)

// Service wraps AppConfig with thread-safe read/write access and
// typed getters/setters for the settings UI layer.
//
// Zero Wails imports. Callers resolve the config path via
// platform.ConfigDir(appName) and inject it.
type Service struct {
	mu   sync.RWMutex
	cfg  *AppConfig
	path string
}

// NewService loads config from path (or defaults if the file doesn't exist).
func NewService(path string) (*Service, error) {
	cfg, err := Load(path)
	if err != nil {
		return nil, fmt.Errorf("config service: %w", err)
	}
	return &Service{cfg: cfg, path: path}, nil
}

// APIBaseURL returns the configured API base URL.
func (s *Service) APIBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.APIBaseURL
}

// SetAPIBaseURL updates the API base URL.
func (s *Service) SetAPIBaseURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.APIBaseURL = url
}

// AutoStart returns whether the app should start with the user session.
func (s *Service) AutoStart() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.AutoStart
}

// SetAutoStart toggles automatic startup.
func (s *Service) SetAutoStart(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.AutoStart = enabled
}

// LogLevel returns the configured log level.
func (s *Service) LogLevel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.LogLevel
}

// SetLogLevel updates the log level.
func (s *Service) SetLogLevel(level string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.LogLevel = level
}

// Save persists the current configuration to disk (atomic write).
func (s *Service) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Save(s.path, s.cfg)
}

// GetConfig returns a copy of the current AppConfig for DTO mapping.
func (s *Service) GetConfig() AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return *s.cfg
}

// UpdateConfig applies multiple changes and persists. The fn receives
// a mutable copy; changes are applied and saved atomically. The live
// config is replaced only when Save succeeds — on error it is left
// untouched.
func (s *Service) UpdateConfig(fn func(cfg *AppConfig)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// AppConfig holds only value types (strings, numbers, bools, and
	// time.Time), so a shallow copy is a full copy. A future slice, map,
	// or pointer field would need a deep copy here, or the copy would
	// share state with the live config.
	next := *s.cfg
	fn(&next)
	if err := Save(s.path, &next); err != nil {
		return err
	}
	*s.cfg = next
	return nil
}
