//go:build windows && !server

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDir_PortableSentinel(t *testing.T) {
	dir := t.TempDir()

	// Simulate executable living in this dir with a .portable file.
	portableFile := filepath.Join(dir, ".portable")
	if err := os.WriteFile(portableFile, nil, 0644); err != nil {
		t.Fatalf("failed to create .portable: %v", err)
	}

	// Override exe path so DataDir thinks the exe is in dir.
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	got := DataDir("testapp")
	if got != dir {
		t.Errorf("portable mode: DataDir = %q, want %q", got, dir)
	}
}

func TestDataDir_InstalledMode(t *testing.T) {
	dir := t.TempDir()

	// Simulate exe in C:\Program Files\TestApp — a system path.
	testExeOverride = filepath.Join(`C:\Program Files\TestApp`, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	// Set APPDATA to a temp dir.
	appDataDir := filepath.Join(dir, "AppData", "Roaming")
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		t.Fatalf("failed to create appdata dir: %v", err)
	}
	t.Setenv("APPDATA", appDataDir)

	got := DataDir("testapp")
	want := filepath.Join(appDataDir, "testapp")
	if got != want {
		t.Errorf("installed mode: DataDir = %q, want %q", got, want)
	}
}

func TestDataDir_NoAppDataFallback(t *testing.T) {
	dir := t.TempDir()

	// Simulate exe in a non-system path with no .portable and no APPDATA.
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	// Clear APPDATA.
	t.Setenv("APPDATA", "")

	got := DataDir("testapp")
	if got != dir {
		t.Errorf("fallback mode (no APPDATA): DataDir = %q, want %q", got, dir)
	}
}

func TestConfigDir(t *testing.T) {
	dir := t.TempDir()
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	if got := ConfigDir("app"); got != dir {
		t.Errorf("ConfigDir = %q, want %q", got, dir)
	}
}

func TestLogDir(t *testing.T) {
	dir := t.TempDir()
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	got := LogDir("app")
	want := filepath.Join(dir, "logs")
	if got != want {
		t.Errorf("LogDir = %q, want %q", got, want)
	}
}

func TestCrashDir(t *testing.T) {
	dir := t.TempDir()
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	got := CrashDir("app")
	want := filepath.Join(dir, "crashes")
	if got != want {
		t.Errorf("CrashDir = %q, want %q", got, want)
	}
}

func TestDatabasePath(t *testing.T) {
	dir := t.TempDir()
	testExeOverride = filepath.Join(dir, "app.exe")
	t.Cleanup(func() { testExeOverride = "" })

	got := DatabasePath("app")
	want := filepath.Join(dir, "data.db")
	if got != want {
		t.Errorf("DatabasePath = %q, want %q", got, want)
	}
}

func TestIsSystemPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"Program Files", `C:\Program Files\Foo`, true},
		{"Program Files (x86)", `C:\Program Files (x86)\Bar`, true},
		{"ProgramData", `C:\ProgramData\Baz`, true},
		{"System32", `C:\Windows\System32`, true},
		{"User Downloads", `C:\Users\test\Downloads`, false},
		{"Portable USB", `E:\PortableApps\MyApp`, false},
		{"Temp directory", `C:\Users\test\AppData\Local\Temp`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSystemPath(tt.path); got != tt.want {
				t.Errorf("isSystemPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
