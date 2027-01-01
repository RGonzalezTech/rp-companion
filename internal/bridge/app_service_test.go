package bridge_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RGonzalezTech/rp-companion/internal/bridge"
	"github.com/RGonzalezTech/rp-companion/internal/core/characters"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/core/db"
	"github.com/RGonzalezTech/rp-companion/internal/core/history"
	"github.com/RGonzalezTech/rp-companion/internal/core/llm"
	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
	"github.com/RGonzalezTech/rp-companion/internal/core/quickphrases"
)

// =========================================================================
// Mock implementations
// =========================================================================

type mockConfigStore struct {
	cfg config.AppConfig
}

func (m *mockConfigStore) GetConfig() config.AppConfig { return m.cfg }
func (m *mockConfigStore) UpdateConfig(fn func(cfg *config.AppConfig)) error {
	fn(&m.cfg)
	return nil
}

type mockLLMClient struct {
	translateFn func(ctx context.Context, systemPrompt, userMessage string) (string, error)
}

func (m *mockLLMClient) Translate(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	if m.translateFn != nil {
		return m.translateFn(ctx, systemPrompt, userMessage)
	}
	return userMessage, nil
}

type mockCharStore struct {
	chars      map[int64]characters.Character
	nextID     int64
	nextVEID   int64
	examplesBy map[int64][]characters.VoiceExample
	genErr     error
}

func newMockCharStore() *mockCharStore {
	return &mockCharStore{
		chars:      make(map[int64]characters.Character),
		nextID:     1,
		nextVEID:   1,
		examplesBy: make(map[int64][]characters.VoiceExample),
	}
}
func (m *mockCharStore) Create(c characters.Character) (int64, error) {
	c.ID = m.nextID
	m.nextID++
	m.chars[c.ID] = c
	return c.ID, nil
}
func (m *mockCharStore) GetAll() ([]characters.Character, error) {
	var result []characters.Character
	for _, c := range m.chars {
		c.VoiceExamples = m.examplesBy[c.ID]
		result = append(result, c)
	}
	return result, nil
}
func (m *mockCharStore) GetByID(id int64) (characters.Character, error) {
	c, ok := m.chars[id]
	if !ok {
		return characters.Character{}, errors.New("character not found")
	}
	c.VoiceExamples = m.examplesBy[id]
	return c, nil
}
func (m *mockCharStore) Update(c characters.Character) error {
	if _, ok := m.chars[c.ID]; !ok {
		return errors.New("character not found")
	}
	m.chars[c.ID] = c
	return nil
}
func (m *mockCharStore) Delete(id int64) error {
	delete(m.chars, id)
	delete(m.examplesBy, id)
	return nil
}
func (m *mockCharStore) AddVoiceExample(charID int64, before, after string) (int64, error) {
	id := m.nextVEID
	m.nextVEID++
	m.examplesBy[charID] = append(m.examplesBy[charID], characters.VoiceExample{ID: id, BeforeText: before, AfterText: after})
	return id, nil
}
func (m *mockCharStore) RemoveVoiceExample(id int64) error {
	for charID, examples := range m.examplesBy {
		for i, ve := range examples {
			if ve.ID == id {
				m.examplesBy[charID] = append(examples[:i], examples[i+1:]...)
				return nil
			}
		}
	}
	return errors.New("voice example not found")
}
func (m *mockCharStore) UpdateVoiceExample(id int64, before, after string) error {
	for charID, examples := range m.examplesBy {
		for i, ve := range examples {
			if ve.ID == id {
				m.examplesBy[charID][i].BeforeText = before
				m.examplesBy[charID][i].AfterText = after
				return nil
			}
		}
	}
	return errors.New("voice example not found")
}
func (m *mockCharStore) DeleteVoiceExamplesByCharacter(charID int64) error {
	delete(m.examplesBy, charID)
	return nil
}
func (m *mockCharStore) SetLLMClient(characters.LLMClient) {}
func (m *mockCharStore) GenerateVoiceExamples(char characters.Character) ([]characters.VoiceExample, error) {
	if m.genErr != nil {
		return nil, m.genErr
	}
	return []characters.VoiceExample{
		{ID: 0, BeforeText: "Hello", AfterText: "Hail, friend"},
		{ID: 0, BeforeText: "Goodbye", AfterText: "Farewell"},
	}, nil
}

type mockQPStore struct {
	phrases []quickphrases.QuickPhrase
	nextID  int64
}

func (m *mockQPStore) ListByCharacter(charID int64) ([]quickphrases.QuickPhrase, error) {
	var result []quickphrases.QuickPhrase
	for _, qp := range m.phrases {
		if qp.CharacterID == charID {
			result = append(result, qp)
		}
	}
	return result, nil
}
func (m *mockQPStore) Create(qp quickphrases.QuickPhrase) (int64, error) {
	if m.nextID == 0 {
		m.nextID = 1
	}
	qp.ID = m.nextID
	m.nextID++
	m.phrases = append(m.phrases, qp)
	return qp.ID, nil
}
func (m *mockQPStore) Update(qp quickphrases.QuickPhrase) error {
	for i, existing := range m.phrases {
		if existing.ID == qp.ID {
			m.phrases[i] = qp
			return nil
		}
	}
	return errors.New("quick phrase not found")
}
func (m *mockQPStore) Delete(id int64) error {
	for i, qp := range m.phrases {
		if qp.ID == id {
			m.phrases = append(m.phrases[:i], m.phrases[i+1:]...)
			return nil
		}
	}
	return errors.New("quick phrase not found")
}

type mockHistStore struct {
	entries []history.Translation
	nextID  int64
}

func (m *mockHistStore) Add(entry history.Translation) (int64, error) {
	entry.ID = m.nextID
	m.nextID++
	m.entries = append(m.entries, entry)
	return entry.ID, nil
}
func (m *mockHistStore) Recent(limit int) ([]history.Translation, error) {
	if limit > len(m.entries) {
		limit = len(m.entries)
	}
	return m.entries[len(m.entries)-limit:], nil
}
func (m *mockHistStore) ClearAll() error { m.entries = nil; return nil }

type mockClipboardManager struct {
	setTextCalls []string
	setTextErr   error
}

func (m *mockClipboardManager) SetText(text string) error {
	m.setTextCalls = append(m.setTextCalls, text)
	return m.setTextErr
}

func TestGetSettings_ReturnsDefaults(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{
			APIBaseURL: "https://api.example.com",
			AutoStart:  true,
			LogLevel:   "debug",
		},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if dto.APIBaseURL != "https://api.example.com" {
		t.Errorf("APIBaseURL: got %q", dto.APIBaseURL)
	}
	if !dto.AutoStart {
		t.Error("expected AutoStart=true")
	}
	if dto.LogLevel != "debug" {
		t.Errorf("LogLevel: got %q", dto.LogLevel)
	}
}

func TestGetSettings_MapsLLMFields(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{
			LLMProvider:    "openrouter",
			LLMBaseURL:     "https://openrouter.ai/api/v1",
			LLMModel:       "openai/gpt-4o-mini",
			LLMTemperature: 0.7,
			LLMMaxTokens:   256,
			Hotkey:         "Ctrl+Shift+T",
			AlwaysOnTop:    false,
		},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if dto.LLMProvider != "openrouter" {
		t.Errorf("LLMProvider: got %q", dto.LLMProvider)
	}
	if dto.LLMBaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("LLMBaseURL: got %q", dto.LLMBaseURL)
	}
	if dto.LLMModel != "openai/gpt-4o-mini" {
		t.Errorf("LLMModel: got %q", dto.LLMModel)
	}
	if dto.LLMTemperature != 0.7 {
		t.Errorf("LLMTemperature: got %f", dto.LLMTemperature)
	}
	if dto.LLMMaxTokens != 256 {
		t.Errorf("LLMMaxTokens: got %d", dto.LLMMaxTokens)
	}
	if dto.Hotkey != "Ctrl+Shift+T" {
		t.Errorf("Hotkey: got %q", dto.Hotkey)
	}
	if dto.AlwaysOnTop {
		t.Error("expected AlwaysOnTop=false")
	}
}

