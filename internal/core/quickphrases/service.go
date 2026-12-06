// Package quickphrases manages per-character quick-translation shortcuts
// ("quick phrases") stored in SQLite. Each character may have up to 8 phrases.
//
// Core package — must not import Wails packages.
package quickphrases

import (
	"database/sql"
	"fmt"
)

// QuickPhrase represents a stored quick-translation shortcut.
type QuickPhrase struct {
	ID          int64
	CharacterID int64
	Label       string
	Phrase      string
	SortOrder   int
}

// QuickPhraseService provides CRUD for quick phrases with a per-character
// maximum of 8 phrases.
type QuickPhraseService struct {
	db *sql.DB
}

// NewQuickPhraseService creates a service backed by the given database.
func NewQuickPhraseService(db *sql.DB) *QuickPhraseService {
	return &QuickPhraseService{db: db}
}

// maxPhrasesPerCharacter is the hard limit on quick phrases per character.
const maxPhrasesPerCharacter = 8

// ListByCharacter returns all quick phrases for a character, ordered by sort_order.
func (s *QuickPhraseService) ListByCharacter(charID int64) ([]QuickPhrase, error) {
	rows, err := s.db.Query(
		"SELECT id, character_id, label, phrase, sort_order FROM quick_phrases WHERE character_id = ? ORDER BY sort_order",
		charID,
	)
	if err != nil {
		return nil, fmt.Errorf("list quick phrases: %w", err)
	}
	defer rows.Close()

	var phrases []QuickPhrase
	for rows.Next() {
		var qp QuickPhrase
		if err := rows.Scan(&qp.ID, &qp.CharacterID, &qp.Label, &qp.Phrase, &qp.SortOrder); err != nil {
			return nil, fmt.Errorf("scan quick phrase: %w", err)
		}
		phrases = append(phrases, qp)
	}
	return phrases, rows.Err()
}

// Create inserts a new quick phrase and returns its ID.
// Returns an error if the character already has 8 phrases.
func (s *QuickPhraseService) Create(qp QuickPhrase) (int64, error) {
	count, err := s.Count(qp.CharacterID)
	if err != nil {
		return 0, fmt.Errorf("create quick phrase: %w", err)
	}
	if count >= maxPhrasesPerCharacter {
		return 0, fmt.Errorf("create quick phrase: character %d already has %d phrases (max %d)", qp.CharacterID, count, maxPhrasesPerCharacter)
	}

	result, err := s.db.Exec(
		"INSERT INTO quick_phrases (character_id, label, phrase, sort_order) VALUES (?, ?, ?, ?)",
		qp.CharacterID, qp.Label, qp.Phrase, qp.SortOrder,
	)
	if err != nil {
		return 0, fmt.Errorf("create quick phrase: %w", err)
	}
	return result.LastInsertId()
}

// Update overwrites a quick phrase's label, phrase, and sort_order.
func (s *QuickPhraseService) Update(qp QuickPhrase) error {
	result, err := s.db.Exec(
		"UPDATE quick_phrases SET label = ?, phrase = ?, sort_order = ? WHERE id = ?",
		qp.Label, qp.Phrase, qp.SortOrder, qp.ID,
	)
	if err != nil {
		return fmt.Errorf("update quick phrase %d: %w", qp.ID, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("quick phrase %d not found", qp.ID)
	}
	return nil
}

// Delete removes a quick phrase by ID.
func (s *QuickPhraseService) Delete(id int64) error {
	result, err := s.db.Exec("DELETE FROM quick_phrases WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete quick phrase %d: %w", id, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("quick phrase %d not found", id)
	}
	return nil
}

// Count returns the number of quick phrases for a given character.
func (s *QuickPhraseService) Count(charID int64) (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM quick_phrases WHERE character_id = ?", charID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count quick phrases: %w", err)
	}
	return count, nil
}
