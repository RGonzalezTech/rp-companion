package history

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/db"
)

func newTestService(t *testing.T) (*HistoryService, func()) {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// Create a character so foreign keys are satisfied.
	database.Exec("INSERT INTO characters (name, race, class) VALUES ('Thalen', 'Human', 'Paladin')")
	return NewHistoryService(database), func() { database.Close() }
}

func TestAdd(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	charID := int64(1)
	id, err := svc.Add(Translation{
		CharacterID:    &charID,
		OriginalText:   "Hello",
		TranslatedText: "Greetings, traveler",
	})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if id != 1 {
		t.Errorf("expected ID 1, got %d", id)
	}
}

func TestRecent_ReturnsNewestFirst(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	charID := int64(1)
	svc.Add(Translation{CharacterID: &charID, OriginalText: "first", TranslatedText: "premier"})
	svc.Add(Translation{CharacterID: &charID, OriginalText: "second", TranslatedText: "deuxième"})
	svc.Add(Translation{CharacterID: &charID, OriginalText: "third", TranslatedText: "troisième"})

	entries, err := svc.Recent(2)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// Most recent first.
	if entries[0].OriginalText != "third" {
		t.Errorf("expected third first, got %q", entries[0].OriginalText)
	}
	if entries[1].OriginalText != "second" {
		t.Errorf("expected second next, got %q", entries[1].OriginalText)
	}
}

func TestRecent_LessThanLimit(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	charID := int64(1)
	svc.Add(Translation{CharacterID: &charID, OriginalText: "only", TranslatedText: "seul"})

	entries, err := svc.Recent(5)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
}

func TestRecent_Empty(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	entries, err := svc.Recent(10)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestClearAll(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	charID := int64(1)
	svc.Add(Translation{CharacterID: &charID, OriginalText: "a", TranslatedText: "b"})
	svc.Add(Translation{CharacterID: &charID, OriginalText: "c", TranslatedText: "d"})

	err := svc.ClearAll()
	if err != nil {
		t.Fatalf("ClearAll: %v", err)
	}

	entries, _ := svc.Recent(10)
	if len(entries) != 0 {
		t.Errorf("expected 0 entries after ClearAll, got %d", len(entries))
	}
}

func TestRecent_IncludesCharacterName(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	charID := int64(1)
	svc.Add(Translation{CharacterID: &charID, OriginalText: "test", TranslatedText: "test"})

	entries, err := svc.Recent(1)
	if err != nil {
		t.Fatalf("Recent: %v", err)
	}
	if entries[0].CharacterName != "Thalen" {
		t.Errorf("expected CharacterName=Thalen, got %q", entries[0].CharacterName)
	}
}

func TestAdd_NullCharacter(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	id, err := svc.Add(Translation{
		CharacterID:    nil,
		OriginalText:   "hello",
		TranslatedText: "bonjour",
	})
	if err != nil {
		t.Fatalf("Add with nil CharacterID: %v", err)
	}
	if id != 1 {
		t.Errorf("expected ID 1, got %d", id)
	}

	entries, _ := svc.Recent(1)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].CharacterName != "" {
		t.Errorf("expected empty CharacterName for null character, got %q", entries[0].CharacterName)
	}
}
