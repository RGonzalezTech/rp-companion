// Package config provides portable-aware TOML configuration file
// loading and saving. The package takes a file path as input — the
// caller (typically the platform layer) resolves the path using
// platform.ConfigDir(appName). This package does not import Wails
// or platform packages and stays pure Go.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

// AppConfig holds all user-facing configuration values serialized as TOML.
type AppConfig struct {
	APIBaseURL string `toml:"api_base_url"`
	AutoStart  bool   `toml:"auto_start"`
	LogLevel   string `toml:"log_level"`

	// LLM settings.
	LLMProvider    string  `toml:"llm_provider"`
	LLMBaseURL     string  `toml:"llm_base_url"`
	LLMAPIKey      string  `toml:"llm_api_key"`
	LLMModel       string  `toml:"llm_model"`
	LLMTemperature float64 `toml:"llm_temperature"`
	LLMMaxTokens   int     `toml:"llm_max_tokens"`

	// UI settings.
	Hotkey      string `toml:"hotkey"`
	AlwaysOnTop bool   `toml:"always_on_top"`

	// Overlay mode. Bounds are physical pixels and stay out of the bridge DTO.
	OverlayMode      bool `toml:"overlay_mode"`
	OverlayX         int  `toml:"overlay_x"`
	OverlayY         int  `toml:"overlay_y"`
	OverlayW         int  `toml:"overlay_w"`
	OverlayH         int  `toml:"overlay_h"`
	OverlayHasBounds bool `toml:"overlay_has_bounds"`

	// LastModified tracks when the config was last changed.
	// This is intentionally EXCLUDED from the bridge DTO —
	// it's internal bookkeeping the UI doesn't need.
	LastModified time.Time `toml:"last_modified"`
}

// DefaultConfig returns a sensible baseline configuration.
func DefaultConfig() *AppConfig {
	return &AppConfig{
		APIBaseURL: "",
		AutoStart:  false,
		LogLevel:   "info",

		LLMProvider:    "openrouter",
		LLMBaseURL:     "https://openrouter.ai/api/v1",
		LLMModel:       "openai/gpt-4o-mini",
		LLMTemperature: 0.7,
		LLMMaxTokens:   256,
		Hotkey:         "Ctrl+Shift+T",
		AlwaysOnTop:    false,
		OverlayMode:    false,
	}
}

// Load reads and parses a TOML file at path. If the file does not
// exist, it returns DefaultConfig() with a nil error so callers
// start with defaults on first run. Any parse error returns a
// wrapped error so the caller can surface it.
func Load(path string) (*AppConfig, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	return cfg, nil
}

// Save writes cfg to path as TOML, creating parent directories as
// needed. The file is written atomically by writing to a temporary
// file first, then renaming.
func Save(path string, cfg *AppConfig) error {
	if cfg == nil {
		return errors.New("config: cannot save nil config")
	}

	cfg.LastModified = time.Now()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir %s: %w", dir, err)
	}

	f, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpPath := f.Name()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(cfg); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("encode config: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp config: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("commit config %s: %w", path, err)
	}

	return nil
}
