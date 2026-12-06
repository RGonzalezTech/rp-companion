package quickphrases

import (
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/db"
)

func newTestService(t *testing.T) (*QuickPhraseService, func()) {
	t.Helper()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	// Create a character so foreign keys are satisfied.
	database.Exec("INSERT INTO characters (name, race, class) VALUES ('Test', 'Human', 'Warrior')")
	return NewQuickPhraseService(database), func() { database.Close() }
}

func TestCreate_EnforcesMax8(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	for i := 0; i < 8; i++ {
		_, err := svc.Create(QuickPhrase{
			CharacterID: 1,
			Label:       "Test",
			Phrase:      "test phrase",
			SortOrder:   i,
		})
		if err != nil {
			t.Fatalf("unexpected error on phrase %d: %v", i+1, err)
		}
	}

	// 9th must error
	_, err := svc.Create(QuickPhrase{
		CharacterID: 1,
		Label:       "Test",
		Phrase:      "overflow",
		SortOrder:   8,
	})
	if err == nil {
		t.Fatal("expected error for 9th phrase, got nil")
	}
}

func TestListByCharacter_OrderedBySortOrder(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	// Insert in reverse order.
	svc.Create(QuickPhrase{CharacterID: 1, Label: "c", Phrase: "third", SortOrder: 3})
	svc.Create(QuickPhrase{CharacterID: 1, Label: "a", Phrase: "first", SortOrder: 1})
	svc.Create(QuickPhrase{CharacterID: 1, Label: "b", Phrase: "second", SortOrder: 2})

	phrases, err := svc.ListByCharacter(1)
	if err != nil {
		t.Fatalf("ListByCharacter: %v", err)
	}
	if len(phrases) != 3 {
		t.Fatalf("expected 3 phrases, got %d", len(phrases))
	}
	if phrases[0].SortOrder != 1 || phrases[0].Label != "a" {
		t.Errorf("expected first phrase sort_order=1, label=a, got %+v", phrases[0])
	}
	if phrases[1].SortOrder != 2 {
		t.Errorf("expected second phrase sort_order=2, got %d", phrases[1].SortOrder)
	}
	if phrases[2].SortOrder != 3 {
		t.Errorf("expected third phrase sort_order=3, got %d", phrases[2].SortOrder)
	}
}

func TestUpdate(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	id, _ := svc.Create(QuickPhrase{CharacterID: 1, Label: "old", Phrase: "old phrase", SortOrder: 1})

	err := svc.Update(QuickPhrase{ID: id, CharacterID: 1, Label: "new", Phrase: "new phrase", SortOrder: 99})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	phrases, _ := svc.ListByCharacter(1)
	if len(phrases) != 1 {
		t.Fatalf("expected 1 phrase, got %d", len(phrases))
	}
	if phrases[0].Label != "new" {
		t.Errorf("expected label=new, got %q", phrases[0].Label)
	}
	if phrases[0].Phrase != "new phrase" {
		t.Errorf("expected phrase=new phrase, got %q", phrases[0].Phrase)
	}
	if phrases[0].SortOrder != 99 {
		t.Errorf("expected sort_order=99, got %d", phrases[0].SortOrder)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	err := svc.Update(QuickPhrase{ID: 999, CharacterID: 1, Label: "x", Phrase: "x", SortOrder: 0})
	if err == nil {
		t.Fatal("expected error for non-existent phrase, got nil")
	}
}

func TestDelete(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	id, _ := svc.Create(QuickPhrase{CharacterID: 1, Label: "test", Phrase: "test", SortOrder: 0})
	err := svc.Delete(id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	phrases, _ := svc.ListByCharacter(1)
	if len(phrases) != 0 {
		t.Errorf("expected 0 phrases after delete, got %d", len(phrases))
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	err := svc.Delete(999)
	if err == nil {
		t.Fatal("expected error for non-existent phrase, got nil")
	}
}

func TestCount(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	svc.Create(QuickPhrase{CharacterID: 1, Label: "a", Phrase: "a", SortOrder: 0})
	svc.Create(QuickPhrase{CharacterID: 1, Label: "b", Phrase: "b", SortOrder: 1})

	count, err := svc.Count(1)
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != 2 {
		t.Errorf("expected count=2, got %d", count)
	}
}

func TestCount_ZeroForEmpty(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	count, err := svc.Count(1)
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != 0 {
		t.Errorf("expected count=0, got %d", count)
	}
}

func TestListByCharacter_Empty(t *testing.T) {
	svc, cleanup := newTestService(t)
	defer cleanup()

	phrases, err := svc.ListByCharacter(1)
	if err != nil {
		t.Fatalf("ListByCharacter: %v", err)
	}
	if len(phrases) != 0 {
		t.Errorf("expected empty list, got %d phrases", len(phrases))
	}
}
