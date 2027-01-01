// Package characters provides CRUD operations for roleplaying characters
// and their voice examples, plus LLM-powered auto-generation of voice examples.
//
// Core package — must not import Wails packages.
package characters

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// LLMClient generates text for voice examples.
type LLMClient interface {
	Translate(ctx context.Context, systemPrompt, userMessage string) (string, error)
}

// Service manages character persistence and voice example generation.
type Service struct {
	db        *sql.DB
	llmClient LLMClient
	llmMu     sync.RWMutex // guards llmClient
}

// NewService creates a Service backed by the given database and optional LLM client.
// llmClient may be nil if only CRUD operations are needed.
func NewService(db *sql.DB, llmClient LLMClient) *Service {
	return &Service{db: db, llmClient: llmClient}
}

// SetLLMClient replaces the client used for later generations, e.g. after the
// LLM settings change.
func (s *Service) SetLLMClient(c LLMClient) {
	s.llmMu.Lock()
	defer s.llmMu.Unlock()
	s.llmClient = c
}

// Create inserts a new character and returns its ID.
// VoiceExamples attached to the Character struct are ignored; use AddVoiceExample.
func (s *Service) Create(c Character) (int64, error) {
	result, err := s.db.Exec(
		"INSERT INTO characters (name, race, class, backstory, notes) VALUES (?, ?, ?, ?, ?)",
		c.Name, c.Race, c.Class, c.Backstory, c.Notes,
	)
	if err != nil {
		return 0, fmt.Errorf("create character: %w", err)
	}
	return result.LastInsertId()
}

