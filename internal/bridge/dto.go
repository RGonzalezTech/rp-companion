package bridge

// SettingsDTO is the wire contract for app configuration.
// Note the intentional divergence from core/config.AppConfig:
// - core uses toml tags; DTO uses json tags (camelCase for TS convention)
// - LastModified (time.Time) is EXCLUDED — it's internal bookkeeping
// - APIBaseURL → apiBaseUrl, AutoStart → autoStart, LogLevel → logLevel
// This demonstrates the bridge's value: protecting TypeScript bindings
// from core struct refactors and internal fields.
type SettingsDTO struct {
	APIBaseURL string `json:"apiBaseUrl"`
	AutoStart  bool   `json:"autoStart"`
	LogLevel   string `json:"logLevel"`

	LLMProvider    string  `json:"llmProvider"`
	LLMBaseURL     string  `json:"llmBaseUrl"`
	LLMAPIKey      string  `json:"llmApiKey"`
	LLMModel       string  `json:"llmModel"`
	LLMTemperature float64 `json:"llmTemperature"`
	LLMMaxTokens   int     `json:"llmMaxTokens"`
	Hotkey         string  `json:"hotkey"`
	AlwaysOnTop    bool    `json:"alwaysOnTop"`
	OverlayMode    bool    `json:"overlayMode"`
}

// CharacterDTO represents a roleplaying character for the frontend.
type CharacterDTO struct {
	ID            int64             `json:"id"`
	Name          string            `json:"name"`
	Race          string            `json:"race"`
	Class         string            `json:"class"`
	Backstory     string            `json:"backstory"`
	Notes         string            `json:"notes"`
	VoiceExamples []VoiceExampleDTO `json:"voiceExamples"`
}

// VoiceExampleDTO represents a before/after translation pair for the frontend.
type VoiceExampleDTO struct {
	ID         int64  `json:"id"`
	BeforeText string `json:"beforeText"`
	AfterText  string `json:"afterText"`
}

// QuickPhraseDTO represents a stored quick-translation shortcut for the frontend.
type QuickPhraseDTO struct {
	ID          int64  `json:"id"`
	CharacterID int64  `json:"characterId"`
	Label       string `json:"label"`
	Phrase      string `json:"phrase"`
	SortOrder   int    `json:"sortOrder"`
}

// TranslationDTO represents a translation history entry for the frontend.
type TranslationDTO struct {
	ID             int64  `json:"id"`
	CharacterID    *int64 `json:"characterId"`
	CharacterName  string `json:"characterName"`
	OriginalText   string `json:"originalText"`
	TranslatedText string `json:"translatedText"`
	CreatedAt      string `json:"createdAt"`
}

// TranslateResultDTO is the result of a translation request.
type TranslateResultDTO struct {
	TranslatedText string `json:"translatedText"`
	IsEmote        bool   `json:"isEmote"`
}

// GenerateExamplesResultDTO wraps auto-generated voice examples.
type GenerateExamplesResultDTO struct {
	Examples []VoiceExampleDTO `json:"examples"`
}
