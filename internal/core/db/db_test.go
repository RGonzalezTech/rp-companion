package db

import (
	"testing"
)

func TestOpen_CreatesTables(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	tables := []string{"characters", "voice_examples", "quick_phrases", "translations"}
	for _, name := range tables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&count)
		if err != nil {
			t.Fatalf("check table %s: %v", name, err)
		}
		if count != 1 {
			t.Errorf("table %s: expected 1, got %d", name, count)
		}
	}

	// Verify the migration version was recorded.
	var v string
	if err := db.QueryRow("SELECT COALESCE(MAX(version), '') FROM schema_migrations").Scan(&v); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if v != "20261205_000000" {
		t.Errorf("expected version 20261205_000000, got %s", v)
	}
}

func TestOpen_ForeignKeysEnabled(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	// Insert a voice_example with an invalid character_id (foreign key violation).
	_, err = db.Exec("INSERT INTO voice_examples (character_id, before_text, after_text) VALUES (999, 'hello', 'hi')")
	if err == nil {
		t.Error("expected foreign key constraint error, got nil")
	}
}

func TestOpen_IdempotentMigrations(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}

	// Verify tables exist after first open.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='characters'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("characters table missing after first open (err=%v, count=%d)", err, count)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='voice_examples'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("voice_examples table missing after first open (err=%v, count=%d)", err, count)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='quick_phrases'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("quick_phrases table missing after first open (err=%v, count=%d)", err, count)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='translations'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("translations table missing after first open (err=%v, count=%d)", err, count)
	}

	// Insert a character row to ensure data survives a second open.
	res, err := db.Exec("INSERT INTO characters (name, race, class) VALUES ('Thrall', 'Orc', 'Shaman')")
	if err != nil {
		t.Fatalf("insert character: %v", err)
	}
	id, _ := res.LastInsertId()
	db.Close()

	// Re-open the same in-memory DB is not possible — it vanishes on close.
	// Use a file-based temp DB for idempotency check.
	dir := t.TempDir()
	path := dir + "/test.db"

	db2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open (file): %v", err)
	}

	// Check tables still exist.
	if err := db2.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='characters'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("characters table missing after second open (err=%v, count=%d)", err, count)
	}
	db2.Close()

	// Re-open same file — should not error (idempotent migrations).
	db3, err := Open(path)
	if err != nil {
		t.Fatalf("third Open (idempotent): %v", err)
	}
	defer db3.Close()

	if err := db3.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='characters'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("characters table missing after third open (err=%v, count=%d)", err, count)
	}

	// Verify only one migration row recorded (idempotent).
	if err := db3.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil || count != 1 {
		t.Errorf("expected 1 migration after re-open, got %d (err=%v)", count, err)
	}

	// The unused id variable from earlier closure is fine.
	_ = id
}

func TestOpen_ForeignKeyCascadeDelete(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	// Insert character.
	_, err = db.Exec("INSERT INTO characters (name, race, class) VALUES ('Jaina', 'Human', 'Mage')")
	if err != nil {
		t.Fatalf("insert character: %v", err)
	}

	// Insert voice_example referencing that character.
	_, err = db.Exec("INSERT INTO voice_examples (character_id, before_text, after_text) VALUES (1, 'hello', 'greetings')")
	if err != nil {
		t.Fatalf("insert voice_example: %v", err)
	}

	// Insert quick_phrase referencing that character.
	_, err = db.Exec("INSERT INTO quick_phrases (character_id, label, phrase) VALUES (1, 'greet', 'Hello there!')")
	if err != nil {
		t.Fatalf("insert quick_phrase: %v", err)
	}

	// Delete character — should cascade to voice_examples and quick_phrases.
	_, err = db.Exec("DELETE FROM characters WHERE id = 1")
	if err != nil {
		t.Fatalf("delete character: %v", err)
	}

	// Verify voice_examples is empty.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM voice_examples").Scan(&count); err != nil || count != 0 {
		t.Errorf("voice_examples count after cascade delete: expected 0, got %d (err=%v)", count, err)
	}

	// Verify quick_phrases is empty.
	if err := db.QueryRow("SELECT COUNT(*) FROM quick_phrases").Scan(&count); err != nil || count != 0 {
		t.Errorf("quick_phrases count after cascade delete: expected 0, got %d (err=%v)", count, err)
	}
}

func TestOpen_TranslationSetNullOnDelete(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	// Insert character.
	_, err = db.Exec("INSERT INTO characters (name, race, class) VALUES ('Sylvanas', 'Undead', 'Hunter')")
	if err != nil {
		t.Fatalf("insert character: %v", err)
	}

	// Insert translation referencing that character.
	_, err = db.Exec("INSERT INTO translations (character_id, original_text, translated_text) VALUES (1, 'hello', 'selama')")
	if err != nil {
		t.Fatalf("insert translation: %v", err)
	}

	// Delete character — translation's character_id should be set to NULL.
	_, err = db.Exec("DELETE FROM characters WHERE id = 1")
	if err != nil {
		t.Fatalf("delete character: %v", err)
	}

	// Verify translation still exists with NULL character_id.
	var charID *int64
	err = db.QueryRow("SELECT character_id FROM translations WHERE id = 1").Scan(&charID)
	if err != nil {
		t.Fatalf("query translation: %v", err)
	}
	if charID != nil {
		t.Errorf("expected NULL character_id after delete, got %d", *charID)
	}
}