func TestUpdateSettings_AppliesChanges(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{APIBaseURL: "old", AutoStart: false, LogLevel: "info"},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	err := svc.UpdateSettings(bridge.SettingsDTO{
		APIBaseURL: "http://new-url.example.com",
		AutoStart:  true,
		LogLevel:   "warn",
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	cfg := store.GetConfig()
	if cfg.APIBaseURL != "http://new-url.example.com" {
		t.Errorf("APIBaseURL: got %q", cfg.APIBaseURL)
	}
	if !cfg.AutoStart {
		t.Error("expected AutoStart=true")
	}
	if cfg.LogLevel != "warn" {
		t.Errorf("LogLevel: got %q", cfg.LogLevel)
	}
}

func TestGetSettings_ExcludesLastModified(t *testing.T) {
	cfg := config.AppConfig{
		APIBaseURL:   "http://example.com",
		AutoStart:    true,
		LogLevel:     "debug",
		LastModified: time.Now(),
	}
	store := &mockConfigStore{cfg: cfg}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings() unexpected error: %v", err)
	}
	if store.cfg.LastModified.IsZero() {
		t.Error("core config should have LastModified set")
	}
	if dto.APIBaseURL != "http://example.com" {
		t.Errorf("APIBaseURL = %q, want %q", dto.APIBaseURL, "http://example.com")
	}
}

func TestUpdateSettings_InvalidLogLevel(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LogLevel: "invalid"})
	if err == nil {
		t.Error("expected error for invalid log level")
	}
}

func TestUpdateSettings_InvalidAPIURL(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{APIBaseURL: "not-a-url"})
	if err == nil {
		t.Error("expected error for invalid API base URL")
	}
}

func TestUpdateSettings_InvalidLLMBaseURL(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMBaseURL: "not-a-url"})
	if err == nil {
		t.Error("expected error for invalid LLM base URL")
	}
}

func TestUpdateSettings_InvalidLLMTemperature(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMTemperature: 3.0})
	if err == nil {
		t.Error("expected error for LLM temperature > 2.0")
	}
}

func TestUpdateSettings_InvalidLLMMaxTokens(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{LLMMaxTokens: -1})
	if err == nil {
		t.Error("expected error for LLM max tokens = -1")
	}
}

func TestUpdateSettings_ValidInput(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	err := svc.UpdateSettings(bridge.SettingsDTO{
		LogLevel:       "debug",
		APIBaseURL:     "http://localhost:8080",
		LLMBaseURL:     "https://openrouter.ai/api/v1",
		LLMTemperature: 0.7,
		LLMMaxTokens:   256,
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdateSettings_AppliesLLMFields(t *testing.T) {
	store := &mockConfigStore{}
	svc := bridge.NewAppServiceWithConfig(store)

	err := svc.UpdateSettings(bridge.SettingsDTO{
		LLMProvider:    "openai",
		LLMBaseURL:     "https://api.openai.com/v1",
		LLMModel:       "gpt-4o",
		LLMTemperature: 1.0,
		LLMMaxTokens:   512,
		Hotkey:         "Ctrl+Shift+R",
		AlwaysOnTop:    true,
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	cfg := store.GetConfig()
	if cfg.LLMProvider != "openai" {
		t.Errorf("LLMProvider: got %q", cfg.LLMProvider)
	}
	if cfg.LLMBaseURL != "https://api.openai.com/v1" {
		t.Errorf("LLMBaseURL: got %q", cfg.LLMBaseURL)
	}
	if cfg.LLMModel != "gpt-4o" {
		t.Errorf("LLMModel: got %q", cfg.LLMModel)
	}
	if cfg.LLMTemperature != 1.0 {
		t.Errorf("LLMTemperature: got %f", cfg.LLMTemperature)
	}
	if cfg.LLMMaxTokens != 512 {
		t.Errorf("LLMMaxTokens: got %d", cfg.LLMMaxTokens)
	}
	if cfg.Hotkey != "Ctrl+Shift+R" {
		t.Errorf("Hotkey: got %q", cfg.Hotkey)
	}
	if !cfg.AlwaysOnTop {
		t.Error("expected AlwaysOnTop=true")
	}
}

// =========================================================================
// Character CRUD tests
// =========================================================================

func TestCreateAndGetCharacters(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	created, err := svc.CreateCharacter(bridge.CharacterDTO{
		Name:  "Thrall",
		Race:  "Orc",
		Class: "Shaman",
	})
	if err != nil {
		t.Fatalf("CreateCharacter: %v", err)
	}
	if created.ID != 1 {
		t.Errorf("expected ID=1, got %d", created.ID)
	}

	chars, err := svc.GetCharacters()
	if err != nil {
		t.Fatalf("GetCharacters: %v", err)
	}
	if len(chars) != 1 {
		t.Fatalf("expected 1 character, got %d", len(chars))
	}
	if chars[0].Name != "Thrall" {
		t.Errorf("expected 'Thrall', got %q", chars[0].Name)
	}
}

func TestUpdateCharacter(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	created, _ := svc.CreateCharacter(bridge.CharacterDTO{Name: "Original"})

	err := svc.UpdateCharacter(bridge.CharacterDTO{
		ID:    created.ID,
		Name:  "Updated",
		Class: "Warrior",
	})
	if err != nil {
		t.Fatalf("UpdateCharacter: %v", err)
	}

	chars, _ := svc.GetCharacters()
	if chars[0].Name != "Updated" {
		t.Errorf("expected 'Updated', got %q", chars[0].Name)
	}
	if chars[0].Class != "Warrior" {
		t.Errorf("expected 'Warrior', got %q", chars[0].Class)
	}
}

func TestDeleteCharacter(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	created, _ := svc.CreateCharacter(bridge.CharacterDTO{Name: "ToDelete"})

	err := svc.DeleteCharacter(created.ID)
	if err != nil {
		t.Fatalf("DeleteCharacter: %v", err)
	}

	chars, _ := svc.GetCharacters()
	if len(chars) != 0 {
		t.Errorf("expected 0 characters after delete, got %d", len(chars))
	}
}

func TestCharacterDTOMapping_IncludesVoiceExamples(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	created, _ := svc.CreateCharacter(bridge.CharacterDTO{
		Name:      "Jaina",
		Race:      "Human",
		Class:     "Mage",
		Backstory: "Daughter of the sea",
		Notes:     "Powerful archmage",
	})

	_, _ = charStore.AddVoiceExample(created.ID, "Hi", "Greetings")
	_, _ = charStore.AddVoiceExample(created.ID, "Bye", "Farewell")

	chars, err := svc.GetCharacters()
	if err != nil {
		t.Fatalf("GetCharacters: %v", err)
	}
	if len(chars) != 1 {
		t.Fatalf("expected 1 character, got %d", len(chars))
	}
	c := chars[0]
	if c.Name != "Jaina" {
		t.Errorf("name: got %q", c.Name)
	}
	if c.Race != "Human" {
		t.Errorf("race: got %q", c.Race)
	}
	if c.Class != "Mage" {
		t.Errorf("class: got %q", c.Class)
	}
	if c.Backstory != "Daughter of the sea" {
		t.Errorf("backstory: got %q", c.Backstory)
	}
	if c.Notes != "Powerful archmage" {
		t.Errorf("notes: got %q", c.Notes)
	}
	if len(c.VoiceExamples) != 2 {
		t.Fatalf("expected 2 voice examples, got %d", len(c.VoiceExamples))
	}
	if c.VoiceExamples[0].BeforeText != "Hi" {
		t.Errorf("voice example 0 before: got %q", c.VoiceExamples[0].BeforeText)
	}
	if c.VoiceExamples[0].AfterText != "Greetings" {
		t.Errorf("voice example 0 after: got %q", c.VoiceExamples[0].AfterText)
	}
}

// =========================================================================
// Translate tests
// =========================================================================

func setupTranslateSvc() (*bridge.AppService, *mockLLMClient, *mockCharStore, *mockHistStore, *mockClipboardManager) {
	cfg := &mockConfigStore{cfg: config.AppConfig{LLMModel: "test-model", LLMTemperature: 0.5, LLMMaxTokens: 100}}
	charStore := newMockCharStore()
	histStore := &mockHistStore{}
	clipMgr := &mockClipboardManager{}

	charStore.Create(characters.Character{
		Name:      "Thrall",
		Race:      "Orc",
		Class:     "Shaman",
		Backstory: "Warchief of the Horde",
		Notes:     "Speaks with wisdom",
	})
	charStore.AddVoiceExample(1, "Hello", "Lok'tar ogar")
	charStore.AddVoiceExample(1, "Goodbye", "May the spirits guide you")

	llm := &mockLLMClient{}
	svc := bridge.NewAppService(cfg, llm, charStore, nil, histStore, clipMgr)
	return svc, llm, charStore, histStore, clipMgr
}

func TestTranslate_NormalMessage(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "Lok'tar, my friend. " + userMessage, nil
	}

	result, err := svc.Translate(1, "Hello there")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result.IsEmote {
		t.Error("expected IsEmote=false for normal message")
	}
	if !strings.Contains(result.TranslatedText, "Lok'tar") {
		t.Errorf("expected Lok'tar in translated text, got %q", result.TranslatedText)
	}
}

func TestTranslate_EmoteMode(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	var capturedPrompt string
	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		capturedPrompt = systemPrompt
		return "ears perk up, listening intently", nil
	}

	result, err := svc.Translate(1, "/em leans in to listen")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if !result.IsEmote {
		t.Error("expected IsEmote=true for emote message")
	}
	if !strings.Contains(capturedPrompt, "EMOTE MODE") {
		t.Error("expected emote instruction in system prompt")
	}
	if !strings.HasPrefix(result.TranslatedText, "/em ") {
		t.Errorf("expected /em prefix on result, got %q", result.TranslatedText)
	}
}

func TestTranslate_EmoteShortPrefix(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		if !strings.HasPrefix(strings.ToLower(userMessage), "sits") {
			t.Errorf("expected stripped user message, got %q", userMessage)
		}
		return "sits down quietly", nil
	}

	result, err := svc.Translate(1, "/e sits down")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if !result.IsEmote {
		t.Error("expected IsEmote=true for /e message")
	}
}

func TestTranslate_EmoteMePrefix(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "happily nods", nil
	}

	result, err := svc.Translate(1, "/me nods")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if !result.IsEmote {
		t.Error("expected IsEmote=true for /me message")
	}
}

func TestTranslate_SavesToHistory(t *testing.T) {
	svc, llm, _, histStore, _ := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "translated text here", nil
	}

	_, err := svc.Translate(1, "Hello world")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}

	entries, _ := histStore.Recent(10)
	if len(entries) != 1 {
		t.Fatalf("expected 1 history entry, got %d", len(entries))
	}
	if entries[0].OriginalText != "Hello world" {
		t.Errorf("original: got %q", entries[0].OriginalText)
	}
	if entries[0].TranslatedText != "translated text here" {
		t.Errorf("translated: got %q", entries[0].TranslatedText)
	}
	if entries[0].CharacterID == nil || *entries[0].CharacterID != 1 {
		t.Error("expected character_id=1 in history")
	}
}