// GetAll returns every character, each with its voice examples populated.
func (s *Service) GetAll() ([]Character, error) {
	rows, err := s.db.Query(
		"SELECT id, name, race, class, backstory, notes FROM characters ORDER BY id",
	)
	if err != nil {
		return nil, fmt.Errorf("get all characters: %w", err)
	}
	defer rows.Close()

	var chars []Character
	for rows.Next() {
		var c Character
		if err := rows.Scan(&c.ID, &c.Name, &c.Race, &c.Class, &c.Backstory, &c.Notes); err != nil {
			return nil, fmt.Errorf("scan character: %w", err)
		}
		chars = append(chars, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate characters: %w", err)
	}

	if len(chars) > 0 {
		examplesByChar, err := s.loadAllVoiceExamples(chars)
		if err != nil {
			return nil, fmt.Errorf("load voice examples: %w", err)
		}
		for i := range chars {
			chars[i].VoiceExamples = examplesByChar[chars[i].ID]
		}
	}

	return chars, nil
}

// GetByID returns a single character by primary key. Returns an error if not found.
func (s *Service) GetByID(id int64) (Character, error) {
	var c Character
	err := s.db.QueryRow(
		"SELECT id, name, race, class, backstory, notes FROM characters WHERE id = ?", id,
	).Scan(&c.ID, &c.Name, &c.Race, &c.Class, &c.Backstory, &c.Notes)
	if err == sql.ErrNoRows {
		return Character{}, fmt.Errorf("character %d not found", id)
	}
	if err != nil {
		return Character{}, fmt.Errorf("get character %d: %w", id, err)
	}

	examples, err := s.loadVoiceExamples(c.ID)
	if err != nil {
		return Character{}, fmt.Errorf("load voice examples: %w", err)
	}
	c.VoiceExamples = examples

	return c, nil
}

// Update overwrites all mutable fields of the character identified by c.ID.
func (s *Service) Update(c Character) error {
	result, err := s.db.Exec(
		"UPDATE characters SET name = ?, race = ?, class = ?, backstory = ?, notes = ? WHERE id = ?",
		c.Name, c.Race, c.Class, c.Backstory, c.Notes, c.ID,
	)
	if err != nil {
		return fmt.Errorf("update character %d: %w", c.ID, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("character %d not found", c.ID)
	}
	return nil
}

// Delete removes a character and cascades to its voice examples and quick phrases.
func (s *Service) Delete(id int64) error {
	result, err := s.db.Exec("DELETE FROM characters WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete character %d: %w", id, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("character %d not found", id)
	}
	return nil
}

// AddVoiceExample creates a new voice example for the given character and returns its ID.
func (s *Service) AddVoiceExample(charID int64, before, after string) (int64, error) {
	result, err := s.db.Exec(
		"INSERT INTO voice_examples (character_id, before_text, after_text) VALUES (?, ?, ?)",
		charID, before, after,
	)
	if err != nil {
		return 0, fmt.Errorf("add voice example: %w", err)
	}
	return result.LastInsertId()
}

// DeleteVoiceExamplesByCharacter deletes all voice examples for a character.
// Used during character update to reconcile the full example list.
func (s *Service) DeleteVoiceExamplesByCharacter(charID int64) error {
	_, err := s.db.Exec("DELETE FROM voice_examples WHERE character_id = ?", charID)
	if err != nil {
		return fmt.Errorf("delete voice examples for character %d: %w", charID, err)
	}
	return nil
}

// RemoveVoiceExample deletes a voice example by its own ID.
func (s *Service) RemoveVoiceExample(id int64) error {
	result, err := s.db.Exec("DELETE FROM voice_examples WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("remove voice example %d: %w", id, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("voice example %d not found", id)
	}
	return nil
}

// UpdateVoiceExample updates the before/after text of an existing voice example.
func (s *Service) UpdateVoiceExample(id int64, before, after string) error {
	result, err := s.db.Exec(
		"UPDATE voice_examples SET before_text = ?, after_text = ? WHERE id = ?",
		before, after, id,
	)
	if err != nil {
		return fmt.Errorf("update voice example %d: %w", id, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("voice example %d not found", id)
	}
	return nil
}

// GenerateVoiceExamples calls the LLM with a prompt describing the character
// and returns 3 before/after pairs parsed from the response.
// Requires a non-nil LLM client.
func (s *Service) GenerateVoiceExamples(char Character) ([]VoiceExample, error) {
	s.llmMu.RLock()
	client := s.llmClient
	s.llmMu.RUnlock()
	if client == nil {
		return nil, fmt.Errorf("generate voice examples: no LLM client configured")
	}

	systemPrompt := buildSystemPrompt(char)
	userPrompt := generateExamplesUserPrompt

	raw, err := client.Translate(context.Background(), systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("generate voice examples: %w", err)
	}

	return parseVoiceExamplesResponse(raw)
}

// ---------------------------------------------------------------------------
// internal helpers
// ---------------------------------------------------------------------------

func (s *Service) loadVoiceExamples(charID int64) ([]VoiceExample, error) {
	rows, err := s.db.Query(
		"SELECT id, before_text, after_text FROM voice_examples WHERE character_id = ? ORDER BY id",
		charID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var examples []VoiceExample
	for rows.Next() {
		var ve VoiceExample
		if err := rows.Scan(&ve.ID, &ve.BeforeText, &ve.AfterText); err != nil {
			return nil, err
		}
		examples = append(examples, ve)
	}
	return examples, rows.Err()
}

// loadAllVoiceExamples fetches voice examples for multiple characters in a
// single batch query and groups them by character_id.
func (s *Service) loadAllVoiceExamples(chars []Character) (map[int64][]VoiceExample, error) {
	ids := make([]any, len(chars))
	placeholders := make([]string, len(chars))
	for i, c := range chars {
		ids[i] = c.ID
		placeholders[i] = "?"
	}

	query := "SELECT id, character_id, before_text, after_text FROM voice_examples WHERE character_id IN (" +
		strings.Join(placeholders, ",") + ") ORDER BY id"

	rows, err := s.db.Query(query, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64][]VoiceExample, len(chars))
	for rows.Next() {
		var ve VoiceExample
		var charID int64
		if err := rows.Scan(&ve.ID, &charID, &ve.BeforeText, &ve.AfterText); err != nil {
			return nil, err
		}
		result[charID] = append(result[charID], ve)
	}
	return result, rows.Err()
}

func buildSystemPrompt(c Character) string {
	var sb strings.Builder
	sb.WriteString("You write example data for a roleplaying voice translator for a World of Warcraft character.\n")
	fmt.Fprintf(&sb, "Character name: %s\n", c.Name)
	fmt.Fprintf(&sb, "Race: %s\n", c.Race)
	fmt.Fprintf(&sb, "Class: %s\n", c.Class)
	if c.Backstory != "" {
		fmt.Fprintf(&sb, "Backstory: %s\n", c.Backstory)
	}
	if c.Notes != "" {
		fmt.Fprintf(&sb, "Notes: %s\n", c.Notes)
	}
	return sb.String()
}

// generateExamplesUserPrompt defines the before/after fields so the model
// writes "before" as casual player chat rather than in character.
const generateExamplesUserPrompt = `Generate 3 before/after example pairs for this character.

"before" is the player's raw, out of character chat, exactly as they would type it quickly in the game: short, mostly lowercase, casual modern wording. Slang, abbreviations and minor typos are fine. It must NEVER be in character and never use archaic or fantasy wording.
"after" is that same message rewritten in the character's voice, using their race, class, backstory and notes, and keeping the original meaning.

Good "before": hey guys whats up
Bad "before" (in character, wrong): Hail, friends! How fare thee this day?

Use variety across the 3 pairs: one greeting, one question or request, and one emote whose "before" starts with "/em " (for example "/em waves"). For the emote pair, "after" must also start with "/em " and be a short third-person action description (no dialogue, no quotes).

Respond with ONLY a JSON array: [{"before": "...", "after": "..."}, ...]`

func parseVoiceExamplesResponse(raw string) ([]VoiceExample, error) {
	raw = strings.TrimSpace(raw)

	// Strip markdown code fences if present.
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	// Find the JSON array by locating the opening bracket.
	start := strings.Index(raw, "[")
	if start == -1 {
		return nil, fmt.Errorf("no JSON array found in response")
	}
	raw = raw[start:]

	// Find the matching closing bracket to strip trailing text.
	raw = extractJSONArray(raw)

	var parsed []struct {
		Before string `json:"before"`
		After  string `json:"after"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("parse voice examples JSON: %w", err)
	}

	result := make([]VoiceExample, len(parsed))
	for i, p := range parsed {
		result[i] = VoiceExample{
			BeforeText: p.Before,
			AfterText:  p.After,
		}
	}

	return result, nil
}

// extractJSONArray returns the prefix of s up to and including the
// outermost matching ']', tracking nesting depth.
func extractJSONArray(s string) string {
	depth := 0
	for i, ch := range s {
		switch ch {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return s[:i+1]
			}
		}
	}
	// Unclosed array — return as-is and let json.Unmarshal produce the error.
	return s
}
