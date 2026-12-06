package bridge

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/RGonzalezTech/rp-companion/internal/core/config"
)

// ConfigStore abstracts the config service for testability.
type ConfigStore interface {
	GetConfig() config.AppConfig
	UpdateConfig(func(cfg *config.AppConfig)) error
}

// AppService is registered with Wails v3 via application.NewService(...).
// Keep business logic in internal/core/ and map results into explicit DTOs here.
type AppService struct {
	configStore ConfigStore
}

func NewAppServiceWithConfig(configStore ConfigStore) *AppService {
	return &AppService{configStore: configStore}
}

// GetSettings returns the current app configuration as a DTO.
// The bridge transforms core/config.AppConfig → SettingsDTO with camelCase JSON tags.
func (s *AppService) GetSettings() (SettingsDTO, error) {
	if s.configStore == nil {
		return SettingsDTO{}, nil
	}
	cfg := s.configStore.GetConfig()
	return SettingsDTO{
		APIBaseURL: cfg.APIBaseURL,
		AutoStart:  cfg.AutoStart,
		LogLevel:   cfg.LogLevel,

		LLMProvider:    cfg.LLMProvider,
		LLMBaseURL:     cfg.LLMBaseURL,
		LLMAPIKey:      cfg.LLMAPIKey,
		LLMModel:       cfg.LLMModel,
		LLMTemperature: cfg.LLMTemperature,
		LLMMaxTokens:   cfg.LLMMaxTokens,
		Hotkey:         cfg.Hotkey,
		AlwaysOnTop:    cfg.AlwaysOnTop,
	}, nil
}

// validLogLevels are the allowed log level strings.
var validLogLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}

// UpdateSettings applies configuration changes from the UI and persists them.
func (s *AppService) UpdateSettings(dto SettingsDTO) error {
	// Validate log level before persisting.
	if dto.LogLevel != "" && !validLogLevels[dto.LogLevel] {
		return fmt.Errorf("invalid log level %q: must be one of debug, info, warn, error", dto.LogLevel)
	}
	// Validate API base URL is non-empty if provided.
	if dto.APIBaseURL != "" && !strings.HasPrefix(dto.APIBaseURL, "http") {
		return fmt.Errorf("invalid API base URL %q: must start with http:// or https://", dto.APIBaseURL)
	}
	// Validate LLM base URL if provided.
	if dto.LLMBaseURL != "" && !strings.HasPrefix(dto.LLMBaseURL, "http") {
		return fmt.Errorf("invalid LLM base URL %q: must start with http:// or https://", dto.LLMBaseURL)
	}
	// Validate LLM temperature range (0.0–2.0).
	if dto.LLMTemperature != 0 && (dto.LLMTemperature < 0.0 || dto.LLMTemperature > 2.0) {
		return fmt.Errorf("invalid LLM temperature %f: must be between 0.0 and 2.0", dto.LLMTemperature)
	}
	// Validate LLM max tokens.
	if dto.LLMMaxTokens != 0 && dto.LLMMaxTokens < 1 {
		return fmt.Errorf("invalid LLM max tokens %d: must be > 0", dto.LLMMaxTokens)
	}
	if s.configStore == nil {
		return fmt.Errorf("bridge: config store not wired; use NewAppServiceWithConfig to enable settings")
	}
	if err := s.configStore.UpdateConfig(func(cfg *config.AppConfig) {
		cfg.APIBaseURL = dto.APIBaseURL
		cfg.AutoStart = dto.AutoStart
		cfg.LogLevel = dto.LogLevel
		cfg.LLMProvider = dto.LLMProvider
		cfg.LLMBaseURL = dto.LLMBaseURL
		cfg.LLMAPIKey = dto.LLMAPIKey
		cfg.LLMModel = dto.LLMModel
		cfg.LLMTemperature = dto.LLMTemperature
		cfg.LLMMaxTokens = dto.LLMMaxTokens
		cfg.Hotkey = dto.Hotkey
		cfg.AlwaysOnTop = dto.AlwaysOnTop
	}); err != nil {
		return err
	}
	slog.Debug("settings updated", "logLevel", dto.LogLevel)
	return nil
}