func TestTranslate_SystemPromptContainsIdentity(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	var capturedPrompt string
	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		capturedPrompt = systemPrompt
		return "ok", nil
	}

	_, _ = svc.Translate(1, "anything")

	required := []string{
		"Thrall, a Orc Shaman",
		"Warchief of the Horde",
		"Speaks with wisdom",
		"follow these behavioral rules",
		"Lok'tar ogar",
		"May the spirits guide you",
		"pass through unchanged",
		"Rewrite messages into your voice",
		"do NOT reply or answer them",
		"When the notes above specify",
	}
	for _, phrase := range required {
		if !strings.Contains(capturedPrompt, phrase) {
			t.Errorf("system prompt missing %q", phrase)
		}
	}
}

func TestTranslate_CharacterNotFound(t *testing.T) {
	svc, _, _, _, _ := setupTranslateSvc()

	_, err := svc.Translate(999, "Hello")
	if err == nil {
		t.Error("expected error for non-existent character")
	}
}

func TestTranslate_LLMError(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "", errors.New("API down")
	}

	_, err := svc.Translate(1, "Hello")
	if err == nil {
		t.Error("expected error from LLM failure")
	}
}

func TestTranslate_NoLLMClient(t *testing.T) {
	charStore := newMockCharStore()
	charStore.Create(characters.Character{Name: "Test"})
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	_, err := svc.Translate(1, "Hello")
	if err == nil {
		t.Error("expected error when LLM client not wired")
	}
}

func TestTranslate_CopiesToClipboard(t *testing.T) {
	svc, llm, _, _, clipMgr := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "Lok'tar ogar!", nil
	}

	_, err := svc.Translate(1, "For the Horde!")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}

	if len(clipMgr.setTextCalls) != 1 {
		t.Fatalf("expected 1 clipboard call, got %d", len(clipMgr.setTextCalls))
	}
	if clipMgr.setTextCalls[0] != "Lok'tar ogar!" {
		t.Errorf("clipboard text: got %q, want %q", clipMgr.setTextCalls[0], "Lok'tar ogar!")
	}
}

func TestTranslate_ClipboardErrorDoesNotFailTranslation(t *testing.T) {
	svc, llm, _, _, clipMgr := setupTranslateSvc()
	clipMgr.setTextErr = errors.New("clipboard unavailable")

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "translated", nil
	}

	result, err := svc.Translate(1, "hello")
	if err != nil {
		t.Fatalf("Translate should not fail on clipboard error: %v", err)
	}
	if result.TranslatedText != "translated" {
		t.Errorf("translated text: got %q", result.TranslatedText)
	}
}

func TestTranslate_ClipboardCopiesEmoteWithPrefix(t *testing.T) {
	svc, llm, _, _, clipMgr := setupTranslateSvc()

	llm.translateFn = func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
		return "nods solemnly", nil
	}

	_, err := svc.Translate(1, "/em nods")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}

	expected := "/em nods solemnly"
	if clipMgr.setTextCalls[0] != expected {
		t.Errorf("clipboard text: got %q, want %q", clipMgr.setTextCalls[0], expected)
	}
}

func TestTranslate_NilClipboardManager(t *testing.T) {
	// Construct without clipboard manager (nil) and verify Translate
	// doesn't panic or error — the nil guard must work.
	cfg := &mockConfigStore{cfg: config.AppConfig{LLMModel: "m", LLMTemperature: 0.5, LLMMaxTokens: 64}}
	charStore := newMockCharStore()
	charStore.Create(characters.Character{Name: "Test"})
	llm := &mockLLMClient{
		translateFn: func(ctx context.Context, systemPrompt, userMessage string) (string, error) {
			return "ok", nil
		},
	}
	svc := bridge.NewAppService(cfg, llm, charStore, nil, nil, nil)

	result, err := svc.Translate(1, "hello")
	if err != nil {
		t.Fatalf("Translate with nil clipboard: %v", err)
	}
	if result.TranslatedText != "ok" {
		t.Errorf("translated text: got %q", result.TranslatedText)
	}
}

// =========================================================================
// Voice Example tests
// =========================================================================

func TestAddAndRemoveVoiceExample(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	created, _ := svc.CreateCharacter(bridge.CharacterDTO{Name: "Test"})

	ve, err := svc.AddVoiceExample(created.ID, "Before", "After")
	if err != nil {
		t.Fatalf("AddVoiceExample: %v", err)
	}
	if ve.BeforeText != "Before" || ve.AfterText != "After" {
		t.Errorf("unexpected voice example: %+v", ve)
	}

	err = svc.RemoveVoiceExample(ve.ID)
	if err != nil {
		t.Fatalf("RemoveVoiceExample: %v", err)
	}
}

func TestGenerateVoiceExamples(t *testing.T) {
	charStore := newMockCharStore()
	svc := bridge.NewAppService(nil, nil, charStore, nil, nil, nil)

	_, _ = svc.CreateCharacter(bridge.CharacterDTO{Name: "Test"})

	result, err := svc.GenerateVoiceExamples(1)
	if err != nil {
		t.Fatalf("GenerateVoiceExamples: %v", err)
	}
	if len(result.Examples) != 2 {
		t.Errorf("expected 2 examples, got %d", len(result.Examples))
	}
	if result.Examples[0].BeforeText != "Hello" {
		t.Errorf("unexpected example: %+v", result.Examples[0])
	}
}

// =========================================================================
// Quick Phrase tests
// =========================================================================

