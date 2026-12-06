package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func main() {
	// Extract description: skip the program name and any "--" separator
	// inserted by `go run` between go flags and program arguments.
	args := os.Args[1:]
	var description string
	for _, a := range args {
		if a != "--" {
			description = a
			break
		}
	}
	if description == "" {
		fmt.Fprintf(os.Stderr, "Usage: migrate-gen <description>\n")
		fmt.Fprintf(os.Stderr, "Example: migrate-gen \"add last_used to characters\"\n")
		os.Exit(1)
	}

	moduleRoot, err := findModuleRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fpath, err := createMigration(moduleRoot, description)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(fpath)
}

// timestamp returns the current UTC time formatted as YYYYMMDD_HHMMSS.
func timestamp() string {
	return time.Now().UTC().Format("20060102_150405")
}

// slugify converts a description into a filename-safe slug:
// lowercase, non-alphanumeric characters replaced with underscores,
// consecutive underscores collapsed, leading/trailing trimmed.
var slugRE = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	re := slugRE
	s = re.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	return s
}

// findModuleRoot walks up from the current working directory until it
// finds a go.mod file. Returns the directory path containing go.mod,
// or an error if not found.
func findModuleRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	dir := cwd
	for {
		modPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(modPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root without finding go.mod
			return "", fmt.Errorf("go.mod not found in any parent directory of %s", cwd)
		}
		dir = parent
	}
}

// createMigration generates a timestamp-prefixed migration stub file.
// It returns the absolute path to the created file, or an error.
func createMigration(moduleRoot, description string) (string, error) {
	ts := timestamp()
	slug := slugify(description)
	filename := ts + "_" + slug + ".sql"

	outputDir := filepath.Join(moduleRoot, "internal", "core", "db", "migrations")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("create migrations directory: %w", err)
	}

	fpath := filepath.Join(outputDir, filename)

	// Refuse to overwrite existing files
	if _, err := os.Stat(fpath); err == nil {
		return "", fmt.Errorf("file already exists: %s", fpath)
	}

	content := fmt.Sprintf("-- Migration: %s\n", description)
	if err := os.WriteFile(fpath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("write migration file: %w", err)
	}

	return fpath, nil
}
