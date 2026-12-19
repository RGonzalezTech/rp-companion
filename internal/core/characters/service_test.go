package characters

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/db"
	"github.com/RGonzalezTech/rp-companion/internal/core/llm"
	"github.com/sashabaranov/go-openai"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func newTestDB(t *testing.T) (*Service, func()) {
	t.Helper()
	db, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	svc := NewService(db, nil)
	return svc, func() { db.Close() }
}

// ---------------------------------------------------------------------------
// CRUD tests
// ---------------------------------------------------------------------------

func TestCreateAndGetAll(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, err := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != 1 {
		t.Errorf("expected ID 1, got %d", id)
	}

	chars, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(chars) != 1 {
		t.Fatalf("expected 1 character, got %d", len(chars))
	}
	if chars[0].Name != "Thalen" {
		t.Errorf("expected Name=Thalen, got %q", chars[0].Name)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	_, err := svc.GetByID(999)
	if err == nil {
		t.Fatal("expected error for missing character, got nil")
	}
}

func TestUpdate(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})

	c, _ := svc.GetByID(id)
	c.Name = "Thalen Dawnshield"
	c.Backstory = "A knight of the Silver Hand"
	err := svc.Update(c)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	updated, _ := svc.GetByID(id)
	if updated.Name != "Thalen Dawnshield" {
		t.Errorf("expected Name=Thalen Dawnshield, got %q", updated.Name)
	}
	if updated.Backstory != "A knight of the Silver Hand" {
		t.Errorf("expected backstory, got %q", updated.Backstory)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	err := svc.Update(Character{ID: 999, Name: "Ghost"})
	if err == nil {
		t.Fatal("expected error for non-existent character, got nil")
	}
}

func TestDelete(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	err := svc.Delete(id)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = svc.GetByID(id)
	if err == nil {
		t.Fatal("expected error for deleted character, got nil")
	}
}

func TestDelete_CascadesVoiceExamples(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	_, _ = svc.AddVoiceExample(id, "hello", "greetings")
	_, _ = svc.AddVoiceExample(id, "bye", "farewell")

	_ = svc.Delete(id)

	chars, _ := svc.GetAll()
	if len(chars) != 0 {
		t.Errorf("expected 0 characters after delete, got %d", len(chars))
	}

	// Verify voice_examples were cascaded-deleted.
	var count int
	if err := svc.db.QueryRow("SELECT COUNT(*) FROM voice_examples WHERE character_id = ?", id).Scan(&count); err != nil {
		t.Fatalf("query voice_examples: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 voice examples after cascading delete, got %d", count)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	err := svc.Delete(999)
	if err == nil {
		t.Fatal("expected error for non-existent character, got nil")
	}
}

// ---------------------------------------------------------------------------
// Voice example tests
// ---------------------------------------------------------------------------

func TestAddVoiceExample(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})

	veID, err := svc.AddVoiceExample(id, "hello", "greetings, traveler")
	if err != nil {
		t.Fatalf("AddVoiceExample: %v", err)
	}
	if veID != 1 {
		t.Errorf("expected voice example ID 1, got %d", veID)
	}

	c, _ := svc.GetByID(id)
	if len(c.VoiceExamples) != 1 {
		t.Fatalf("expected 1 voice example, got %d", len(c.VoiceExamples))
	}
	if c.VoiceExamples[0].BeforeText != "hello" {
		t.Errorf("expected BeforeText=hello, got %q", c.VoiceExamples[0].BeforeText)
	}
	if c.VoiceExamples[0].AfterText != "greetings, traveler" {
		t.Errorf("expected AfterText, got %q", c.VoiceExamples[0].AfterText)
	}
}

func TestRemoveVoiceExample(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	veID, _ := svc.AddVoiceExample(id, "hello", "greetings")

	err := svc.RemoveVoiceExample(veID)
	if err != nil {
		t.Fatalf("RemoveVoiceExample: %v", err)
	}

	c, _ := svc.GetByID(id)
	if len(c.VoiceExamples) != 0 {
		t.Errorf("expected 0 voice examples, got %d", len(c.VoiceExamples))
	}
}

func TestRemoveVoiceExample_NotFound(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	err := svc.RemoveVoiceExample(999)
	if err == nil {
		t.Fatal("expected error for non-existent voice example, got nil")
	}
}

func TestAddVoiceExample_InvalidCharacter(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	_, err := svc.AddVoiceExample(999, "hello", "greetings")
	if err == nil {
		t.Fatal("expected foreign key error, got nil")
	}
}

// ---------------------------------------------------------------------------
// GenerateVoiceExamples tests
// ---------------------------------------------------------------------------

func TestGenerateVoiceExamples_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: `[{"before": "hello", "after": "greetings, traveler"}, {"before": "bye", "after": "farewell"}, {"before": "help", "after": "I shall aid you"}]`,
				},
			}},
		})
	}))
	defer srv.Close()

	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llmClient

	examples, err := svc.GenerateVoiceExamples(Character{
		Name:      "Thalen",
		Race:      "Human",
		Class:     "Paladin",
		Backstory: "A holy knight of the Silver Hand",
	})
	if err != nil {
		t.Fatalf("GenerateVoiceExamples: %v", err)
	}
	if len(examples) != 3 {
		t.Fatalf("expected 3 examples, got %d", len(examples))
	}
	if examples[0].BeforeText != "hello" || examples[0].AfterText != "greetings, traveler" {
		t.Errorf("unexpected first example: %+v", examples[0])
	}
}