func TestQuickPhraseCRUD(t *testing.T) {
	qpStore := &mockQPStore{}
	svc := bridge.NewAppService(nil, nil, nil, qpStore, nil, nil)

	created, err := svc.CreateQuickPhrase(bridge.QuickPhraseDTO{
		CharacterID: 1,
		Label:       "Greeting",
		Phrase:      "Hello there!",
		SortOrder:   0,
	})
	if err != nil {
		t.Fatalf("CreateQuickPhrase: %v", err)
	}
	if created.ID != 1 {
		t.Errorf("expected ID=1, got %d", created.ID)
	}

	phrases, err := svc.GetQuickPhrases(1)
	if err != nil {
		t.Fatalf("GetQuickPhrases: %v", err)
	}
	if len(phrases) != 1 {
		t.Fatalf("expected 1 phrase, got %d", len(phrases))
	}
	if phrases[0].Label != "Greeting" {
		t.Errorf("label: got %q", phrases[0].Label)
	}
	if phrases[0].Phrase != "Hello there!" {
		t.Errorf("phrase: got %q", phrases[0].Phrase)
	}

	err = svc.UpdateQuickPhrase(bridge.QuickPhraseDTO{
		ID:          created.ID,
		CharacterID: 1,
		Label:       "Updated Greeting",
		Phrase:      "Hail!",
		SortOrder:   1,
	})
	if err != nil {
		t.Fatalf("UpdateQuickPhrase: %v", err)
	}

	phrases, _ = svc.GetQuickPhrases(1)
	if phrases[0].Label != "Updated Greeting" {
		t.Errorf("label after update: got %q", phrases[0].Label)
	}
	if phrases[0].SortOrder != 1 {
		t.Errorf("sortOrder after update: got %d", phrases[0].SortOrder)
	}

	err = svc.DeleteQuickPhrase(created.ID)
	if err != nil {
		t.Fatalf("DeleteQuickPhrase: %v", err)
	}

	phrases, _ = svc.GetQuickPhrases(1)
	if len(phrases) != 0 {
		t.Errorf("expected 0 phrases after delete, got %d", len(phrases))
	}
}

func TestQuickPhrases_FilterByCharacter(t *testing.T) {
	qpStore := &mockQPStore{}
	svc := bridge.NewAppService(nil, nil, nil, qpStore, nil, nil)

	svc.CreateQuickPhrase(bridge.QuickPhraseDTO{CharacterID: 1, Label: "A"})
	svc.CreateQuickPhrase(bridge.QuickPhraseDTO{CharacterID: 2, Label: "B"})

	phrases, _ := svc.GetQuickPhrases(1)
	if len(phrases) != 1 {
		t.Errorf("expected 1 phrase for char 1, got %d", len(phrases))
	}
	if phrases[0].Label != "A" {
		t.Errorf("got %q for char 1", phrases[0].Label)
	}
}

// =========================================================================
// History tests
// =========================================================================

func TestHistory(t *testing.T) {
	histStore := &mockHistStore{}
	svc := bridge.NewAppService(nil, nil, nil, nil, histStore, nil)

	cid := int64(1)
	histStore.Add(history.Translation{
		CharacterID:    &cid,
		CharacterName:  "Thrall",
		OriginalText:   "Hello",
		TranslatedText: "Lok'tar",
		CreatedAt:      time.Now(),
	})

	entries, err := svc.GetHistory()
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].CharacterName != "Thrall" {
		t.Errorf("characterName: got %q", entries[0].CharacterName)
	}
	if entries[0].OriginalText != "Hello" {
		t.Errorf("originalText: got %q", entries[0].OriginalText)
	}
	if entries[0].TranslatedText != "Lok'tar" {
		t.Errorf("translatedText: got %q", entries[0].TranslatedText)
	}
	if entries[0].CreatedAt == "" {
		t.Error("createdAt should not be empty")
	}

	err = svc.ClearHistory()
	if err != nil {
		t.Fatalf("ClearHistory: %v", err)
	}

	entries, _ = svc.GetHistory()
	if len(entries) != 0 {
		t.Errorf("expected 0 entries after clear, got %d", len(entries))
	}
}

// =========================================================================
// Constructor tests
// =========================================================================

func TestNewAppService_FullWiring(t *testing.T) {
	cfg := &mockConfigStore{}
	llm := &mockLLMClient{}
	charStore := newMockCharStore()
	qpStore := &mockQPStore{}
	histStore := &mockHistStore{}

	svc := bridge.NewAppService(cfg, llm, charStore, qpStore, histStore, nil)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if dto.LogLevel != "" {
		t.Logf("default log level: %q", dto.LogLevel)
	}

	_, err = svc.CreateCharacter(bridge.CharacterDTO{Name: "Test"})
	if err != nil {
		t.Fatalf("CreateCharacter: %v", err)
	}
}

func TestNewAppServiceWithConfig_Deprecated(t *testing.T) {
	store := &mockConfigStore{
		cfg: config.AppConfig{LogLevel: "warn"},
	}
	svc := bridge.NewAppServiceWithConfig(store)

	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if dto.LogLevel != "warn" {
		t.Errorf("expected warn, got %q", dto.LogLevel)
	}

	_, err = svc.GetCharacters()
	if err == nil {
		t.Error("expected error when char store not wired")
	}

	_, err = svc.GetQuickPhrases(1)
	if err == nil {
		t.Error("expected error when qp store not wired")
	}

	_, err = svc.GetHistory()
	if err == nil {
		t.Error("expected error when history store not wired")
	}
}

func TestNewAppService_NilServicesReturnErrors(t *testing.T) {
	svc := bridge.NewAppService(nil, nil, nil, nil, nil, nil)

	_, err := svc.GetCharacters()
	if err == nil {
		t.Error("expected error for nil char store")
	}
	_, err = svc.GetQuickPhrases(1)
	if err == nil {
		t.Error("expected error for nil qp store")
	}
	_, err = svc.GetHistory()
	if err == nil {
		t.Error("expected error for nil hist store")
	}
	_, err = svc.Translate(1, "test")
	if err == nil {
		t.Error("expected error for nil llm client")
	}
}

// =========================================================================
// LLM client rebuild test
// =========================================================================

