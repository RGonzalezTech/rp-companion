# RP Companion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Wails v3 desktop companion app for WoW roleplayers — translate short chat messages through an LLM into a character's voice, with character management, quick phrases, history, and flexible LLM provider config.

**Architecture:** 3-layer Go (core → bridge → platform) + React TS frontend, following the gui-template patterns. Core holds pure business logic (SQLite DB, LLM client, character CRUD). Bridge maps core types to JSON DTOs for Wails service methods. Platform adds clipboard, global hotkey, and window flags. Frontend features import generated TypeScript bindings through an api-adapter seam.

**Tech Stack:** Go 1.26+, Wails v3.1, React 18 + TypeScript, modernc.org/sqlite (pure Go), sashabaranov/go-openai, Vitest + React Testing Library.

**Spec:** `docs/superpowers/specs/2025-12-05-rp-companion-design.md`

## Global Constraints

- Module path: `github.com/RGonzalezTech/rp-companion` after bootstrap
- App name: `rp-companion` (window title: "RP Companion")
- Window: default 520×520, minimum 440×380
- Must pass `wails3 task verify` before task completion
- Core packages must NOT import `github.com/wailsapp/wails/v3/...`
- Bridge returns `(DTO, error)` for all service methods
- TypeScript bindings generated via `wails3 generate bindings -ts -i -clean`, never hand-edited
- Frontend imports through `frontend/src/lib/api-adapter.ts` for mockable seams
- Config persisted as TOML (extend existing pattern, do not replace with JSON)
- LLM: 30s HTTP timeout, model default `openai/gpt-4o-mini`, temperature 0.7, max tokens 256
- Emote mode: input starting with `/em`, `/e`, or `/me` strips prefix, appends emote instruction to system prompt, prepends `/em ` to result
- Clipboard: copy result automatically on translation; "Copied!" toast for 1.5s
- History: last 50 entries, newest first, double-click copies to clipboard
- Quick phrases: max 8 per character, click fills input and auto-translates
- Global hotkey default: Ctrl+Shift+T
- API key check on startup: if `OPENROUTER_API_KEY` env var is missing AND no LLM API key in config, show modal and exit

## Review Focus

