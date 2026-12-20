package config

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestService_NewServiceWithDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	if svc.APIBaseURL() != "" {
		t.Errorf("expected empty APIBaseURL, got %q", svc.APIBaseURL())
	}
	if svc.AutoStart() {
		t.Error("expected AutoStart=false")
	}
	if svc.LogLevel() != "info" {
		t.Errorf("expected LogLevel=info, got %q", svc.LogLevel())
	}
}

func TestService_LoadExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	// Pre-create config file
	svc1, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	svc1.SetAPIBaseURL("https://example.com")
	svc1.SetAutoStart(true)
	svc1.SetLogLevel("debug")
	if err := svc1.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Reload from disk
	svc2, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService (reload): %v", err)
	}
	if svc2.APIBaseURL() != "https://example.com" {
		t.Errorf("APIBaseURL: got %q", svc2.APIBaseURL())
	}
	if !svc2.AutoStart() {
		t.Error("expected AutoStart=true")
	}
	if svc2.LogLevel() != "debug" {
		t.Errorf("LogLevel: got %q", svc2.LogLevel())
	}
}

func TestService_SaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	svc.SetAPIBaseURL("https://roundtrip.example.com")
	svc.SetAutoStart(false)
	svc.SetLogLevel("warn")

	if err := svc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, _ := Load(path)
	if loaded.APIBaseURL != "https://roundtrip.example.com" {
		t.Errorf("APIBaseURL: got %q", loaded.APIBaseURL)
	}
}

func TestService_UpdateConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	err = svc.UpdateConfig(func(cfg *AppConfig) {
		cfg.APIBaseURL = "updated"
		cfg.AutoStart = true
		cfg.LogLevel = "error"
	})
	if err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}

	if svc.APIBaseURL() != "updated" {
		t.Errorf("APIBaseURL: got %q", svc.APIBaseURL())
	}
}

func TestUpdateConfig_SaveFails_LeavesConfigUnchanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	svc.SetAPIBaseURL("old")

	// Make Save fail reliably: a regular file used as a parent directory
	// makes os.MkdirAll fail on both Windows and Linux.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	svc.path = filepath.Join(blocker, "config.toml")

	err = svc.UpdateConfig(func(cfg *AppConfig) {
		cfg.APIBaseURL = "new"
		cfg.AutoStart = true
	})
	if err == nil {
		t.Fatal("UpdateConfig: expected error when Save fails, got nil")
	}

	got := svc.GetConfig()
	if got.APIBaseURL != "old" {
		t.Errorf("APIBaseURL: got %q, want %q (live config must be unchanged)", got.APIBaseURL, "old")
	}
	if got.AutoStart {
		t.Error("AutoStart: got true, want false (live config must be unchanged)")
	}
}

func TestService_ConcurrentAccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, err := NewService(path)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			svc.SetAPIBaseURL("concurrent")
			_ = svc.APIBaseURL()
			_ = svc.AutoStart()
			_ = svc.LogLevel()
		}(i)
	}
	wg.Wait()
	// No race detector flag = test passes if no deadlocks
}

func TestService_GetConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	svc, _ := NewService(path)
	svc.SetAPIBaseURL("copy-test")
	svc.SetAutoStart(true)

	cfg := svc.GetConfig()
	if cfg.APIBaseURL != "copy-test" {
		t.Errorf("APIBaseURL: got %q", cfg.APIBaseURL)
	}
	if !cfg.AutoStart {
		t.Error("expected AutoStart=true")
	}
}