func TestUpdateSettings_RebuildsLLMClient(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{
		LLMModel:       "old-model",
		LLMBaseURL:     "https://old.example.com",
		LLMTemperature: 0.5,
		LLMMaxTokens:   100,
	}}
	charStore := newMockCharStore()
	charStore.Create(characters.Character{Name: "Test"})

	var builtCfg llm.ClientConfig
	svc := bridge.NewAppService(store, nil, charStore, nil, nil, nil)
	svc.SetLLMClientFactory(func(cfg llm.ClientConfig) bridge.LLMClient {
		builtCfg = cfg
		return &mockLLMClient{
			translateFn: func(ctx context.Context, sys, msg string) (string, error) {
				return msg, nil
			},
		}
	})

	err := svc.UpdateSettings(bridge.SettingsDTO{
		LLMModel:       "new-model",
		LLMBaseURL:     "https://new.example.com",
		LLMTemperature: 0.8,
		LLMMaxTokens:   200,
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if builtCfg.Model != "new-model" {
		t.Errorf("Model: got %q, want 'new-model'", builtCfg.Model)
	}
	if builtCfg.BaseURL != "https://new.example.com" {
		t.Errorf("BaseURL: got %q, want 'https://new.example.com'", builtCfg.BaseURL)
	}
	if builtCfg.Temperature != 0.8 {
		t.Errorf("Temperature: got %f, want 0.8", builtCfg.Temperature)
	}
	if builtCfg.MaxTokens != 200 {
		t.Errorf("MaxTokens: got %d, want 200", builtCfg.MaxTokens)
	}

	// Verify Translate uses the rebuilt client
	result, err := svc.Translate(1, "hello")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result.TranslatedText != "hello" {
		t.Errorf("TranslatedText: got %q", result.TranslatedText)
	}
}

// A key saved in Settings must reach voice example generation without a
// restart, so this uses the real character service and LLM client.
func TestUpdateSettings_GenerateVoiceExamplesUsesRebuiltClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer new-key" {
			t.Errorf("Authorization: got %q, want %q", got, "Bearer new-key")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"content":"[{\"before\":\"hi\",\"after\":\"hail\"}]"}}]}`)
	}))
	defer srv.Close()

	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	keyless := llm.NewClient(llm.ClientConfig{BaseURL: "https://openrouter.ai/api/v1"})
	svc := bridge.NewAppService(&mockConfigStore{}, keyless, characters.NewService(database, keyless), nil, nil, nil)
	svc.SetLLMClientFactory(func(cfg llm.ClientConfig) bridge.LLMClient { return llm.NewClient(cfg) })

	generate := func() error {
		_, err := svc.GenerateVoiceExamplesFromProfile("Thalen", "Human", "Paladin", "", "")
		return err
	}
	if err := generate(); !errors.Is(err, llm.ErrAPIKeyRequired) {
		t.Fatalf("before saving a key: got %v, want ErrAPIKeyRequired", err)
	}

	// Generate while saving, so -race covers the client swap.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := generate(); err != nil && !errors.Is(err, llm.ErrAPIKeyRequired) {
			t.Errorf("generate during save: %v", err)
		}
	}()
	err = svc.UpdateSettings(bridge.SettingsDTO{LLMBaseURL: srv.URL, LLMAPIKey: "new-key"})
	wg.Wait()
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	if err := generate(); err != nil {
		t.Fatalf("after saving a key: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Live hotkey rebinding
// ---------------------------------------------------------------------------

// fakeHotkeyBinder records Bind calls and, like platform.HotkeyBinder,
// tracks the active combo: a successful Bind makes it current.
type fakeHotkeyBinder struct {
	calls   []string
	err     error
	current string
}

func (f *fakeHotkeyBinder) Bind(combo string) error {
	f.calls = append(f.calls, combo)
	if f.err != nil {
		return f.err
	}
	f.current = combo
	return nil
}

func (f *fakeHotkeyBinder) Current() string { return f.current }

// failingConfigStore wraps mockConfigStore and fails UpdateConfig without
// mutating the config.
type failingConfigStore struct {
	mockConfigStore
	err error
}

func (f *failingConfigStore) UpdateConfig(fn func(cfg *config.AppConfig)) error {
	return f.err
}

// fakeWindowPinner records SetAlwaysOnTop calls.
type fakeWindowPinner struct {
	calls []bool
	err   error
}

func (f *fakeWindowPinner) SetAlwaysOnTop(enabled bool) error {
	f.calls = append(f.calls, enabled)
	return f.err
}

func boolsEqual(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSetAlwaysOnTop_AppliesThenPersists(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{}}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.SetAlwaysOnTop(true); err != nil {
		t.Fatalf("SetAlwaysOnTop: %v", err)
	}
	if !boolsEqual(pinner.calls, []bool{true}) {
		t.Errorf("pinner calls: got %v, want [true]", pinner.calls)
	}
	if !store.GetConfig().AlwaysOnTop {
		t.Error("AlwaysOnTop not persisted")
	}
}

func TestSetAlwaysOnTop_PinnerFails_DoesNotPersist(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{}}
	svc := bridge.NewAppServiceWithConfig(store)
	pinErr := errors.New("pin failed")
	svc.SetWindowPinner(&fakeWindowPinner{err: pinErr})

	if err := svc.SetAlwaysOnTop(true); !errors.Is(err, pinErr) {
		t.Fatalf("expected pin error, got %v", err)
	}
	if store.GetConfig().AlwaysOnTop {
		t.Error("AlwaysOnTop persisted despite pinner failure")
	}
}

func TestSetAlwaysOnTop_PersistFails_RevertsPinner(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.SetAlwaysOnTop(true); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if !boolsEqual(pinner.calls, []bool{true, false}) {
		t.Errorf("pinner calls: got %v, want [true false]", pinner.calls)
	}
}

// Rollback restores the previous config value, not the negation of the request:
// with config already true and a stale caller passing true, the window must
// end up pinned.
func TestSetAlwaysOnTop_PersistFails_RollsBackToPreviousValue(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{AlwaysOnTop: true}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.SetAlwaysOnTop(true); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if !boolsEqual(pinner.calls, []bool{true, true}) {
		t.Errorf("pinner calls: got %v, want [true true]", pinner.calls)
	}
}

func TestSetAlwaysOnTop_NoPinner_PersistsOnly(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{}}
	svc := bridge.NewAppServiceWithConfig(store)

	if err := svc.SetAlwaysOnTop(true); err != nil {
		t.Fatalf("SetAlwaysOnTop: %v", err)
	}
	if !store.GetConfig().AlwaysOnTop {
		t.Error("AlwaysOnTop not persisted")
	}
}

func TestSetAlwaysOnTop_NoConfigStore_Errors(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(nil)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.SetAlwaysOnTop(true); err == nil {
		t.Fatal("expected error with no config store")
	}
	if len(pinner.calls) != 0 {
		t.Errorf("pinner should not be called, got %v", pinner.calls)
	}
}

func TestUpdateSettings_AlwaysOnTopChanged_AppliesLive(t *testing.T) {
	for _, from := range []bool{false, true} {
		to := !from
		store := &mockConfigStore{cfg: config.AppConfig{AlwaysOnTop: from}}
		svc := bridge.NewAppServiceWithConfig(store)
		pinner := &fakeWindowPinner{}
		svc.SetWindowPinner(pinner)

		if err := svc.UpdateSettings(bridge.SettingsDTO{AlwaysOnTop: to}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
		if !boolsEqual(pinner.calls, []bool{to}) {
			t.Errorf("%v->%v pinner calls: got %v, want [%v]", from, to, pinner.calls, to)
		}
		if store.GetConfig().AlwaysOnTop != to {
			t.Errorf("%v->%v not persisted", from, to)
		}
	}
}

func TestUpdateSettings_AlwaysOnTopUnchanged_DoesNotCallPinner(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{AlwaysOnTop: true}}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.UpdateSettings(bridge.SettingsDTO{AlwaysOnTop: true, LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(pinner.calls) != 0 {
		t.Errorf("expected no pinner calls, got %v", pinner.calls)
	}
}

func TestUpdateSettings_PinnerFails_AbortsSave(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	pinErr := errors.New("pin failed")
	svc.SetWindowPinner(&fakeWindowPinner{err: pinErr})

	err := svc.UpdateSettings(bridge.SettingsDTO{AlwaysOnTop: true, LogLevel: "warn"})
	if !errors.Is(err, pinErr) {
		t.Fatalf("expected pin error, got %v", err)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "always-on-top") {
		t.Errorf("error should name always-on-top, got %q", err)
	}
	cfg := store.GetConfig()
	if cfg.LogLevel != "info" || cfg.AlwaysOnTop {
		t.Errorf("config changed despite pinner failure: %+v", cfg)
	}
}

func TestUpdateSettings_PinnerFails_RollsBackHotkey(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Ctrl+Shift+T"}
	svc.SetHotkeyBinder(binder)
	svc.SetWindowPinner(&fakeWindowPinner{err: errors.New("pin failed")})

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5", AlwaysOnTop: true}); err == nil {
		t.Fatal("expected error")
	}
	if binder.Current() != "Ctrl+Shift+T" {
		t.Errorf("hotkey not rolled back: %q (calls %v)", binder.Current(), binder.calls)
	}
	if want := []string{"Alt+F5", "Ctrl+Shift+T"}; !stringsEqual(binder.calls, want) {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
}

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Starting pinned and asking to unpin: a persist failure must put the window
// back to pinned.
func TestUpdateSettings_PersistFails_RevertsPinnerFromTrue(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{AlwaysOnTop: true}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.UpdateSettings(bridge.SettingsDTO{AlwaysOnTop: false}); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if !boolsEqual(pinner.calls, []bool{false, true}) {
		t.Errorf("pinner calls: got %v, want [false true]", pinner.calls)
	}
}

// A hotkey change and a pin change together: when persisting fails both are
// undone.
func TestUpdateSettings_PersistFails_RevertsHotkeyAndPinner(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Ctrl+Shift+T"}
	pinner := &fakeWindowPinner{}
	svc.SetHotkeyBinder(binder)
	svc.SetWindowPinner(pinner)

	err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5", AlwaysOnTop: true})
	if !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if want := []string{"Alt+F5", "Ctrl+Shift+T"}; !stringsEqual(binder.calls, want) {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
	if !boolsEqual(pinner.calls, []bool{true, false}) {
		t.Errorf("pinner calls: got %v, want [true false]", pinner.calls)
	}
}

// blockingPinner parks every SetAlwaysOnTop call until release delivers a
// token, announcing each entry on entered.
type blockingPinner struct {
	entered chan bool
	release chan struct{}
}

func (b *blockingPinner) SetAlwaysOnTop(enabled bool) error {
	b.entered <- enabled
	<-b.release
	return nil
}

// Pin operations are serialized: while one is mid-flight, a second must wait
// for it to finish instead of interleaving its apply/persist/rollback.
func TestSetAlwaysOnTop_SerializesConcurrentCalls(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{}}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &blockingPinner{entered: make(chan bool), release: make(chan struct{})}
	svc.SetWindowPinner(pinner)

	firstDone := make(chan error, 1)
	go func() { firstDone <- svc.SetAlwaysOnTop(true) }()
	if got := <-pinner.entered; !got {
		t.Fatalf("first call entered with %v, want true", got)
	}

	secondDone := make(chan error, 1)
	go func() { secondDone <- svc.SetAlwaysOnTop(false) }()

	// The second call must not reach the pinner while the first is parked.
	// (Bounded wait for a negative: an unserialized second call enters at once.)
	select {
	case <-pinner.entered:
		t.Fatal("second SetAlwaysOnTop entered the pinner while the first was in flight")
	case <-time.After(100 * time.Millisecond):
	}

	pinner.release <- struct{}{}
	if err := <-firstDone; err != nil {
		t.Fatalf("first call: %v", err)
	}
	if got := <-pinner.entered; got {
		t.Fatalf("second call entered with %v, want false", got)
	}
	pinner.release <- struct{}{}
	if err := <-secondDone; err != nil {
		t.Fatalf("second call: %v", err)
	}
	if store.GetConfig().AlwaysOnTop {
		t.Error("final config should be unpinned after the second call")
	}
}

func TestUpdateSettings_PersistFails_RevertsPinner(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	pinner := &fakeWindowPinner{}
	svc.SetWindowPinner(pinner)

	if err := svc.UpdateSettings(bridge.SettingsDTO{AlwaysOnTop: true}); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if !boolsEqual(pinner.calls, []bool{true, false}) {
		t.Errorf("pinner calls: got %v, want [true false]", pinner.calls)
	}
}

func TestUpdateSettings_HotkeyChange_BindsNewHotkey(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 1 || binder.calls[0] != "Alt+F5" {
		t.Errorf("Bind calls: got %v, want [Alt+F5]", binder.calls)
	}
	if got := store.GetConfig().Hotkey; got != "Alt+F5" {
		t.Errorf("Hotkey persisted: got %q", got)
	}
}

func TestUpdateSettings_HotkeyUnchanged_DoesNotBind(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Ctrl+Shift+T"}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Ctrl+Shift+T", LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 0 {
		t.Errorf("expected no Bind calls, got %v", binder.calls)
	}
}

func TestUpdateSettings_BindFailure_ReturnsErrorAndDoesNotPersist(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	bindErr := errors.New("hotkey in use")
	svc.SetHotkeyBinder(&fakeHotkeyBinder{err: bindErr})

	err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5", LogLevel: "warn"})
	if !errors.Is(err, bindErr) {
		t.Fatalf("expected bind error, got %v", err)
	}
	got, gerr := svc.GetSettings()
	if gerr != nil {
		t.Fatalf("GetSettings: %v", gerr)
	}
	if got.Hotkey != "Ctrl+Shift+T" {
		t.Errorf("Hotkey changed despite bind failure: %q", got.Hotkey)
	}
	if got.LogLevel != "info" {
		t.Errorf("LogLevel changed despite bind failure: %q", got.LogLevel)
	}
}

func TestUpdateSettings_PersistFailure_RollsBackBinding(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{
		mockConfigStore: mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}},
		err:             persistErr,
	}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Ctrl+Shift+T"}
	svc.SetHotkeyBinder(binder)

	err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5"})
	if !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	want := []string{"Alt+F5", "Ctrl+Shift+T"}
	if len(binder.calls) != 2 || binder.calls[0] != want[0] || binder.calls[1] != want[1] {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
}

// A hotkey that failed to register at startup (binder holds nothing) must be
// retried when the user saves the same value again.
func TestUpdateSettings_SameHotkeyNotBound_RetriesBind(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Ctrl+Shift+T"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 1 || binder.calls[0] != "Ctrl+Shift+T" {
		t.Errorf("Bind calls: got %v, want [Ctrl+Shift+T]", binder.calls)
	}
}

// Rollback after a persist failure restores what the binder actually held,
// not the stored config value (which may be stale or empty).
func TestUpdateSettings_PersistFailure_RollsBackToBinderCurrent(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{
		mockConfigStore: mockConfigStore{cfg: config.AppConfig{Hotkey: ""}},
		err:             persistErr,
	}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Ctrl+Shift+T"}
	svc.SetHotkeyBinder(binder)

	err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5"})
	if !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	want := []string{"Alt+F5", "Ctrl+Shift+T"}
	if len(binder.calls) != 2 || binder.calls[0] != want[0] || binder.calls[1] != want[1] {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
	if binder.Current() != "Ctrl+Shift+T" {
		t.Errorf("binder Current: got %q", binder.Current())
	}
}

// With nothing bound before, a persist failure has nothing to roll back to.
func TestUpdateSettings_PersistFailure_NoPreviousBinding_NoRollback(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{
		mockConfigStore: mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}},
		err:             persistErr,
	}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5"}); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist error, got %v", err)
	}
	if len(binder.calls) != 1 || binder.calls[0] != "Alt+F5" {
		t.Errorf("Bind calls: got %v, want [Alt+F5]", binder.calls)
	}
}

func TestUpdateSettings_NoBinder_SavesHotkey(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T"}}
	svc := bridge.NewAppServiceWithConfig(store)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Alt+F5"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if got := store.GetConfig().Hotkey; got != "Alt+F5" {
		t.Errorf("Hotkey: got %q", got)
	}
}

// Re-saving an unchanged hotkey that still can't be registered (e.g. another
// app holds it) must not block saving the other settings.
func TestUpdateSettings_UnchangedUnbindableHotkey_StillSavesOtherSettings(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Ctrl+Shift+T", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{err: errors.New("hotkey in use")}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "Ctrl+Shift+T", LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 1 {
		t.Errorf("expected one retry Bind call, got %v", binder.calls)
	}
	if got := store.GetConfig().LogLevel; got != "warn" {
		t.Errorf("LogLevel not saved: %q", got)
	}
}

// An empty hotkey means "use the default": when the binder already holds the
// default it is not rebound, and the default (not "") is persisted alongside
// the other settings.
func TestUpdateSettings_EmptyHotkey_DefaultAlreadyBound_SavesDefault(t *testing.T) {
	def := config.DefaultConfig().Hotkey
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: def}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "", LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 0 {
		t.Errorf("expected no Bind calls, got %v", binder.calls)
	}
	if got := store.GetConfig().Hotkey; got != def {
		t.Errorf("Hotkey persisted: got %q, want %q", got, def)
	}
	if got := store.GetConfig().LogLevel; got != "warn" {
		t.Errorf("LogLevel not saved: %q", got)
	}
}

// Clearing the hotkey while another combo is live must bind the default
// immediately, not leave the old combo active until restart.
func TestUpdateSettings_EmptyHotkey_BindsDefaultImmediately(t *testing.T) {
	def := config.DefaultConfig().Hotkey
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Alt+F5", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Alt+F5"}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "", LogLevel: "info"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 1 || binder.calls[0] != def {
		t.Errorf("expected one Bind(%q), got %v", def, binder.calls)
	}
	if binder.Current() != def {
		t.Errorf("binder current: got %q, want %q", binder.Current(), def)
	}
	if got := store.GetConfig().Hotkey; got != def {
		t.Errorf("Hotkey persisted: got %q, want %q", got, def)
	}
}

// A whitespace-only hotkey is treated the same as empty.
func TestUpdateSettings_WhitespaceHotkey_TreatedAsDefault(t *testing.T) {
	def := config.DefaultConfig().Hotkey
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "Alt+F5", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Alt+F5"}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "  \t ", LogLevel: "info"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(binder.calls) != 1 || binder.calls[0] != def {
		t.Errorf("expected one Bind(%q), got %v", def, binder.calls)
	}
	if got := store.GetConfig().Hotkey; got != def {
		t.Errorf("Hotkey persisted: got %q, want %q", got, def)
	}
}

// With nothing stored the default is already the effective hotkey, so a
// failed retry of it is best-effort and must not block the other settings.
func TestUpdateSettings_EmptyHotkey_UnbindableDefault_StillSaves(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{Hotkey: "", LogLevel: "info"}}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{err: errors.New("hotkey in use")}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: "", LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if got := store.GetConfig().LogLevel; got != "warn" {
		t.Errorf("LogLevel not saved: %q", got)
	}
	def := config.DefaultConfig().Hotkey
	if want := []string{def}; !stringsEqual(binder.calls, want) {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
	if got := store.GetConfig().Hotkey; got != def {
		t.Errorf("Hotkey persisted: got %q, want %q", got, def)
	}
}

// Clearing the hotkey binds the default; if persisting then fails, the
// previous hotkey is restored like any other rebind.
func TestUpdateSettings_EmptyHotkey_PersistFails_RollsBack(t *testing.T) {
	persistErr := errors.New("disk full")
	store := &failingConfigStore{mockConfigStore: mockConfigStore{cfg: config.AppConfig{Hotkey: "Alt+F5"}}, err: persistErr}
	svc := bridge.NewAppServiceWithConfig(store)
	binder := &fakeHotkeyBinder{current: "Alt+F5"}
	svc.SetHotkeyBinder(binder)

	if err := svc.UpdateSettings(bridge.SettingsDTO{Hotkey: ""}); !errors.Is(err, persistErr) {
		t.Fatalf("UpdateSettings: got %v, want %v", err, persistErr)
	}
	if want := []string{config.DefaultConfig().Hotkey, "Alt+F5"}; !stringsEqual(binder.calls, want) {
		t.Errorf("Bind calls: got %v, want %v", binder.calls, want)
	}
	if binder.Current() != "Alt+F5" {
		t.Errorf("binder current: got %q, want Alt+F5", binder.Current())
	}
}

// GetSettings reports the hotkey actually in effect when none is stored.
func TestGetSettings_EmptyHotkey_ReturnsDefault(t *testing.T) {
	def := config.DefaultConfig().Hotkey
	for _, stored := range []string{"", "   "} {
		store := &mockConfigStore{cfg: config.AppConfig{Hotkey: stored}}
		svc := bridge.NewAppServiceWithConfig(store)
		got, err := svc.GetSettings()
		if err != nil {
			t.Fatalf("GetSettings: %v", err)
		}
		if got.Hotkey != def {
			t.Errorf("stored %q: Hotkey = %q, want %q", stored, got.Hotkey, def)
		}
	}
}

// =========================================================================
// GenerateVoiceExampleAfter tests
// =========================================================================

func suggestDTO() bridge.CharacterDTO {
	return bridge.CharacterDTO{
		Name: "Grommash", Race: "Orc", Class: "Warrior",
		VoiceExamples: []bridge.VoiceExampleDTO{
			{BeforeText: "Hello", AfterText: "Lok'tar ogar"},
			{BeforeText: "Bye", AfterText: ""},
			{BeforeText: "  ", AfterText: "orphan"},
		},
	}
}

func TestGenerateVoiceExampleAfter_TrimsInputAndOutput(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()
	var gotUser string
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
		gotUser = um
		return "  Lok'tar, friend.  ", nil
	}
	got, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "  Hi friend  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUser != "Hi friend" {
		t.Errorf("user message = %q, want %q", gotUser, "Hi friend")
	}
	if got != "Lok'tar, friend." {
		t.Errorf("result = %q", got)
	}
}

func TestGenerateVoiceExampleAfter_PromptUsesDTOProfileAndExamples(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()
	var gotSys string
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
		gotSys = sp
		return "x", nil
	}
	if _, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotSys, "Grommash") {
		t.Error("prompt missing character name")
	}
	if !strings.Contains(gotSys, "Hello -> Lok'tar ogar") {
		t.Error("prompt missing complete example")
	}
	for _, bad := range []string{"Bye ->", "orphan"} {
		if strings.Contains(gotSys, bad) {
			t.Errorf("prompt should not contain incomplete example %q", bad)
		}
	}
}

func TestGenerateVoiceExampleAfter_NilCharStore(t *testing.T) {
	llm := &mockLLMClient{}
	svc := bridge.NewAppService(&mockConfigStore{}, llm, nil, nil, &mockHistStore{}, &mockClipboardManager{})
	if _, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGenerateVoiceExampleAfter_Emote(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()
	var gotUser, gotSys string
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
		gotSys, gotUser = sp, um
		return "  waves slowly.  ", nil
	}
	got, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "/em waves")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUser != "waves" {
		t.Errorf("user message = %q", gotUser)
	}
	if !strings.Contains(gotSys, "EMOTE MODE") {
		t.Error("prompt missing EMOTE MODE")
	}
	if got != "/em waves slowly." {
		t.Errorf("result = %q", got)
	}
}

// emoteOutputCases covers LLM emote output that may already carry an emote
// prefix (copied from voice examples); the result must have exactly one "/em ".
var emoteOutputCases = []struct {
	name   string
	output string
	want   string
}{
	{"plain", "nods solemnly", "/em nods solemnly"},
	{"already /em", "/em nods solemnly", "/em nods solemnly"},
	{"/me", "/me nods solemnly", "/em nods solemnly"},
	{"/e", "/e nods solemnly", "/em nods solemnly"},
	{"uppercase /EM", "/EM nods", "/em nods"},
	{"surrounding whitespace", "  /em nods  ", "/em nods"},
	{"/em then tab", "/em\tnods", "/em nods"},
	{"/me then newline", "/me\nnods", "/em nods"},
	{"word starting with /em is not a prefix", "/emotes wildly", "/em /emotes wildly"},
}

func TestTranslate_EmoteOutputNoDoublePrefix(t *testing.T) {
	for _, tc := range emoteOutputCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, llm, _, histStore, clipMgr := setupTranslateSvc()
			llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
				return tc.output, nil
			}
			result, err := svc.Translate(1, "/em nods")
			if err != nil {
				t.Fatalf("Translate: %v", err)
			}
			if result.TranslatedText != tc.want {
				t.Errorf("translated text: got %q, want %q", result.TranslatedText, tc.want)
			}
			if len(clipMgr.setTextCalls) != 1 || clipMgr.setTextCalls[0] != tc.want {
				t.Errorf("clipboard calls: got %q, want [%q]", clipMgr.setTextCalls, tc.want)
			}
			if len(histStore.entries) != 1 || histStore.entries[0].TranslatedText != tc.want {
				t.Errorf("history entries: got %+v, want one with TranslatedText %q", histStore.entries, tc.want)
			}
		})
	}
}

func TestGenerateVoiceExampleAfter_EmoteOutputNoDoublePrefix(t *testing.T) {
	for _, tc := range emoteOutputCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, llm, _, _, _ := setupTranslateSvc()
			llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
				return tc.output, nil
			}
			got, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "/em nods")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("result: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGenerateVoiceExampleAfter_EmoteOutputOnlyPrefixIsEmpty(t *testing.T) {
	for _, output := range []string{"/em", "/me  ", "/EM\t", " /e \n"} {
		t.Run(output, func(t *testing.T) {
			svc, llm, _, _, _ := setupTranslateSvc()
			llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
				return output, nil
			}
			got, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "/em nods")
			if err == nil || err.Error() != "generate voice example after: empty suggestion" {
				t.Errorf("got (%q, %v), want empty suggestion error", got, err)
			}
		})
	}
}

func TestGenerateVoiceExampleAfter_EmptyBefore(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()
	called := false
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) {
		called = true
		return "x", nil
	}
	for _, in := range []string{"", "   \n\t"} {
		_, err := svc.GenerateVoiceExampleAfter(suggestDTO(), in)
		if err == nil || err.Error() != "generate voice example after: before text is required" {
			t.Errorf("input %q: err = %v", in, err)
		}
	}
	if called {
		t.Error("LLM should not be called")
	}
}

func TestGenerateVoiceExampleAfter_NilLLM(t *testing.T) {
	svc := bridge.NewAppService(&mockConfigStore{}, nil, nil, nil, nil, nil)
	_, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi")
	if err == nil || !strings.Contains(err.Error(), "bridge: LLM client not wired") {
		t.Fatalf("err = %v, want 'bridge: LLM client not wired'", err)
	}
}

func TestGenerateVoiceExampleAfter_EmptySuggestion(t *testing.T) {
	for _, in := range []string{"Hi", "/em waves"} {
		svc, llm, _, _, _ := setupTranslateSvc()
		llm.translateFn = func(ctx context.Context, sp, um string) (string, error) { return "  \n ", nil }
		got, err := svc.GenerateVoiceExampleAfter(suggestDTO(), in)
		if err == nil || err.Error() != "generate voice example after: empty suggestion" {
			t.Errorf("input %q: err = %v", in, err)
		}
		if got != "" {
			t.Errorf("input %q: result = %q, want empty", in, got)
		}
	}
}

func TestGenerateVoiceExampleAfter_LLMErrorWrapped(t *testing.T) {
	svc, llm, _, _, _ := setupTranslateSvc()
	sentinel := errors.New("boom")
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) { return "", sentinel }
	_, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi")
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want wrapping sentinel", err)
	}
	if !strings.Contains(err.Error(), "generate voice example after") {
		t.Errorf("err missing prefix: %v", err)
	}
}

func TestGenerateVoiceExampleAfter_NoSideEffects(t *testing.T) {
	svc, llm, _, hist, clip := setupTranslateSvc()
	_, _ = svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi")
	_, _ = svc.GenerateVoiceExampleAfter(suggestDTO(), "/em waves")
	llm.translateFn = func(ctx context.Context, sp, um string) (string, error) { return "", errors.New("boom") }
	if _, err := svc.GenerateVoiceExampleAfter(suggestDTO(), "Hi"); err == nil {
		t.Fatal("expected LLM error")
	}
	if len(hist.entries) != 0 {
		t.Errorf("history entries = %d", len(hist.entries))
	}
	if len(clip.setTextCalls) != 0 {
		t.Errorf("clipboard calls = %d", len(clip.setTextCalls))
	}
}

// =========================================================================
// Overlay mode
// =========================================================================

// fakeOverlayController records calls. onSetEnabled runs inside SetEnabled so
// tests can observe state at call time.
type fakeOverlayController struct {
	enabledCalls []bool
	setErr       error
	dismissed    int
	state        overlay.State
	onSetEnabled func()
}

func (f *fakeOverlayController) SetEnabled(on bool) error {
	f.enabledCalls = append(f.enabledCalls, on)
	if f.onSetEnabled != nil {
		f.onSetEnabled()
	}
	return f.setErr
}
func (f *fakeOverlayController) Dismiss() { f.dismissed++ }
func (f *fakeOverlayController) State() overlay.State {
	if f.state == "" {
		return overlay.StateOff
	}
	return f.state
}

func TestGetSettings_MapsOverlayMode(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{OverlayMode: true}}
	svc := bridge.NewAppServiceWithConfig(store)
	dto, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if !dto.OverlayMode {
		t.Error("OverlayMode: got false, want true")
	}
}

func TestUpdateSettings_PersistsOverlayMode(t *testing.T) {
	store := &mockConfigStore{}
	svc := bridge.NewAppServiceWithConfig(store)
	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if !store.GetConfig().OverlayMode {
		t.Error("OverlayMode not persisted")
	}
}

// SetEnabled runs only when the saved value differs from the controller's
// actual state (on = passive or interactive).
func TestUpdateSettings_OverlaySetEnabledOnlyOnChange(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{OverlayMode: true}}
	svc := bridge.NewAppServiceWithConfig(store)
	ctrl := &fakeOverlayController{state: overlay.StatePassive}
	svc.SetOverlayController(ctrl)

	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true}); err != nil {
		t.Fatalf("UpdateSettings same: %v", err)
	}
	if len(ctrl.enabledCalls) != 0 {
		t.Fatalf("unchanged value called SetEnabled: %v", ctrl.enabledCalls)
	}

	store.cfg.OverlayMode = false
	ctrl.state = overlay.StateOff
	var cfgAtCall bool
	ctrl.onSetEnabled = func() { cfgAtCall = store.GetConfig().OverlayMode }
	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true}); err != nil {
		t.Fatalf("UpdateSettings flip: %v", err)
	}
	if len(ctrl.enabledCalls) != 1 || !ctrl.enabledCalls[0] {
		t.Fatalf("SetEnabled calls: got %v, want [true]", ctrl.enabledCalls)
	}
	if !cfgAtCall {
		t.Error("SetEnabled ran before the config held OverlayMode=true")
	}
}

// A failed enable leaves the config true but the controller off; re-saving
// with overlay on must retry the enable (M4).
func TestUpdateSettings_OverlayRetriesWhenControllerOff(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{OverlayMode: true}}
	svc := bridge.NewAppServiceWithConfig(store)
	ctrl := &fakeOverlayController{state: overlay.StateOff}
	svc.SetOverlayController(ctrl)

	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if len(ctrl.enabledCalls) != 1 || !ctrl.enabledCalls[0] {
		t.Fatalf("SetEnabled calls: got %v, want [true]", ctrl.enabledCalls)
	}

	// Symmetric: config already false but the controller is still on.
	store.cfg.OverlayMode = false
	ctrl.state = overlay.StatePassive
	ctrl.enabledCalls = nil
	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: false}); err != nil {
		t.Fatalf("UpdateSettings off: %v", err)
	}
	if len(ctrl.enabledCalls) != 1 || ctrl.enabledCalls[0] {
		t.Fatalf("SetEnabled calls: got %v, want [false]", ctrl.enabledCalls)
	}
}

func TestUpdateSettings_OverlayEnableErrorReturned(t *testing.T) {
	store := &mockConfigStore{}
	svc := bridge.NewAppServiceWithConfig(store)
	svc.SetOverlayController(&fakeOverlayController{setErr: errors.New("boom")})

	err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true})
	if err == nil || !strings.Contains(err.Error(), "overlay") {
		t.Fatalf("want error mentioning overlay, got %v", err)
	}
	if !store.GetConfig().OverlayMode {
		t.Error("OverlayMode should stay saved so the next launch retries")
	}
}

func TestUpdateSettings_OverlayErrorStillRebuildsLLMClient(t *testing.T) {
	store := &mockConfigStore{}
	svc := bridge.NewAppServiceWithConfig(store)
	svc.SetOverlayController(&fakeOverlayController{setErr: errors.New("boom")})
	built := 0
	svc.SetLLMClientFactory(func(llm.ClientConfig) bridge.LLMClient {
		built++
		return &mockLLMClient{}
	})
	if err := svc.UpdateSettings(bridge.SettingsDTO{OverlayMode: true}); err == nil {
		t.Fatal("want error")
	}
	if built != 1 {
		t.Errorf("LLM client rebuilds: got %d, want 1", built)
	}
}

func TestUpdateSettings_KeepsOverlayBounds(t *testing.T) {
	store := &mockConfigStore{cfg: config.AppConfig{
		OverlayX: -1200, OverlayY: 30, OverlayW: 800, OverlayH: 600, OverlayHasBounds: true,
	}}
	svc := bridge.NewAppServiceWithConfig(store)
	if err := svc.UpdateSettings(bridge.SettingsDTO{LogLevel: "warn"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	c := store.GetConfig()
	if c.OverlayX != -1200 || c.OverlayY != 30 || c.OverlayW != 800 || c.OverlayH != 600 || !c.OverlayHasBounds {
		t.Errorf("bounds changed: %+v", c)
	}
}

func TestDismissOverlay_NilController(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	if err := svc.DismissOverlay(); err != nil {
		t.Fatalf("DismissOverlay: %v", err)
	}
}

func TestDismissOverlay_CallsController(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	ctrl := &fakeOverlayController{}
	svc.SetOverlayController(ctrl)
	if err := svc.DismissOverlay(); err != nil {
		t.Fatalf("DismissOverlay: %v", err)
	}
	if ctrl.dismissed != 1 {
		t.Errorf("Dismiss calls: got %d, want 1", ctrl.dismissed)
	}
}

func TestGetOverlayState(t *testing.T) {
	svc := bridge.NewAppServiceWithConfig(&mockConfigStore{})
	got, err := svc.GetOverlayState()
	if err != nil || got != "off" {
		t.Fatalf("nil controller: got %q, %v; want \"off\"", got, err)
	}
	svc.SetOverlayController(&fakeOverlayController{state: overlay.StateInteractive})
	got, err = svc.GetOverlayState()
	if err != nil || got != "interactive" {
		t.Fatalf("got %q, %v; want \"interactive\"", got, err)
	}
}