1. **Empty input + translate click:** Button must remain disabled when input is empty or no character selected — not show an API error
2. **LLM returns markdown-wrapped JSON for auto-generate:** The parser must strip ```json fences and any leading/trailing text before unmarshaling
3. **Character deleted while selected:** The dropdown must reset to "Select a character" and the translate button must disable
4. **Hotkey conflict with another app:** Registration failure must show a friendly status bar message, not crash or silently fail
5. **API key with trailing whitespace:** The LLM client must trim the key before sending — a copy-paste with a trailing newline must not cause auth failures

---

### Task 1: Bootstrap & Foundation

**Files:**
- Modify: `main.go`, `go.mod`, `internal/core/config/config.go`, `internal/bridge/dto.go`, `frontend/src/App.tsx`, `frontend/src/lib/api-adapter.ts`
- Remove: `internal/core/health/`, `internal/core/update/`, `frontend/src/features/health/`, `frontend/src/features/settings/`

**Interfaces:**
- Consumes: gui-template at `C:/tmp/gui-template-check/`
- Produces: Bootstrapped repo at `C:/Dev/WoWAddons/rp_companion/` with module `github.com/RGonzalezTech/rp-companion`, all deps installed, verify gate passing, example features stripped

- [ ] **Step 1: Bootstrap the template**

Run from `C:/Dev/WoWAddons/rp_companion/`:
```bash
cp -r /c/tmp/gui-template-check/{*.go,*.mod,*.sum,*.yml,*.json,*.sh,*.md,.github,.gitattributes,.gitignore,assets,build,docs,frontend,internal,tests} ./
./bootstrap.sh rp-companion github.com/RGonzalezTech/rp-companion
```

- [ ] **Step 2: Verify bootstrap gate passes**

```bash
export PATH="/c/Program Files/Go/bin:$HOME/go/bin:$PATH"
wails3 task verify
```
Expected: all checks pass (test:go, check:bindings, test:frontend).

- [ ] **Step 3: Add Go dependencies**

```bash
go get modernc.org/sqlite
go get github.com/sashabaranov/go-openai
go mod tidy
```

- [ ] **Step 4: Extend AppConfig with LLM and UI fields**

In `internal/core/config/config.go`, add to the `AppConfig` struct:
```go
LLMProvider    string  `toml:"llm_provider"`
LLMBaseURL     string  `toml:"llm_base_url"`
LLMAPIKey      string  `toml:"llm_api_key"`
LLMModel       string  `toml:"llm_model"`
LLMTemperature float64 `toml:"llm_temperature"`
LLMMaxTokens   int     `toml:"llm_max_tokens"`
Hotkey         string  `toml:"hotkey"`
AlwaysOnTop    bool    `toml:"always_on_top"`
```

In `DefaultConfig()`, set defaults:
```go
LLMProvider:    "openrouter",
LLMBaseURL:     "https://openrouter.ai/api/v1",
LLMModel:       "openai/gpt-4o-mini",
LLMTemperature: 0.7,
LLMMaxTokens:   256,
Hotkey:         "Ctrl+Shift+T",
AlwaysOnTop:    false,
```

- [ ] **Step 5: Extend bridge DTOs with settings fields**

In `internal/bridge/dto.go`, add to `SettingsDTO`:
```go
LLMProvider    string  `json:"llmProvider"`
LLMBaseURL     string  `json:"llmBaseUrl"`
LLMAPIKey      string  `json:"llmApiKey"`
LLMModel       string  `json:"llmModel"`
LLMTemperature float64 `json:"llmTemperature"`
LLMMaxTokens   int     `json:"llmMaxTokens"`
Hotkey         string  `json:"hotkey"`
AlwaysOnTop    bool    `json:"alwaysOnTop"`
```

- [ ] **Step 6: Update AppService GetSettings/UpdateSettings to map new fields**

In `internal/bridge/app_service.go`, update `GetSettings()` to return all new fields from config. Update `UpdateSettings()` to validate and persist all new fields. Validate: LLMBaseURL must start with `http`, LLMTemperature must be 0.0–2.0, LLMMaxTokens must be > 0.

- [ ] **Step 7: Remove example features**

Delete directories: `internal/core/health/`, `internal/core/update/`, `frontend/src/features/health/`, `frontend/src/features/settings/`.
In `internal/bridge/app_service.go`, remove `HealthChecker` interface, `CheckHealth` method, and all health-related code.
In `main.go`, remove health client creation and any health imports.

- [ ] **Step 8: Update App.tsx to an empty scaffold**

Replace `frontend/src/App.tsx` with a minimal shell showing "RP Companion" title and placeholder sections for the features to come. Remove health/settings tab imports.

- [ ] **Step 9: Run verify gate and commit**

```bash
wails3 task verify
git add -A && git commit -m "feat: bootstrap RP Companion from gui-template, extend config, strip examples"
```
Expected: verify passes, commit created.

---

### Task 2: Database Layer

**Files:**
- Create: `internal/core/db/db.go`, `internal/core/db/db_test.go`

**Interfaces:**
- Consumes: `platform.DatabasePath("rp-companion")` (already exists in paths.go)
- Produces: `func Open(path string) (*sql.DB, error)` — opens SQLite, runs migrations, returns ready DB

- [ ] **Step 1: Write the failing test**

In `internal/core/db/db_test.go`:
```go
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
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./internal/core/db/ -v -run TestOpen
```
Expected: FAIL — package or function not defined.

- [ ] **Step 3: Implement `Open(path string) (*sql.DB, error)` in `internal/core/db/db.go`**

Open a `modernc.org/sqlite` database. Run schema migrations:

```sql
CREATE TABLE IF NOT EXISTS characters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    race TEXT NOT NULL,
    class TEXT NOT NULL,
    backstory TEXT DEFAULT '',
    notes TEXT DEFAULT ''
);

