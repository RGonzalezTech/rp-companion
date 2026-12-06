package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"add last_used", "add_last_used"},
		{"Fix: characters table", "fix_characters_table"},
		{"  spaces  ", "spaces"},
		{"hello--world", "hello_world"},
		{"UPPER CASE", "upper_case"},
		{"dots.and-dashes", "dots_and_dashes"},
	}

	for _, tt := range tests {
		got := slugify(tt.input)
		if got != tt.expected {
			t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestTimestampFormat(t *testing.T) {
	ts := timestamp()
	// Must match YYYYMMDD_HHMMSS
	matched, err := regexp.MatchString(`^\d{8}_\d{6}$`, ts)
	if err != nil {
		t.Fatalf("regex error: %v", err)
	}
	if !matched {
		t.Errorf("timestamp %q does not match YYYYMMDD_HHMMSS format", ts)
	}
	if len(ts) != 15 {
		t.Errorf("timestamp %q length %d, want 15", ts, len(ts))
	}
}

func TestFileCreation(t *testing.T) {
	// Create a temp module root with go.mod
	tmp, err := os.MkdirTemp("", "migrate-gen-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	defer os.RemoveAll(tmp)

	// Write a go.mod
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module test\n\ngo 1.26\n"), 0644); err != nil {
		t.Fatalf("WriteFile go.mod: %v", err)
	}

	// Create the migrations dir (simulate module structure)
	migrationsDir := filepath.Join(tmp, "internal", "core", "db", "migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		t.Fatalf("MkdirAll migrations: %v", err)
	}

	// Change to tmp so findModuleRoot works from cwd
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	defer os.Chdir(origWd)
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("Chdir tmp: %v", err)
	}

	// Create the migration file using our helper
	fpath, err := createMigration(tmp, "add last_used to characters")
	if err != nil {
		t.Fatalf("createMigration: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(fpath); os.IsNotExist(err) {
		t.Errorf("expected file %q to exist, but it doesn't", fpath)
	}

	// Verify content
	data, err := os.ReadFile(fpath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "-- Migration: add last_used to characters") {
		t.Errorf("expected header comment in file, got:\n%s", content)
	}
	if !strings.HasSuffix(content, "\n") {
		t.Errorf("expected trailing newline, got: %q", content)
	}
}

func TestFileExistsRefusal(t *testing.T) {
	tmp, err := os.MkdirTemp("", "migrate-gen-exists-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	defer os.RemoveAll(tmp)

	// Write a go.mod
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module test\n\ngo 1.26\n"), 0644); err != nil {
		t.Fatalf("WriteFile go.mod: %v", err)
	}

	// Create migration dir
	migrationsDir := filepath.Join(tmp, "internal", "core", "db", "migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		t.Fatalf("MkdirAll migrations: %v", err)
	}

	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	defer os.Chdir(origWd)
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("Chdir tmp: %v", err)
	}

	// First creation should succeed
	_, err = createMigration(tmp, "test migration")
	if err != nil {
		t.Fatalf("first createMigration: %v", err)
	}

	// Second creation with same description should fail
	_, err = createMigration(tmp, "test migration")
	if err == nil {
		t.Errorf("expected error on duplicate description, got nil")
	}
}
