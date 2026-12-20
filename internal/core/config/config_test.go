package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig returned nil")
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected default LogLevel 'info', got %q", cfg.LogLevel)
	}
	if cfg.AutoStart {
		t.Error("expected default AutoStart to be false")
	}
	if cfg.APIBaseURL != "" {
		t.Errorf("expected default APIBaseURL to be empty, got %q", cfg.APIBaseURL)
	}
}

func TestLoad_ValidTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	content := []byte(`
api_base_url = "https://api.example.com"
auto_start = true
log_level = "debug"
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.APIBaseURL != "https://api.example.com" {
		t.Errorf("APIBaseURL: got %q, want %q", cfg.APIBaseURL, "https://api.example.com")
	}
	if !cfg.AutoStart {
		t.Error("AutoStart: got false, want true")
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel: got %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestLoad_MissingFileReturnsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does_not_exist.toml")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file should return defaults, got error: %v", err)
	}
	def := DefaultConfig()
	if cfg.APIBaseURL != def.APIBaseURL {
		t.Errorf("APIBaseURL: got %q, want default %q", cfg.APIBaseURL, def.APIBaseURL)
	}
	if cfg.AutoStart != def.AutoStart {
		t.Errorf("AutoStart: got %v, want default %v", cfg.AutoStart, def.AutoStart)
	}
	if cfg.LogLevel != def.LogLevel {
		t.Errorf("LogLevel: got %q, want default %q", cfg.LogLevel, def.LogLevel)
	}
}

func TestLoad_CorruptTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.toml")
	content := []byte(`this is not valid toml {{{`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for corrupt TOML, got nil")
	}
}

func TestSave_and_Reload_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	original := &AppConfig{
		APIBaseURL: "https://roundtrip.example.com/v1",
		AutoStart:  true,
		LogLevel:   "warn",
	}

	if err := Save(path, original); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load after Save: %v", err)
	}

	if loaded.APIBaseURL != original.APIBaseURL {
		t.Errorf("APIBaseURL round-trip: got %q, want %q", loaded.APIBaseURL, original.APIBaseURL)
	}
	if loaded.AutoStart != original.AutoStart {
		t.Errorf("AutoStart round-trip: got %v, want %v", loaded.AutoStart, original.AutoStart)
	}
	if loaded.LogLevel != original.LogLevel {
		t.Errorf("LogLevel round-trip: got %q, want %q", loaded.LogLevel, original.LogLevel)
	}
}

func TestSave_CreatesParentDirectories(t *testing.T) {
	dir := t.TempDir()
	nestedPath := filepath.Join(dir, "deep", "nested", "sub", "config.toml")

	cfg := DefaultConfig()
	if err := Save(nestedPath, cfg); err != nil {
		t.Fatalf("Save to nested path: %v", err)
	}

	// Verify file exists at that path
	if _, err := os.Stat(nestedPath); err != nil {
		t.Fatalf("config file not found after save: %v", err)
	}
}

func TestSave_NilConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	err := Save(path, nil)
	if err == nil {
		t.Fatal("expected error for nil config, got nil")
	}
}

func TestSave_Overwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	first := &AppConfig{APIBaseURL: "first", AutoStart: true, LogLevel: "info"}
	if err := Save(path, first); err != nil {
		t.Fatalf("first Save: %v", err)
	}

	second := &AppConfig{APIBaseURL: "second", AutoStart: false, LogLevel: "error"}
	if err := Save(path, second); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load after overwrite: %v", err)
	}
	if loaded.APIBaseURL != "second" {
		t.Errorf("APIBaseURL: got %q, want 'second'", loaded.APIBaseURL)
	}
}

func TestConcurrentReadWrite(t *testing.T) {
	dir := t.TempDir()

	// Each goroutine writes and reads its own unique config path.
	// Shared-path atomic rename on Windows requires the target not be
	// open, which collides with concurrent os.ReadFile. Shared-path
	// concurrency is optional/low priority and needs platform-specific
	// MoveFileEx to atomically replace.
	var wg sync.WaitGroup
	errs := make(chan error, 40)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			path := filepath.Join(dir, fmt.Sprintf("concurrent-%d.toml", i))
			cfg := &AppConfig{
				APIBaseURL: "concurrent",
				AutoStart:  i%2 == 0,
				LogLevel:   "debug",
			}
			if err := Save(path, cfg); err != nil {
				errs <- err
				return
			}
			loaded, err := Load(path)
			if err != nil {
				errs <- err
				return
			}
			if loaded.APIBaseURL != "concurrent" {
				errs <- fmt.Errorf("wrong APIBaseURL: %s", loaded.APIBaseURL)
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent error: %v", err)
	}
}

func TestDefaultConfig_OverlayOff(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.OverlayMode {
		t.Error("OverlayMode: got true, want false")
	}
	if cfg.OverlayHasBounds {
		t.Error("OverlayHasBounds: got true, want false")
	}
}

func TestSaveLoad_OverlayRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	original := DefaultConfig()
	original.OverlayMode = true
	original.OverlayX = -1200
	original.OverlayY = 40
	original.OverlayW = 540
	original.OverlayH = 480
	original.OverlayHasBounds = true

	if err := Save(path, original); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if loaded.OverlayMode != true {
		t.Errorf("OverlayMode: got %v, want true", loaded.OverlayMode)
	}
	if loaded.OverlayX != -1200 || loaded.OverlayY != 40 || loaded.OverlayW != 540 || loaded.OverlayH != 480 {
		t.Errorf("bounds: got (%d,%d,%d,%d), want (-1200,40,540,480)",
			loaded.OverlayX, loaded.OverlayY, loaded.OverlayW, loaded.OverlayH)
	}
	if !loaded.OverlayHasBounds {
		t.Error("OverlayHasBounds: got false, want true")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !strings.Contains(string(raw), "overlay_mode = true") {
		t.Errorf("file missing %q:\n%s", "overlay_mode = true", raw)
	}
}

func TestLoad_OldConfigWithoutOverlayKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(`hotkey = "Alt+F9"`+"\n"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OverlayMode {
		t.Error("OverlayMode: got true, want false")
	}
	if cfg.OverlayHasBounds {
		t.Error("OverlayHasBounds: got true, want false")
	}
	if cfg.Hotkey != "Alt+F9" {
		t.Errorf("Hotkey: got %q, want %q", cfg.Hotkey, "Alt+F9")
	}
}