CREATE TABLE IF NOT EXISTS voice_examples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    before_text TEXT NOT NULL,
    after_text TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS quick_phrases (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    phrase TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS translations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id INTEGER REFERENCES characters(id) ON DELETE SET NULL,
    original_text TEXT NOT NULL,
    translated_text TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

Enable foreign keys with `PRAGMA foreign_keys = ON`.

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/core/db/ -v
```
Expected: TestOpen passes, plus additional tests for foreign key enforcement and migration idempotency.

- [ ] **Step 5: Add foreign key and migration tests**

Add `TestOpen_ForeignKeysEnabled` — insert into voice_examples with invalid character_id, expect error.
Add `TestOpen_IdempotentMigrations` — call Open twice on same path, expect no errors.

- [ ] **Step 6: Commit**

```bash
git add internal/core/db/ && git commit -m "feat: SQLite database layer with schema migrations"
```

---

### Task 3: LLM Client

**Files:**
- Create: `internal/core/llm/client.go`, `internal/core/llm/client_test.go`

**Interfaces:**
- Consumes: `AppConfig` LLM fields (BaseURL, APIKey, Model, Temperature, MaxTokens)
- Produces: `type Client struct { ... }` with `func NewClient(cfg ClientConfig) *Client` and `func (c *Client) Translate(ctx context.Context, systemPrompt, userMessage string) (string, error)`

`ClientConfig`:
```go
type ClientConfig struct {
    BaseURL     string
    APIKey      string
    Model       string
    Temperature float64
    MaxTokens   int
}
```

- [ ] **Step 1: Write the failing test**

In `internal/core/llm/client_test.go`, start an `httptest` server that returns a mock chat completion response:
```go
func TestTranslate_Success(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Verify auth header
        if r.Header.Get("Authorization") != "Bearer test-key" {
            w.WriteHeader(401)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
            Choices: []openai.ChatCompletionChoice{{
                Message: openai.ChatCompletionMessage{
                    Content: "The Light protects us!",
                },
            }},
        })
    }))
    defer srv.Close()

    client := NewClient(ClientConfig{
        BaseURL:     srv.URL,
        APIKey:      "test-key",
        Model:       "test-model",
        Temperature: 0.7,
        MaxTokens:   256,
    })
    result, err := client.Translate(context.Background(), "You are a paladin.", "gj team")
    if err != nil {
        t.Fatalf("Translate: %v", err)
    }
    if result != "The Light protects us!" {
        t.Errorf("got %q, want %q", result, "The Light protects us!")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./internal/core/llm/ -v -run TestTranslate
```
Expected: FAIL — package not found.

- [ ] **Step 3: Implement `Client` in `internal/core/llm/client.go`**

Create `NewClient(cfg ClientConfig)` that constructs a `go-openai` client with the custom base URL. `Translate(ctx, systemPrompt, userMessage)` sends a chat completion request with system + user messages, 30s timeout, and returns the assistant's content. Strip whitespace from the result.

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/core/llm/ -v
```

- [ ] **Step 5: Add error case tests**

`TestTranslate_HTTPError` — server returns 500, expect error containing status code.
`TestTranslate_Timeout` — server sleeps 2s with 100ms client timeout, expect timeout error.
`TestTranslate_TrimsKey` — verify API key is trimmed before use.

- [ ] **Step 6: Commit**

```bash
git add internal/core/llm/ && git commit -m "feat: LLM client with OpenAI-compatible provider support"
```

---

### Task 4: Character Service

**Files:**
- Create: `internal/core/characters/service.go`, `internal/core/characters/service_test.go`, `internal/core/characters/models.go`

**Interfaces:**
- Consumes: `*sql.DB` from Task 2, `*llm.Client` from Task 3 (for auto-generate voice examples)
- Produces:
  - `type Character struct { ID int64; Name, Race, Class, Backstory, Notes string; VoiceExamples []VoiceExample }`
  - `type VoiceExample struct { ID int64; BeforeText, AfterText string }`
  - `type Service struct { ... }` with `func NewService(db *sql.DB, llmClient *llm.Client) *Service`
  - CRUD: `Create(c Character) (int64, error)`, `GetAll() ([]Character, error)`, `GetByID(id int64) (Character, error)`, `Update(c Character) error`, `Delete(id int64) error`
  - Voice examples: `AddVoiceExample(charID int64, before, after string) (int64, error)`, `RemoveVoiceExample(id int64) error`
  - Auto-generate: `GenerateVoiceExamples(char Character) ([]VoiceExample, error)` — calls LLM with a prompt requesting 3 before/after pairs as JSON, parses response (handles markdown code fences)

- [ ] **Step 1: Write the failing test for Create + GetAll**

In `internal/core/characters/service_test.go`:
```go
func TestCreateAndGetAll(t *testing.T) {
    db := newTestDB(t)
    svc := NewService(db, nil)
    
    id, err := svc.Create(Character{Name: "Thalen", Race: "Human", Class: "Paladin"})
    if err != nil {
        t.Fatalf("Create: %v", err)
    }
    
    chars, err := svc.GetAll()
    if err != nil {
        t.Fatalf("GetAll: %v", err)
    }
    if len(chars) != 1 || chars[0].Name != "Thalen" {
        t.Errorf("got %+v", chars)
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./internal/core/characters/ -v -run TestCreate
```
Expected: FAIL.

- [ ] **Step 3: Implement models and Service**

In `internal/core/characters/models.go`: Define `Character` and `VoiceExample` structs.
In `internal/core/characters/service.go`: Implement `NewService`, `Create`, `GetAll`, `GetByID`, `Update`, `Delete`, `AddVoiceExample`, `RemoveVoiceExample`. Include voice examples when fetching characters via a JOIN or follow-up query.

- [ ] **Step 4: Run tests**

```bash
go test ./internal/core/characters/ -v
```

- [ ] **Step 5: Add tests for all methods**

`TestGetByID_NotFound`, `TestUpdate`, `TestDelete`, `TestDelete_CascadesVoiceExamples`, `TestAddVoiceExample`, `TestRemoveVoiceExample`, `TestGenerateVoiceExamples_Success`, `TestGenerateVoiceExamples_ParsesMarkdownFences`.

- [ ] **Step 6: Implement GenerateVoiceExamples**

Send to LLM: system prompt describing the character (race, class, backstory), user prompt: "Generate 3 before→after translation examples for this character. Respond with ONLY a JSON array: [{\"before\": \"...\", \"after\": \"...\"}, ...]". Parse response: strip ```json fences, unmarshal JSON array.

- [ ] **Step 7: Commit**

```bash
git add internal/core/characters/ && git commit -m "feat: character CRUD service with voice examples and auto-generate"
```

---

### Task 5: Quick Phrases & History Services

**Files:**
- Create: `internal/core/quickphrases/service.go`, `internal/core/quickphrases/service_test.go`
- Create: `internal/core/history/service.go`, `internal/core/history/service_test.go`

**Interfaces:**
- Consumes: `*sql.DB` from Task 2
- Produces for quickphrases:
  - `type QuickPhrase struct { ID int64; CharacterID int64; Label, Phrase string; SortOrder int }`
  - `func NewQuickPhraseService(db *sql.DB) *QuickPhraseService`
  - `ListByCharacter(charID int64) ([]QuickPhrase, error)`, `Create(qp QuickPhrase) (int64, error)` (enforces max 8), `Update(qp QuickPhrase) error`, `Delete(id int64) error`, `Count(charID int64) (int, error)`
- Produces for history:
  - `type Translation struct { ID int64; CharacterID *int64; CharacterName string; OriginalText, TranslatedText string; CreatedAt time.Time }`
  - `func NewHistoryService(db *sql.DB) *HistoryService`
  - `Add(entry Translation) (int64, error)`, `Recent(limit int) ([]Translation, error)`, `ClearAll() error`

- [ ] **Step 1: Write failing tests for both services**

Quick phrases: `TestCreate_EnforcesMax8` — create 8 phrases, 9th must error.
History: `TestRecent_ReturnsNewestFirst` — add 3 entries, verify order.

- [ ] **Step 2: Verify tests fail**

```bash
go test ./internal/core/quickphrases/ -v && go test ./internal/core/history/ -v
```
Expected: both FAIL.

- [ ] **Step 3: Implement both services**

Quick phrases: `NewQuickPhraseService(db)`, `ListByCharacter` (ORDER BY sort_order), `Create` (check count < 8 before insert), `Update`, `Delete`, `Count`.
History: `NewHistoryService(db)`, `Add`, `Recent` (ORDER BY created_at DESC LIMIT ?), `ClearAll` (DELETE FROM translations).

- [ ] **Step 4: Run all tests**

```bash
go test ./internal/core/quickphrases/ -v && go test ./internal/core/history/ -v
```
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/core/quickphrases/ internal/core/history/ && git commit -m "feat: quick phrases and translation history services"
```

---

### Task 6: Bridge Layer

**Files:**
- Modify: `internal/bridge/dto.go`, `internal/bridge/app_service.go`, `internal/bridge/app_service_test.go`
- Regenerate: `frontend/bindings/**`

**Interfaces:**
- Consumes: All core services from Tasks 3–5, config service (existing)
- Produces: Full Wails service with typed methods for all features

New DTOs to add to `dto.go`:
```go
type CharacterDTO struct {
    ID            int64              `json:"id"`
    Name          string             `json:"name"`
    Race          string             `json:"race"`
    Class         string             `json:"class"`
    Backstory     string             `json:"backstory"`
    Notes         string             `json:"notes"`
    VoiceExamples []VoiceExampleDTO  `json:"voiceExamples"`
}

type VoiceExampleDTO struct {
    ID         int64  `json:"id"`
    BeforeText string `json:"beforeText"`
    AfterText  string `json:"afterText"`
}

type QuickPhraseDTO struct {
    ID          int64  `json:"id"`
    CharacterID int64  `json:"characterId"`
    Label       string `json:"label"`
    Phrase      string `json:"phrase"`
    SortOrder   int    `json:"sortOrder"`
}

type TranslationDTO struct {
    ID            int64   `json:"id"`
    CharacterID   *int64  `json:"characterId"`
    CharacterName string  `json:"characterName"`
    OriginalText  string  `json:"originalText"`
    TranslatedText string `json:"translatedText"`
    CreatedAt     string  `json:"createdAt"`
}

type TranslateResultDTO struct {
    TranslatedText string `json:"translatedText"`
    IsEmote        bool   `json:"isEmote"`
}

type GenerateExamplesResultDTO struct {
    Examples []VoiceExampleDTO `json:"examples"`
}
```

AppService methods to add:
```go
// Settings (extend existing GetSettings/UpdateSettings for LLM fields)
// Characters
func (s *AppService) GetCharacters() ([]CharacterDTO, error)
func (s *AppService) CreateCharacter(dto CharacterDTO) (CharacterDTO, error)
func (s *AppService) UpdateCharacter(dto CharacterDTO) error
func (s *AppService) DeleteCharacter(id int64) error
// Voice Examples
func (s *AppService) AddVoiceExample(characterID int64, before, after string) (VoiceExampleDTO, error)
func (s *AppService) RemoveVoiceExample(id int64) error
func (s *AppService) GenerateVoiceExamples(characterID int64) (GenerateExamplesResultDTO, error)
// Translation
func (s *AppService) Translate(characterID int64, message string) (TranslateResultDTO, error)
// Quick Phrases
func (s *AppService) GetQuickPhrases(characterID int64) ([]QuickPhraseDTO, error)
func (s *AppService) CreateQuickPhrase(dto QuickPhraseDTO) (QuickPhraseDTO, error)
func (s *AppService) UpdateQuickPhrase(dto QuickPhraseDTO) error
func (s *AppService) DeleteQuickPhrase(id int64) error
// History
func (s *AppService) GetHistory() ([]TranslationDTO, error)
func (s *AppService) ClearHistory() error
```

- [ ] **Step 1: Add all DTOs to `dto.go`**

- [ ] **Step 2: Add Translate method to AppService**

Uses `llm.Client` to translate. Builds system prompt from character profile + voice examples + emote mode instruction if message starts with `/em`, `/e`, or `/me`. Returns `TranslateResultDTO` with the result and whether emote mode was detected. Saves to history on success.

- [ ] **Step 3: Add all character, quick phrase, and history methods**

Map core service calls to DTOs. Character methods include voice examples in the DTO. Translate method builds system prompt including voice examples, class, race, backstory, notes.

- [ ] **Step 4: Update AppService constructor to accept all services**

New constructor: `NewAppService(configSvc, llmClient, charSvc, qpSvc, histSvc) *AppService`. Update existing `NewAppService` and `NewAppServiceWithConfig` to match or deprecate.

- [ ] **Step 5: Write bridge tests**

Mock core services via interfaces. Test `Translate` with and without emote mode. Test `GetSettings` returns LLM fields. Test character CRUD mapping.

- [ ] **Step 6: Regenerate TypeScript bindings**

```bash
wails3 generate bindings -ts -i -clean
```

- [ ] **Step 7: Verify gate and commit**

```bash
wails3 task verify
git add internal/bridge/ frontend/bindings/ && git commit -m "feat: bridge layer with all DTOs and service methods"
```

---

### Task 7: Platform Extensions

**Files:**
- Create: `internal/platform/clipboard_windows.go`, `internal/platform/clipboard_stub.go`
- Create: `internal/platform/hotkey_windows.go`, `internal/platform/hotkey_stub.go`
- Modify: `internal/platform/platform.go`

**Interfaces:**
- Consumes: None (OS-level)
- Produces:
  - `ClipboardManager` interface: `SetText(text string) error`
  - `HotkeyManager` interface: `Register(modifiers string, key string, callback func()) error`, `Unregister() error`
  - `AlwaysOnTop(app any, enabled bool) error` — added to platform package

- [ ] **Step 1: Write failing tests for clipboard**

In `internal/platform/clipboard_windows_test.go`: `TestSetText_RoundTrip` — set text, read back via Windows clipboard API, compare.

- [ ] **Step 2: Implement clipboard**

Windows: `golang.org/x/sys/windows` — `OpenClipboard`, `EmptyClipboard`, `SetClipboardData(CF_UNICODETEXT, ...)`, `CloseClipboard`.
Stub: `SetText` returns nil (no-op on non-Windows).

- [ ] **Step 3: Write failing tests for hotkey**

Test that `Register` returns nil for valid modifier+key, error for invalid.

- [ ] **Step 4: Implement hotkey registration**

Windows: `RegisterHotKey` via `user32.dll` syscall, message pump in a goroutine.
Stub: `Register` returns `errors.New("hotkeys not supported on this platform")`.

- [ ] **Step 5: Implement AlwaysOnTop**

Windows: `SetWindowPos` with `HWND_TOPMOST`.
Add `AlwaysOnTop(app any, enabled bool) error` to `internal/platform/platform.go`.

- [ ] **Step 6: Add ClipboardManager and HotkeyManager interfaces to platform.go**

- [ ] **Step 7: Commit**

```bash
git add internal/platform/ && git commit -m "feat: platform clipboard, hotkey, and always-on-top"
```

---

### Task 8: Frontend — Settings & LLM Config

**Files:**
- Create: `frontend/src/features/settings/SettingsPage.tsx`, `frontend/src/features/settings/SettingsPage.test.tsx`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/lib/api-adapter.ts` (re-export new DTOs)

**Interfaces:**
- Consumes: `AppService.GetSettings()`, `AppService.UpdateSettings(SettingsDTO)` from Task 6 bindings
- Produces: Settings panel with LLM provider config, hotkey, always-on-top toggle

- [ ] **Step 1: Write the failing component test**

```tsx
test("renders LLM provider fields", async () => {
  vi.mocked(AppService.GetSettings).mockResolvedValue({
    llmProvider: "openrouter",
    llmBaseUrl: "https://openrouter.ai/api/v1",
    llmApiKey: "",
    llmModel: "openai/gpt-4o-mini",
    llmTemperature: 0.7,
    llmMaxTokens: 256,
    hotkey: "Ctrl+Shift+T",
    alwaysOnTop: false,
    apiBaseUrl: "", autoStart: false, logLevel: "info",
  });
  render(<SettingsPage />);
  expect(await screen.findByDisplayValue("openrouter")).toBeInTheDocument();
});
```

- [ ] **Step 2: Run test, verify failure**

```bash
cd frontend && npx vitest run src/features/settings/
```

- [ ] **Step 3: Implement SettingsPage**

Provider preset dropdown: "OpenRouter" (https://openrouter.ai/api/v1), "OpenAI" (https://api.openai.com/v1), "Ollama" (http://localhost:11434/v1), "Custom". Changing preset updates base URL field. API key field is `type="password"` with a "Test" button (calls Translate with a trivial message, shows green check or red X). Model name text field. Temperature slider (0.0–2.0, step 0.1). Max tokens number input. Hotkey: "Configure" button opens a "Press keys..." dialog (captures keyboard event, shows parsed combo). Always-on-top: toggle switch. Save button with feedback.

- [ ] **Step 4: Run tests**

```bash
cd frontend && npx vitest run src/features/settings/
```
Expected: all pass.

- [ ] **Step 5: Wire SettingsPage into App.tsx**

Add a gear icon button in the top-right corner. Clicking opens a modal or slides the settings panel into view.

- [ ] **Step 6: Commit**

```bash
git add frontend/src/features/settings/ frontend/src/App.tsx frontend/src/lib/api-adapter.ts
git commit -m "feat: settings panel with LLM provider config and hotkey"
```

---

### Task 9: Frontend — Characters & Voice Examples

**Files:**
- Create: `frontend/src/features/characters/CharacterSelect.tsx`, `frontend/src/features/characters/CharacterSelect.test.tsx`
- Create: `frontend/src/features/characters/CharacterEditor.tsx`, `frontend/src/features/characters/CharacterEditor.test.tsx`
- Create: `frontend/src/features/characters/VoiceExamplesEditor.tsx`, `frontend/src/features/characters/VoiceExamplesEditor.test.tsx`
- Modify: `frontend/src/App.tsx`

**Interfaces:**
- Consumes: `AppService.GetCharacters()`, `CreateCharacter()`, `UpdateCharacter()`, `DeleteCharacter()`, `AddVoiceExample()`, `RemoveVoiceExample()`, `GenerateVoiceExamples()` from Task 6 bindings

- [ ] **Step 1: Write failing tests for CharacterSelect**

Tests: renders dropdown with characters, selecting one calls onChange, "Manage Characters" option opens editor.

- [ ] **Step 2: Implement CharacterSelect**

Dropdown with character list. "Manage Characters..." option opens the editor modal. Displays selected character name.

- [ ] **Step 3: Write failing tests for CharacterEditor**

Tests: create form renders name/race/class/backstory/notes fields, save creates character, delete asks confirmation, form validates required fields.

- [ ] **Step 4: Implement CharacterEditor**

Modal form: Name (required), Race (required), Class (required — dropdown: Warrior, Paladin, Hunter, Rogue, Priest, Death Knight, Shaman, Mage, Warlock, Monk, Druid, Demon Hunter, Evoker), Backstory (textarea), Notes (textarea). Save and Cancel buttons. Delete button with confirmation dialog. Voice examples sub-section.

- [ ] **Step 5: Implement VoiceExamplesEditor**

List of before/after pairs with remove button. "Add Example" button adds a row. "Generate" button calls `GenerateVoiceExamples(characterID)`, populates the list (not saved until user clicks Save on the character). Handles loading/error states.

- [ ] **Step 6: Wire into App.tsx**

CharacterSelect in the translation panel area. Editor modal opens on "Manage Characters."

- [ ] **Step 7: Commit**

```bash
git add frontend/src/features/characters/ frontend/src/App.tsx
git commit -m "feat: character management UI with voice examples editor"
```

---

### Task 10: Frontend — Translate, Quick Phrases & History

**Files:**
- Create: `frontend/src/features/translate/TranslatePanel.tsx`, `frontend/src/features/translate/TranslatePanel.test.tsx`
- Create: `frontend/src/features/translate/QuickPhrases.tsx`, `frontend/src/features/translate/QuickPhrases.test.tsx`
- Create: `frontend/src/features/history/HistoryList.tsx`, `frontend/src/features/history/HistoryList.test.tsx`
- Modify: `frontend/src/App.tsx`

**Interfaces:**
- Consumes: `AppService.Translate()`, `GetQuickPhrases()`, `CreateQuickPhrase()`, `UpdateQuickPhrase()`, `DeleteQuickPhrase()`, `GetHistory()`, `ClearHistory()` from Task 6 bindings

- [ ] **Step 1: Write failing TranslatePanel tests**

Tests: translate button disabled when no character or empty input, button enabled when both present, emote input (`/em waves`) shows emote result, translate shows result and copies to clipboard, error state display, loading state during translation.

- [ ] **Step 2: Implement TranslatePanel**

Text input (textarea, 3 rows) with character count. Translate button (disabled when no character OR empty input). Ctrl+Enter shortcut. Result display area below input. Copy button shows "Copied!" for 1.5s. Emote mode: if input starts with `/em`, `/e`, or `/me`, show an emote badge. Loading spinner during translation. Error message display.

- [ ] **Step 3: Implement QuickPhrases**

Grid of up to 8 buttons per selected character. Shows "No quick phrases yet" when empty. Click fills input and triggers translate. Right-click context menu: Edit, Delete. "+" button to add new phrase (disabled at 8). Edit mode: inline form with label, phrase, sort order, save/cancel.

- [ ] **Step 4: Implement HistoryList**

Scrollable list, newest first, last 50. Each entry: `[HH:MM] CharacterName: original → translated` (truncated at ~80 chars). Double-click copies translated text to clipboard. "Clear History" button with confirmation.

- [ ] **Step 5: Wire into App.tsx**

Layout: CharacterSelect at top. TranslatePanel center with QuickPhrases below it. HistoryList in a collapsible bottom section or side panel.

- [ ] **Step 6: Commit**

```bash
git add frontend/src/features/translate/ frontend/src/features/history/ frontend/src/App.tsx
git commit -m "feat: translation panel, quick phrases, and history UI"
```

---

### Task 11: Main Wiring, Theme & Icon

**Files:**
- Modify: `main.go`
- Create: `build/appicon.png`, `assets/appicon.png`
- Create/modify: `frontend/src/styles/theme.css`
- Modify: `frontend/index.html`

**Interfaces:**
- Consumes: All services, platform extensions
- Produces: Running app with all features wired, dark fantasy theme applied, app icon set

- [ ] **Step 1: Generate app icon**

Create a 256×256 PNG: RP-themed simple crest or quill icon on a dark background. Place at `build/appicon.png` and `assets/appicon.png`.

- [ ] **Step 2: Wire all services in main.go**

Create DB via `db.Open(platform.DatabasePath("rp-companion"))`. Create all core services (llm, characters, quick phrases, history). Create AppService with all services. Register with Wails. Set up clipboard manager and hotkey manager. Wire hotkey to show/focus window. Apply always-on-top from config. Add API key check on startup: if no `OPENROUTER_API_KEY` env var AND config has no API key, show error dialog and exit.

- [ ] **Step 3: Apply dark fantasy theme CSS**

In `frontend/src/styles/theme.css`: charcoal/dark-gray backgrounds (#1a1a2e, #16213e), gold accent (#c9a84c), Inter for body text. If a Warcraft-style TTF font is bundled, use it for headings (h1, h2, character names). Card-style sections with subtle borders. Smooth transitions. Scrollbar styling.

- [ ] **Step 4: Update index.html**

Set `<title>RP Companion</title>`. Link the bundled font via `@font-face` in CSS or `<style>` in head.

- [ ] **Step 5: Configure window**

In `main.go`, set window title "RP Companion", size 520×520, min size 440×380. Disable default frame decorations if using custom titlebar, otherwise keep standard.

- [ ] **Step 6: Verify app launches**

```bash
wails3 dev
```
Expected: window opens, dark theme visible, all sections render (in their empty state).

- [ ] **Step 7: Commit**

```bash
git add main.go build/appicon.png assets/appicon.png frontend/src/styles/ frontend/index.html
git commit -m "feat: main wiring, dark fantasy theme, and app icon"
```

---

### Task 12: E2E & Final Verification

**Files:**
- Create: `tests/e2e/rp-companion.spec.ts`
- Modify: `playwright.config.ts` (if needed)

**Interfaces:**
- Consumes: Running app from Task 11
- Produces: Passing E2E smoke test, final verify gate green

- [ ] **Step 1: Write E2E smoke test**

In `tests/e2e/rp-companion.spec.ts`:
- App launches and shows "RP Companion" title
- Settings gear icon opens settings panel
- Character "Manage Characters" opens editor
- Can create a character
- Can type in input and translate button is enabled with character selected
- History panel renders

- [ ] **Step 2: Run E2E tests**

```bash
wails3 task test:e2e
```
Expected: smoke test passes.

- [ ] **Step 3: Run full verify gate**

```bash
wails3 task verify
```
Expected: ALL checks pass — test:go, check:bindings, test:frontend, test:e2e, govulncheck.

- [ ] **Step 4: Fix any failures and recommit**

If any test or check fails, fix it. Update tests if needed. Re-run verify.

- [ ] **Step 5: Final commit**

```bash
git add -A && git commit -m "feat: E2E smoke tests and final verification gate green"
```

---

## Execution Order & Dependencies

```
Task 1 (Bootstrap) ──┬── Task 2 (Database) ──┬── Task 4 (Characters) ──┬── Task 6 (Bridge) ──┬── Task 8 (Settings UI)
                     │                       │                         │                     ├── Task 9 (Characters UI)
                     │                       ├── Task 3 (LLM) ─────────┤                     ├── Task 10 (Translate UI)
                     │                       └── Task 5 (Phrases+Hist) ┘                     └── Task 11 (Main + Theme)
                     └── Task 7 (Platform) ────────────────────────────────────────────────────────┘
                                                                                                    │
                                                                                              Task 12 (E2E + Verify)
```

Tasks 8, 9, 10 can run in parallel after Task 6. Task 7 (Platform) is independent of core services and can run any time after Task 1.