func TestGenerateVoiceExamples_ParsesMarkdownFences(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "```json\n[{\"before\": \"hello\", \"after\": \"greetings\"}, {\"before\": \"bye\", \"after\": \"farewell\"}, {\"before\": \"thanks\", \"after\": \"my gratitude\"}]\n```",
				},
			}},
		})
	}))
	defer srv.Close()

	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llmClient

	examples, err := svc.GenerateVoiceExamples(Character{
		Name:  "Thalen",
		Race:  "Human",
		Class: "Paladin",
	})
	if err != nil {
		t.Fatalf("GenerateVoiceExamples: %v", err)
	}
	if len(examples) != 3 {
		t.Fatalf("expected 3 examples, got %d", len(examples))
	}
}

func TestGenerateVoiceExamples_ParsesSurroundingText(t *testing.T) {
	// Response with text before and after the JSON array.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "Here are some examples:\n[{\"before\": \"hello\", \"after\": \"greetings\"}, {\"before\": \"bye\", \"after\": \"farewell\"}]\nHope these help!",
				},
			}},
		})
	}))
	defer srv.Close()

	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llmClient

	examples, err := svc.GenerateVoiceExamples(Character{Name: "Test", Race: "Human", Class: "Warrior"})
	if err != nil {
		t.Fatalf("GenerateVoiceExamples: %v", err)
	}
	if len(examples) != 2 {
		t.Fatalf("expected 2 examples, got %d", len(examples))
	}
}

func TestGenerateVoiceExamples_NoLLMClient(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	_, err := svc.GenerateVoiceExamples(Character{Name: "Test"})
	if err == nil {
		t.Fatal("expected error for nil LLM client, got nil")
	}
}

func TestGenerateVoiceExamples_EmptyResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "",
				},
			}},
		})
	}))
	defer srv.Close()

	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL: srv.URL,
		APIKey:  "test-key",
		Model:   "test-model",
	})

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llmClient

	_, err := svc.GenerateVoiceExamples(Character{Name: "Test"})
	if err == nil {
		t.Fatal("expected error for empty response, got nil")
	}
}

func TestGenerateVoiceExamples_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "not json at all",
				},
			}},
		})
	}))
	defer srv.Close()

	llmClient := llm.NewClient(llm.ClientConfig{
		BaseURL: srv.URL,
		APIKey:  "test-key",
		Model:   "test-model",
	})

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llmClient

	_, err := svc.GenerateVoiceExamples(Character{Name: "Test"})
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

// ---------------------------------------------------------------------------
// GetAll loads voice examples
// ---------------------------------------------------------------------------

func TestGetAll_LoadsVoiceExamples(t *testing.T) {
	svc, cleanup := newTestDB(t)
	defer cleanup()

	id1, _ := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	id2, _ := svc.Create(Character{Name: "Sylvanas", Race: "Undead", Class: "Hunter"})

	svc.AddVoiceExample(id1, "hello", "greetings")
	svc.AddVoiceExample(id1, "bye", "farewell")
	svc.AddVoiceExample(id2, "hello", "selama ashal'anore")

	chars, err := svc.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(chars) != 2 {
		t.Fatalf("expected 2 characters, got %d", len(chars))
	}
	if len(chars[0].VoiceExamples) != 2 {
		t.Errorf("Thalen: expected 2 voice examples, got %d", len(chars[0].VoiceExamples))
	}
	if len(chars[1].VoiceExamples) != 1 {
		t.Errorf("Sylvanas: expected 1 voice example, got %d", len(chars[1].VoiceExamples))
	}
}

// ---------------------------------------------------------------------------
// GenerateVoiceExamples prompt tests
// ---------------------------------------------------------------------------

// capturePrompts runs GenerateVoiceExamples against a fake LLM server and
// returns the combined system+user prompt text that was sent.
func capturePrompts(t *testing.T, char Character) string {
	t.Helper()
	var combined string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openai.ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		for _, m := range req.Messages {
			combined += m.Content + "\n"
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{Content: `[{"before": "hi", "after": "greetings"}]`},
			}},
		}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	svc, cleanup := newTestDB(t)
	defer cleanup()
	svc.llmClient = llm.NewClient(llm.ClientConfig{
		BaseURL: srv.URL, APIKey: "test-key", Model: "test-model", Temperature: 0.7, MaxTokens: 256,
	})

	if _, err := svc.GenerateVoiceExamples(char); err != nil {
		t.Fatalf("GenerateVoiceExamples: %v", err)
	}
	return combined
}

func TestGenerateVoiceExamples_PromptDefinesCasualBefore(t *testing.T) {
	prompt := capturePrompts(t, Character{Name: "Thalen", Race: "Human", Class: "Paladin"})

	for _, want := range []string{
		"out of character",
		"hey guys whats up",
		"Hail, friends! How fare thee this day?",
		"/em ",
		`"after" must also start with "/em "`,
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q\nprompt:\n%s", want, prompt)
		}
	}
}

func TestGenerateVoiceExamples_NotesLineOnlyWhenPresent(t *testing.T) {
	without := capturePrompts(t, Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
	if strings.Contains(without, "Notes:") {
		t.Errorf("expected no Notes: line for empty notes, got:\n%s", without)
	}

	with := capturePrompts(t, Character{Name: "Thalen", Race: "Human", Class: "Paladin", Notes: "speaks gruffly"})
	if !strings.Contains(with, "Notes: speaks gruffly") {
		t.Errorf("expected Notes line, got:\n%s", with)
	}
}
