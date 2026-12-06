// Package history records translation history (original → translated pairs)
// so users can review and reuse past translations.
//
// Core package — must not import Wails packages.
package history

import (
	"database/sql"
	"fmt"
	"time"
)

// Translation represents a single translation history entry.
type Translation struct {
	ID             int64
	CharacterID    *int64 // nullable; NULL if the character was deleted
	CharacterName  string // resolved from characters table on read
	OriginalText   string
	TranslatedText string
	CreatedAt      time.Time
}

// HistoryService records and queries translation history.
type HistoryService struct {
	db *sql.DB
}

// NewHistoryService creates a service backed by the given database.
func NewHistoryService(db *sql.DB) *HistoryService {
	return &HistoryService{db: db}
}

// Add inserts a translation history entry and returns its ID.
// CharacterID may be nil for translations not associated with a character.
func (s *HistoryService) Add(entry Translation) (int64, error) {
	result, err := s.db.Exec(
		"INSERT INTO translations (character_id, original_text, translated_text) VALUES (?, ?, ?)",
		entry.CharacterID, entry.OriginalText, entry.TranslatedText,
	)
	if err != nil {
		return 0, fmt.Errorf("add translation: %w", err)
	}
	return result.LastInsertId()
}

// Recent returns the most recent translation entries, newest first.
// Joins with characters to resolve character names.
func (s *HistoryService) Recent(limit int) ([]Translation, error) {
	rows, err := s.db.Query(
		`SELECT t.id, t.character_id, COALESCE(c.name, ''), t.original_text, t.translated_text, t.created_at
		 FROM translations t
		 LEFT JOIN characters c ON t.character_id = c.id
		 ORDER BY t.created_at DESC, t.id DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("recent translations: %w", err)
	}
	defer rows.Close()

	var entries []Translation
	for rows.Next() {
		var e Translation
		var createdAtStr string
		if err := rows.Scan(&e.ID, &e.CharacterID, &e.CharacterName, &e.OriginalText, &e.TranslatedText, &createdAtStr); err != nil {
			return nil, fmt.Errorf("scan translation: %w", err)
		}
		e.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ClearAll deletes every translation history entry.
func (s *HistoryService) ClearAll() error {
	_, err := s.db.Exec("DELETE FROM translations")
	if err != nil {
		return fmt.Errorf("clear translations: %w", err)
	}
	return nil
}
