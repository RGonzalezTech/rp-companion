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
}
