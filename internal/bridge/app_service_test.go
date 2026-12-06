package bridge_test

import (
	"testing"
	"time"

	"github.com/RGonzalezTech/rp-companion/internal/bridge"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
)

// mockConfigStore implements bridge.ConfigStore for testing.
type mockConfigStore struct {
	cfg config.AppConfig
}

func (m *mockConfigStore) GetConfig() config.AppConfig { return m.cfg }

func (m *mockConfigStore) UpdateConfig(fn func(cfg *config.AppConfig)) error {
	fn(&m.cfg)
	return nil
}

func TestGetSettings_ReturnsDefaults(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{
			APIBaseURL: "https://api.example.com",
			AutoStart:  true,
			LogLevel:   "debug",
		},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if dto.APIBaseURL != "https://api.example.com" {
		t.Errorf("APIBaseURL: got %q", dto.APIBaseURL)
	}
	if !dto.AutoStart {
		t.Error("expected AutoStart=true")
	}
	if dto.LogLevel != "debug" {
		t.Errorf("LogLevel: got %q", dto.LogLevel)
	}
}

func TestGetSettings_MapsLLMFields(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{
			LLMProvider:    "openrouter",
			LLMBaseURL:     "https://openrouter.ai/api/v1",
			LLMModel:       "openai/gpt-4o-mini",
			LLMTemperature: 0.7,
			LLMMaxTokens:   256,
			Hotkey:         "Ctrl+Shift+T",
			AlwaysOnTop:    false,
		},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if dto.LLMProvider != "openrouter" {
		t.Errorf("LLMProvider: got %q", dto.LLMProvider)
	}
	if dto.LLMBaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("LLMBaseURL: got %q", dto.LLMBaseURL)
	}
	if dto.LLMModel != "openai/gpt-4o-mini" {
		t.Errorf("LLMModel: got %q", dto.LLMModel)
	}
	if dto.LLMTemperature != 0.7 {
		t.Errorf("LLMTemperature: got %f", dto.LLMTemperature)
	}
	if dto.LLMMaxTokens != 256 {
		t.Errorf("LLMMaxTokens: got %d", dto.LLMMaxTokens)
	}
	if dto.Hotkey != "Ctrl+Shift+T" {
		t.Errorf("Hotkey: got %q", dto.Hotkey)
	}
	if dto.AlwaysOnTop {
		t.Error("expected AlwaysOnTop=false")
	}
}

func TestUpdateSettings_AppliesChanges(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{APIBaseURL: "old", AutoStart: false, LogLevel: "info"},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	err := svc.UpdateSettings(bridge.SettingsDTO{
		APIBaseURL: "http://new-url.example.com",
		AutoStart:  true,
		LogLevel:   "warn",
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	cfg := store.GetConfig()
	if cfg.APIBaseURL != "http://new-url.example.com" {
		t.Errorf("APIBaseURL: got %q", cfg.APIBaseURL)
	}
	if !cfg.AutoStart {
		t.Error("expected AutoStart=true")
	}
	if cfg.LogLevel != "warn" {
		t.Errorf("LogLevel: got %q", cfg.LogLevel)
	}
}

func TestGetSettings_ExcludesLastModified(t *testing.T) {
	cfg := config.AppConfig{
		APIBaseURL:   "http://example.com",
		AutoStart:    true,
		LogLevel:     "debug",
		LastModified: time.Now(),
	}
	store := &mockConfigStore{cfg: cfg}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings() unexpected error: %v", err)
	}
	if store.cfg.LastModified.IsZero() {
		t.Error("core config should have LastModified set")
	}
	if dto.APIBaseURL != "http://example.com" {
		t.Errorf("APIBaseURL = %q, want %q", dto.APIBaseURL, "http://example.com")
	}
}

func TestUpdateSettings_InvalidLogLevel(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LogLevel: "invalid"})
	if err == nil {
		t.Error("expected error for invalid log level")
	}
}

func TestUpdateSettings_InvalidAPIURL(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{APIBaseURL: "not-a-url"})
	if err == nil {
		t.Error("expected error for invalid API base URL")
	}
}

func TestUpdateSettings_InvalidLLMBaseURL(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMBaseURL: "not-a-url"})
	if err == nil {
		t.Error("expected error for invalid LLM base URL")
	}
}

func TestUpdateSettings_InvalidLLMTemperature(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMTemperature: 3.0})
	if err == nil {
		t.Error("expected error for LLM temperature > 2.0")
	}
}

func TestUpdateSettings_InvalidLLMMaxTokens(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMMaxTokens: -1})
	if err == nil {
		t.Error("expected error for LLM max tokens = -1")
	}
}

func TestUpdateSettings_ValidInput(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{
		LogLevel:       "debug",
		APIBaseURL:     "http://localhost:8080",
		LLMBaseURL:     "https://openrouter.ai/api/v1",
		LLMTemperature: 0.7,
		LLMMaxTokens:   256,
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdateSettings_AppliesLLMFields(t *testing.T) {
	store := &mockConfigStore{}
	svc := bridge.NewAppServiceWithConfig(store)

	err := svc.UpdateSettings(bridge.SettingsDTO{
		LLMProvider:    "openai",
		LLMBaseURL:     "https://api.openai.com/v1",
		LLMModel:       "gpt-4o",
		LLMTemperature: 1.0,
		LLMMaxTokens:   512,
		Hotkey:         "Ctrl+Shift+R",
		AlwaysOnTop:    true,
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	cfg := store.GetConfig()
	if cfg.LLMProvider != "openai" {
		t.Errorf("LLMProvider: got %q", cfg.LLMProvider)
	}
	if cfg.LLMBaseURL != "https://api.openai.com/v1" {
		t.Errorf("LLMBaseURL: got %q", cfg.LLMBaseURL)
	}
	if cfg.LLMModel != "gpt-4o" {
		t.Errorf("LLMModel: got %q", cfg.LLMModel)
	}
	if cfg.LLMTemperature != 1.0 {
		t.Errorf("LLMTemperature: got %f", cfg.LLMTemperature)
	}
	if cfg.LLMMaxTokens != 512 {
		t.Errorf("LLMMaxTokens: got %d", cfg.LLMMaxTokens)
	}
	if cfg.Hotkey != "Ctrl+Shift+R" {
		t.Errorf("Hotkey: got %q", cfg.Hotkey)
	}
	if !cfg.AlwaysOnTop {
		t.Error("expected AlwaysOnTop=true")
	}
}
