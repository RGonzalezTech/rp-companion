package bridge

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/RGonzalezTech/rp-companion/internal/core/characters"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/core/history"
	"github.com/RGonzalezTech/rp-companion/internal/core/llm"
	"github.com/RGonzalezTech/rp-companion/internal/core/overlay"
	"github.com/RGonzalezTech/rp-companion/internal/core/quickphrases"
)

// ---------------------------------------------------------------------------
// Core service interfaces (abstracted for testability)
// ---------------------------------------------------------------------------

// ConfigStore abstracts the config service.
type ConfigStore interface {
	GetConfig() config.AppConfig
	UpdateConfig(func(cfg *config.AppConfig)) error
}

// LLMClient abstracts the LLM translation client.
type LLMClient interface {
	Translate(ctx context.Context, systemPrompt, userMessage string) (string, error)
}

// CharacterStore abstracts the character service.
type CharacterStore interface {
	Create(c characters.Character) (int64, error)
	GetAll() ([]characters.Character, error)
	GetByID(id int64) (characters.Character, error)
	Update(c characters.Character) error
	Delete(id int64) error
	AddVoiceExample(charID int64, before, after string) (int64, error)
	RemoveVoiceExample(id int64) error
	UpdateVoiceExample(id int64, before, after string) error
	DeleteVoiceExamplesByCharacter(charID int64) error
	GenerateVoiceExamples(char characters.Character) ([]characters.VoiceExample, error)
	SetLLMClient(c characters.LLMClient)
}

// QuickPhraseStore abstracts the quick phrase service.
type QuickPhraseStore interface {
	ListByCharacter(charID int64) ([]quickphrases.QuickPhrase, error)
	Create(qp quickphrases.QuickPhrase) (int64, error)
	Update(qp quickphrases.QuickPhrase) error
	Delete(id int64) error
}

// HistoryStore abstracts the translation history service.
type HistoryStore interface {
	Add(entry history.Translation) (int64, error)
	Recent(limit int) ([]history.Translation, error)
	ClearAll() error
}

// ClipboardManager abstracts OS clipboard operations.
// Only SetText is needed — the bridge never reads the clipboard.
type ClipboardManager interface {
	SetText(text string) error
}

// ---------------------------------------------------------------------------
// AppService
// ---------------------------------------------------------------------------

// AppService is registered with Wails v3 via application.NewService(...).
// Keep business logic in internal/core/ and map results into explicit DTOs here.
type AppService struct {
	configStore      ConfigStore
	llmClient        LLMClient
	charStore        CharacterStore
	qpStore          QuickPhraseStore
	histStore        HistoryStore
	clipboardMgr     ClipboardManager
	app              *application.App // set via SetApp for window creation
	llmClientFactory func(llm.ClientConfig) LLMClient
	llmMu            sync.RWMutex
	hotkeyBinder     HotkeyBinder
	hotkeyMu         sync.RWMutex
	overlayCtrl      OverlayController
	overlayMu        sync.RWMutex
	windowPinner     WindowPinner
	pinMu            sync.RWMutex // guards the windowPinner field
	pinOpMu          sync.Mutex   // serializes whole pin operations (read → apply → persist → rollback)
	version          string       // set via SetVersion for build-time injection
}

// NewAppService creates a fully wired AppService with all core services.
func NewAppService(configStore ConfigStore, llmClient LLMClient, charStore CharacterStore, qpStore QuickPhraseStore, histStore HistoryStore, clipboardMgr ClipboardManager) *AppService {
	return &AppService{
		configStore:  configStore,
		llmClient:    llmClient,
		charStore:    charStore,
		qpStore:      qpStore,
		histStore:    histStore,
		clipboardMgr: clipboardMgr,
	}
}

// NewAppServiceWithConfig creates a settings-only AppService.
// Deprecated: use NewAppService for full functionality.
func NewAppServiceWithConfig(configStore ConfigStore) *AppService {
	return &AppService{configStore: configStore}
}

// SetApp stores the Wails app reference for window creation.
// Exported for internal wiring; not intended for TypeScript binding.
func (s *AppService) SetApp(app *application.App) {
	s.app = app
}

// SetLLMClientFactory registers a factory used to rebuild the LLM client when
// settings change. Without a factory, UpdateSettings will NOT rebuild the client
// (preserving the existing static-client behavior for tests).
func (s *AppService) SetLLMClientFactory(fn func(llm.ClientConfig) LLMClient) {
	s.llmMu.Lock()
	defer s.llmMu.Unlock()
	s.llmClientFactory = fn
}

// HotkeyBinder re-registers the global hotkey at runtime.
type HotkeyBinder interface {
	Bind(combo string) error
	// Current returns the combo actually registered, or "" if none is.
	Current() string
}

// SetHotkeyBinder registers the binder used to apply hotkey changes live.
// Without a binder, UpdateSettings only persists the hotkey.
//
//wails:ignore
func (s *AppService) SetHotkeyBinder(b HotkeyBinder) {
	s.hotkeyMu.Lock()
	defer s.hotkeyMu.Unlock()
	s.hotkeyBinder = b
}

// OverlayController drives overlay mode at runtime.
type OverlayController interface {
	SetEnabled(on bool) error
	Dismiss()
	State() overlay.State
}

// SetOverlayController registers the controller used to apply overlay mode
// live and to serve DismissOverlay/GetOverlayState. Without one, UpdateSettings
// only persists the setting.
//
//wails:ignore
func (s *AppService) SetOverlayController(c OverlayController) {
	s.overlayMu.Lock()
	defer s.overlayMu.Unlock()
	s.overlayCtrl = c
}

func (s *AppService) overlayController() OverlayController {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	return s.overlayCtrl
}

// DismissOverlay fades an interactive overlay back to passive and hands focus
// back to the game. It is a no-op when overlay mode is off or not wired.
func (s *AppService) DismissOverlay() error {
	if c := s.overlayController(); c != nil {
		c.Dismiss()
	}
	return nil
}

// GetOverlayState returns "off", "passive" or "interactive".
func (s *AppService) GetOverlayState() (string, error) {
	c := s.overlayController()
	if c == nil {
		return string(overlay.StateOff), nil
	}
	return string(c.State()), nil
}

// WindowPinner toggles the main window's always-on-top state at runtime.
// Implementations also pin any open Settings/Character child windows, so
// those windows open top-most while the pin is on.
type WindowPinner interface {
	SetAlwaysOnTop(enabled bool) error
}

// SetWindowPinner registers the pinner used to apply always-on-top changes live.
// Without a pinner, SetAlwaysOnTop and UpdateSettings only persist the value.
//
//wails:ignore
func (s *AppService) SetWindowPinner(p WindowPinner) {
	s.pinMu.Lock()
	defer s.pinMu.Unlock()
	s.windowPinner = p
}

// applyPin sets the window pin to enabled and returns an undo func that puts it
// back to prev (the value saved in config). The caller must hold pinOpMu.
// A nil pinner is a no-op with a no-op undo. Undo failures are logged, not
// returned: rollback is best-effort.
func applyPin(pinner WindowPinner, enabled, prev bool) (undo func(), err error) {
	if pinner == nil {
		return func() {}, nil
	}
	if err := pinner.SetAlwaysOnTop(enabled); err != nil {
		return nil, fmt.Errorf("apply always-on-top: %w", err)
	}
	return func() {
		if err := pinner.SetAlwaysOnTop(prev); err != nil {
			slog.Warn("could not roll back always-on-top", "want", prev, "err", err)
		}
	}, nil
}

// SetAlwaysOnTop applies the pin to the main window (and, via the pinner, any
// open Settings/Character child windows), then persists it. If the window can't
// be changed nothing is saved; if saving fails the window is put back. Pin
// operations are serialized so concurrent calls can't interleave.
func (s *AppService) SetAlwaysOnTop(enabled bool) error {
	if s.configStore == nil {
		return fmt.Errorf("bridge: config store not wired")
	}
	s.pinOpMu.Lock()
	defer s.pinOpMu.Unlock()

	s.pinMu.RLock()
	pinner := s.windowPinner
	s.pinMu.RUnlock()
	prev := s.configStore.GetConfig().AlwaysOnTop
	undo, err := applyPin(pinner, enabled, prev)
	if err != nil {
		return err
	}
	if err := s.configStore.UpdateConfig(func(cfg *config.AppConfig) {
		cfg.AlwaysOnTop = enabled
	}); err != nil {
		undo()
		return err
	}
	return nil
}

// SetVersion stores the build-time version string.
// Exported for internal wiring in main.go; not intended for TypeScript binding.
func (s *AppService) SetVersion(v string) {
	s.version = v
}

// GetVersion returns the build-time version string.
func (s *AppService) GetVersion() string {
	return s.version
}

// Window names for the child windows; main.go uses them to look the windows up.
const (
	SettingsWindowName        = "rp-companion-settings"
	CharacterEditorWindowName = "rp-companion-character-editor"
)

// childWindowOptions builds the options for a Settings/Character window.
// alwaysOnTop makes the window open top-most so it isn't hidden behind a
// pinned main window.
func childWindowOptions(name, title, url string, w, h, minW, minH int, alwaysOnTop bool) application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Name:        name,
		Title:       title,
		Width:       w,
		Height:      h,
		MinWidth:    minW,
		MinHeight:   minH,
		URL:         url,
		Frameless:   false,
		AlwaysOnTop: alwaysOnTop,
	}
}

// pinnedNow reports whether a new child window should open top-most: the
// user's saved pin, or overlay mode being on (the overlay is top-most, so a
// non-top-most child would open behind it). It deliberately does not take
// pinOpMu: a pin operation may be waiting on the UI thread, and holding that
// lock here could stall window creation. The controller's State is lock-free.
func (s *AppService) pinnedNow() bool {
	if s.configStore != nil && s.configStore.GetConfig().AlwaysOnTop {
		return true
	}
	ctrl := s.overlayController()
	return ctrl != nil && ctrl.State() != overlay.StateOff
}

// OpenSettingsWindow opens the settings UI in a separate window.
func (s *AppService) OpenSettingsWindow() error {
	if s.app == nil {
		return fmt.Errorf("bridge: app reference not set — call SetApp first")
	}
	if application.System.IsServer() {
		return fmt.Errorf("bridge: cannot open settings window in server mode")
	}
	// If the settings window already exists, show and focus it.
	if win, ok := s.app.Window.GetByName(SettingsWindowName); ok {
		win.Show()
		win.Focus()
		return nil
	}
	s.app.Window.NewWithOptions(childWindowOptions(SettingsWindowName,
		"RP Companion — Settings", "/?window=settings", 540, 700, 420, 500, s.pinnedNow()))
	return nil
}

// CloseSettingsWindow closes the settings window if it exists.
func (s *AppService) CloseSettingsWindow() {
	if s.app == nil {
		return
	}
	if win, ok := s.app.Window.GetByName(SettingsWindowName); ok {
		win.Close()
	}
}

// OpenCharacterEditor opens the character editor UI in a separate window.
func (s *AppService) OpenCharacterEditor(characterID int64) error {
	if s.app == nil {
		return fmt.Errorf("bridge: app reference not set — call SetApp first")
	}
	if application.System.IsServer() {
		return fmt.Errorf("bridge: cannot open character editor window in server mode")
	}
	// If the character editor window already exists, show and focus it.
	if win, ok := s.app.Window.GetByName(CharacterEditorWindowName); ok {
		win.Show()
		win.Focus()
		return nil
	}
	title := "Create Character"
	if characterID != 0 {
		title = "Edit Character"
	}
	s.app.Window.NewWithOptions(childWindowOptions(CharacterEditorWindowName,
		title, fmt.Sprintf("/?window=character&id=%d", characterID), 560, 720, 450, 500, s.pinnedNow()))
	return nil
}

// CloseCharacterEditor closes the character editor window if it exists.
func (s *AppService) CloseCharacterEditor() {
	if s.app == nil {
		return
	}
	if win, ok := s.app.Window.GetByName(CharacterEditorWindowName); ok {
		win.Close()
	}
}

// GetSettings returns the current app configuration as a DTO.
// The bridge transforms core/config.AppConfig → SettingsDTO with camelCase JSON tags.
func (s *AppService) GetSettings() (SettingsDTO, error) {
	if s.configStore == nil {
		return SettingsDTO{}, nil
	}
	cfg := s.configStore.GetConfig()
	return SettingsDTO{
		APIBaseURL: cfg.APIBaseURL,
		AutoStart:  cfg.AutoStart,
		LogLevel:   cfg.LogLevel,

		LLMProvider:    cfg.LLMProvider,
		LLMBaseURL:     cfg.LLMBaseURL,
		LLMAPIKey:      cfg.LLMAPIKey,
		LLMModel:       cfg.LLMModel,
		LLMTemperature: cfg.LLMTemperature,
		LLMMaxTokens:   cfg.LLMMaxTokens,
		Hotkey:         effectiveHotkey(cfg.Hotkey),
		AlwaysOnTop:    cfg.AlwaysOnTop,
		OverlayMode:    cfg.OverlayMode,
	}, nil
}

// effectiveHotkey maps an empty or whitespace-only hotkey to the default
// hotkey, which is what the app actually registers in that case.
func effectiveHotkey(h string) string {
	if strings.TrimSpace(h) == "" {
		return config.DefaultConfig().Hotkey
	}
	return h
}

// validLogLevels are the allowed log level strings.
var validLogLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}

// UpdateSettings applies configuration changes from the UI and persists them.
func (s *AppService) UpdateSettings(dto SettingsDTO) error {
	// Validate log level before persisting.
	if dto.LogLevel != "" && !validLogLevels[dto.LogLevel] {
		return fmt.Errorf("invalid log level %q: must be one of debug, info, warn, error", dto.LogLevel)
	}
	// Validate API base URL is non-empty if provided.
	if dto.APIBaseURL != "" && !strings.HasPrefix(dto.APIBaseURL, "http") {
		return fmt.Errorf("invalid API base URL %q: must start with http:// or https://", dto.APIBaseURL)
	}
	// Validate LLM base URL if provided.
	if dto.LLMBaseURL != "" && !strings.HasPrefix(dto.LLMBaseURL, "http") {
		return fmt.Errorf("invalid LLM base URL %q: must start with http:// or https://", dto.LLMBaseURL)
	}
	// Validate LLM temperature range (0.0–2.0).
	if dto.LLMTemperature != 0 && (dto.LLMTemperature < 0.0 || dto.LLMTemperature > 2.0) {
		return fmt.Errorf("invalid LLM temperature %f: must be between 0.0 and 2.0", dto.LLMTemperature)
	}
	// Validate LLM max tokens.
	if dto.LLMMaxTokens != 0 && dto.LLMMaxTokens < 1 {
		return fmt.Errorf("invalid LLM max tokens %d: must be > 0", dto.LLMMaxTokens)
	}
	if s.configStore == nil {
		return fmt.Errorf("bridge: config store not wired; use NewAppServiceWithConfig to enable settings")
	}

	// Apply the hotkey live before persisting. Compare against what the binder
	// actually holds rather than the stored config, so a hotkey that failed to
	// register at startup is retried when the same value is saved again.
	// Only a hotkey the user just changed aborts the save on failure; retrying
	// an unchanged one is best-effort so it never blocks other settings.
	// An empty hotkey means "use the default": it is normalized to the default
	// first and then bound and persisted like any other hotkey.
	dto.Hotkey = effectiveHotkey(dto.Hotkey)
	s.hotkeyMu.RLock()
	binder := s.hotkeyBinder
	s.hotkeyMu.RUnlock()
	var oldHotkey string
	if binder != nil {
		oldHotkey = binder.Current()
	}
	rebound := binder != nil && dto.Hotkey != oldHotkey
	if rebound {
		if err := binder.Bind(dto.Hotkey); err != nil {
			if dto.Hotkey != effectiveHotkey(s.configStore.GetConfig().Hotkey) {
				return err
			}
			slog.Warn("hotkey still could not be registered", "hotkey", dto.Hotkey, "err", err)
			rebound = false
		}
	}

	// Apply always-on-top live when it changed. A failure aborts the whole save
	// and undoes the hotkey rebind so nothing is left half-applied. The pin
	// lock is held through persisting so a concurrent SetAlwaysOnTop can't
	// interleave with this apply/rollback.
	rollbackHotkey := func() {
		if rebound && oldHotkey != "" {
			if err := binder.Bind(oldHotkey); err != nil {
				slog.Warn("could not roll back hotkey", "hotkey", oldHotkey, "err", err)
			}
		}
	}
	s.pinOpMu.Lock()
	defer s.pinOpMu.Unlock()
	s.pinMu.RLock()
	pinner := s.windowPinner
	s.pinMu.RUnlock()
	oldPin := s.configStore.GetConfig().AlwaysOnTop
	undoPin := func() {}
	if dto.AlwaysOnTop != oldPin {
		var err error
		if undoPin, err = applyPin(pinner, dto.AlwaysOnTop, oldPin); err != nil {
			rollbackHotkey()
			return err
		}
	}

	if err := s.configStore.UpdateConfig(func(cfg *config.AppConfig) {
		cfg.APIBaseURL = dto.APIBaseURL
		cfg.AutoStart = dto.AutoStart
		cfg.LogLevel = dto.LogLevel
		cfg.LLMProvider = dto.LLMProvider
		cfg.LLMBaseURL = dto.LLMBaseURL
		cfg.LLMAPIKey = dto.LLMAPIKey
		cfg.LLMModel = dto.LLMModel
		cfg.LLMTemperature = dto.LLMTemperature
		cfg.LLMMaxTokens = dto.LLMMaxTokens
		cfg.Hotkey = dto.Hotkey
		cfg.AlwaysOnTop = dto.AlwaysOnTop
		cfg.OverlayMode = dto.OverlayMode
	}); err != nil {
		rollbackHotkey()
		undoPin()
		return err
	}
	slog.Debug("settings updated", "logLevel", dto.LogLevel)

	// Rebuild LLM client when factory is registered.
	s.llmMu.RLock()
	factory := s.llmClientFactory
	s.llmMu.RUnlock()

	if factory != nil {
		cfg := s.configStore.GetConfig()
		newClient := factory(llm.ClientConfig{
			BaseURL:     cfg.LLMBaseURL,
			APIKey:      cfg.LLMAPIKey,
			Model:       cfg.LLMModel,
			Temperature: cfg.LLMTemperature,
			MaxTokens:   cfg.LLMMaxTokens,
		})
		s.llmMu.Lock()
		s.llmClient = newClient
		s.llmMu.Unlock()
		if s.charStore != nil {
			s.charStore.SetLLMClient(newClient)
		}
		slog.Debug("LLM client rebuilt after settings change",
			"model", cfg.LLMModel,
			"baseURL", cfg.LLMBaseURL,
		)
	}

	// Apply overlay mode last so a failure never skips the rebuild above. The
	// setting stays saved on failure; the next launch (or the next save)
	// retries. Compare with the controller's actual state, not the old config
	// value, so re-saving after a failed enable tries again.
	if ctrl := s.overlayController(); ctrl != nil {
		if active := ctrl.State() != overlay.StateOff; dto.OverlayMode != active {
			if err := ctrl.SetEnabled(dto.OverlayMode); err != nil {
				return fmt.Errorf("settings saved, but overlay mode could not be applied: %w", err)
			}
		}
	}

	return nil
}

// ---------------------------------------------------------------------------
// Characters
// ---------------------------------------------------------------------------

// GetCharacters returns all characters with their voice examples.
func (s *AppService) GetCharacters() ([]CharacterDTO, error) {
	if s.charStore == nil {
		return nil, fmt.Errorf("bridge: character store not wired")
	}
	chars, err := s.charStore.GetAll()
	if err != nil {
		return nil, err
	}
	dtos := make([]CharacterDTO, len(chars))
	for i, c := range chars {
		dtos[i] = characterToDTO(c)
	}
	return dtos, nil
}

// CreateCharacter creates a new character from the given DTO and returns it with its assigned ID.
// Voice examples attached to the DTO are persisted after the character row is created.
func (s *AppService) CreateCharacter(dto CharacterDTO) (CharacterDTO, error) {
	if s.charStore == nil {
		return CharacterDTO{}, fmt.Errorf("bridge: character store not wired")
	}
	c := dtoToCharacter(dto)
	id, err := s.charStore.Create(c)
	if err != nil {
		return CharacterDTO{}, fmt.Errorf("create character: %w", err)
	}
	dto.ID = id
	// Persist voice examples included in the DTO.
	for _, ve := range dto.VoiceExamples {
		veID, addErr := s.charStore.AddVoiceExample(id, ve.BeforeText, ve.AfterText)
		if addErr != nil {
			return CharacterDTO{}, fmt.Errorf("create character: add voice example: %w", addErr)
		}
		ve.ID = veID
	}
	return dto, nil
}

// UpdateCharacter updates an existing character's core fields.
// Voice examples are managed individually through AddVoiceExample,
// RemoveVoiceExample, and UpdateVoiceExample — they are NOT reconciled
// here because the delete+reinsert pattern is non-transactional and
// would risk data loss on partial failure.
func (s *AppService) UpdateCharacter(dto CharacterDTO) error {
	if s.charStore == nil {
		return fmt.Errorf("bridge: character store not wired")
	}
	c := dtoToCharacter(dto)
	return s.charStore.Update(c)
}

// DeleteCharacter removes a character and its associated voice examples and quick phrases.
func (s *AppService) DeleteCharacter(id int64) error {
	if s.charStore == nil {
		return fmt.Errorf("bridge: character store not wired")
	}
	return s.charStore.Delete(id)
}

// ---------------------------------------------------------------------------
// Voice Examples
// ---------------------------------------------------------------------------

// AddVoiceExample creates a new voice example for a character.
func (s *AppService) AddVoiceExample(characterID int64, before, after string) (VoiceExampleDTO, error) {
	if s.charStore == nil {
		return VoiceExampleDTO{}, fmt.Errorf("bridge: character store not wired")
	}
	id, err := s.charStore.AddVoiceExample(characterID, before, after)
	if err != nil {
		return VoiceExampleDTO{}, err
	}
	return VoiceExampleDTO{ID: id, BeforeText: before, AfterText: after}, nil
}

// RemoveVoiceExample deletes a voice example by its ID.
func (s *AppService) RemoveVoiceExample(id int64) error {
	if s.charStore == nil {
		return fmt.Errorf("bridge: character store not wired")
	}
	return s.charStore.RemoveVoiceExample(id)
}

// UpdateVoiceExample updates the before/after text of an existing voice example.
func (s *AppService) UpdateVoiceExample(id int64, before, after string) error {
	if s.charStore == nil {
		return fmt.Errorf("bridge: character store not wired")
	}
	return s.charStore.UpdateVoiceExample(id, before, after)
}

// GenerateVoiceExamples calls the LLM to auto-generate voice examples for a character.
func (s *AppService) GenerateVoiceExamples(characterID int64) (GenerateExamplesResultDTO, error) {
	if s.charStore == nil {
		return GenerateExamplesResultDTO{}, fmt.Errorf("bridge: character store not wired")
	}
	char, err := s.charStore.GetByID(characterID)
	if err != nil {
		return GenerateExamplesResultDTO{}, fmt.Errorf("generate voice examples: %w", err)
	}
	examples, err := s.charStore.GenerateVoiceExamples(char)
	if err != nil {
		return GenerateExamplesResultDTO{}, fmt.Errorf("generate voice examples: %w", err)
	}
	dtos := make([]VoiceExampleDTO, len(examples))
	for i, ve := range examples {
		dtos[i] = VoiceExampleDTO{
			ID:         ve.ID,
			BeforeText: ve.BeforeText,
			AfterText:  ve.AfterText,
		}
	}
	return GenerateExamplesResultDTO{Examples: dtos}, nil
}

// GenerateVoiceExamplesFromProfile generates voice examples from character
// profile fields without requiring a persisted character. This allows the UI
// to generate examples before the character is saved.
func (s *AppService) GenerateVoiceExamplesFromProfile(
	name, race, class, backstory, notes string,
) (GenerateExamplesResultDTO, error) {
	if s.charStore == nil {
		return GenerateExamplesResultDTO{}, fmt.Errorf("bridge: character store not wired")
	}
	c := characters.Character{
		Name:      name,
		Race:      race,
		Class:     class,
		Backstory: backstory,
		Notes:     notes,
	}
	examples, err := s.charStore.GenerateVoiceExamples(c)
	if err != nil {
		return GenerateExamplesResultDTO{}, fmt.Errorf("generate voice examples from profile: %w", err)
	}
	dtos := make([]VoiceExampleDTO, len(examples))
	for i, ve := range examples {
		dtos[i] = VoiceExampleDTO{
			ID:         ve.ID,
			BeforeText: ve.BeforeText,
			AfterText:  ve.AfterText,
		}
	}
	return GenerateExamplesResultDTO{Examples: dtos}, nil
}

// ---------------------------------------------------------------------------
// Translation
// ---------------------------------------------------------------------------

// emote prefixes that trigger emote mode.
var emotePrefixes = []string{"/em ", "/e ", "/me "}

// detectEmote checks if the message starts with an emote prefix and returns
// the message with the prefix stripped.
func detectEmote(message string) (string, bool) {
	lower := strings.ToLower(message)
	for _, prefix := range emotePrefixes {
		if strings.HasPrefix(lower, prefix) {
			return message[len(prefix):], true
		}
	}
	return message, false
}

// emoteBody trims s and strips one leading emote command ("/em", "/e", "/me",
// case-insensitive) when it is followed by whitespace or the end of the
// string. Words that merely start with a command (e.g. "/emotes") are kept.
// LLM output may already carry a prefix copied from voice examples.
func emoteBody(s string) string {
	s = strings.TrimSpace(s)
	for _, prefix := range emotePrefixes {
		cmd := strings.TrimSpace(prefix)
		if len(s) < len(cmd) || !strings.EqualFold(s[:len(cmd)], cmd) {
			continue
		}
		rest := s[len(cmd):]
		if rest == "" {
			return ""
		}
		if r, _ := utf8.DecodeRuneInString(rest); unicode.IsSpace(r) {
			return strings.TrimSpace(rest)
		}
	}
	return s
}

// ensureEmotePrefix returns s with exactly one leading "/em ".
func ensureEmotePrefix(s string) string {
	return "/em " + emoteBody(s)
}

// buildTranslateSystemPrompt constructs the system prompt for translation.
// The prompt makes the model embody the character directly (not translate FOR them)
// to avoid self-referencing and third-person framing. Emote mode adds a comprehensive
// instruction block with examples that prevent common failure modes (%t confusion,
// dialogue-in-emote, parenthetical actions).
func buildTranslateSystemPrompt(c characters.Character, isEmote bool) string {
	var sb strings.Builder

	// Identity — the model IS the character, not a translator for them.
	sb.WriteString(c.Name)
	sb.WriteString(", a ")
	sb.WriteString(c.Race)
	sb.WriteString(" ")
	sb.WriteString(c.Class)
	sb.WriteString(".\n")

	// Backstory — character depth, framed as context for voice.
	if c.Backstory != "" {
		sb.WriteString("Backstory: ")
		sb.WriteString(c.Backstory)
		sb.WriteString("\n")
	}

	// Voice examples — the primary voice template.
	if len(c.VoiceExamples) > 0 {
		sb.WriteString("\nYou talk like this:\n")
		for _, ve := range c.VoiceExamples {
			sb.WriteString(ve.BeforeText)
			sb.WriteString(" -> ")
			sb.WriteString(ve.AfterText)
			sb.WriteString("\n")
		}
	}

	// Notes — positioned AFTER voice examples and framed as active behavioral
	// directives so the LLM treats them as instructions to follow, not passive
	// metadata. Voice examples still define the baseline voice; notes can
	// override or refine that baseline.
	hasNotes := c.Notes != ""
	if hasNotes {
		sb.WriteString("\nNotes — follow these behavioral rules in every translation:\n")
		sb.WriteString(c.Notes)
		sb.WriteString("\n")
	}

	// Core translation instruction: rewrite, don't reply.
	sb.WriteString("\nRewrite messages into your voice — do NOT reply or answer them.\n")
	sb.WriteString("You are a translator, not a conversation partner. Only change the\n")
	sb.WriteString("wording and style; the meaning, facts, and intent stay exactly the\n")
	sb.WriteString("same. Keep it short, like real WoW chat. Game codes\n")
	sb.WriteString("(%t, %f, %n) pass through unchanged.")
	if hasNotes {
		sb.WriteString(" When the notes above specify how you should talk or what to\n")
		sb.WriteString("reference, follow them — they override any conflicting patterns in the voice examples.")
	}

	// Emote mode: comprehensive instruction block with examples and anti-patterns.
	if isEmote {
		sb.WriteString("\n\n")
		sb.WriteString("EMOTE MODE: The text below describes an ACTION the character is performing, ")
		sb.WriteString("not speech. Rewrite it as a single line of third-person /em narrative -- ")
		sb.WriteString("physical description, not dialogue. The character is the actor; %t is the ")
		sb.WriteString("target, never the actor. Write in the character's voice and tone. ")
		sb.WriteString("No quotes, no 'says,' no '(He does X)' parentheticals. ")
		sb.WriteString("Game codes (%t, %f, %n) pass through unchanged.\n")
		sb.WriteString("\n")
		sb.WriteString("Examples of how to rewrite actions:\n")
		sb.WriteString("\"flips out\" -> \"whirls around, eyes blazing with fury.\"\n")
		sb.WriteString("\"insults %t\" -> \"fixes %t with a withering stare.\"\n")
		sb.WriteString("\"combs fingers through %t's hair\" -> \"gently runs their fingers through %t's hair.\"\n")
		sb.WriteString("\"sits down\" -> \"settles into a seat with a quiet sigh.\"")
	}

	return sb.String()
}

// Translate translates a message through the LLM using the character's voice profile.
// If the message starts with /em, /e, or /me, emote mode is enabled.
func (s *AppService) Translate(characterID int64, message string) (TranslateResultDTO, error) {
	s.llmMu.RLock()
	client := s.llmClient
	s.llmMu.RUnlock()

	if client == nil {
		return TranslateResultDTO{}, fmt.Errorf("bridge: LLM client not wired")
	}
	if s.charStore == nil {
		return TranslateResultDTO{}, fmt.Errorf("bridge: character store not wired")
	}

	char, err := s.charStore.GetByID(characterID)
	if err != nil {
		return TranslateResultDTO{}, fmt.Errorf("translate: %w", err)
	}

	userMessage, isEmote := detectEmote(message)
	systemPrompt := buildTranslateSystemPrompt(char, isEmote)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	translated, err := client.Translate(ctx, systemPrompt, userMessage)
	if err != nil {
		return TranslateResultDTO{}, fmt.Errorf("translate: %w", err)
	}

	if isEmote {
		translated = ensureEmotePrefix(translated)
	}

	// Copy to clipboard so the user can paste immediately (best-effort).
	if s.clipboardMgr != nil {
		if err := s.clipboardMgr.SetText(translated); err != nil {
			slog.Warn("failed to copy translation to clipboard", "err", err)
		}
	}

	// Save to history (best-effort; don't fail the translation on history error).
	if s.histStore != nil {
		entry := history.Translation{
			CharacterID:    &characterID,
			OriginalText:   userMessage,
			TranslatedText: translated,
		}
		if _, err := s.histStore.Add(entry); err != nil {
			slog.Warn("failed to save translation history", "err", err)
		}
	}

	return TranslateResultDTO{
		TranslatedText: translated,
		IsEmote:        isEmote,
	}, nil
}

// GenerateVoiceExampleAfter asks the LLM to suggest an "after" text for a voice
// example's "before", using the given (possibly unsaved) character profile and
// its existing voice examples. It persists nothing: no history, no clipboard.
func (s *AppService) GenerateVoiceExampleAfter(character CharacterDTO, before string) (string, error) {
	before = strings.TrimSpace(before)
	if before == "" {
		return "", fmt.Errorf("generate voice example after: before text is required")
	}

	s.llmMu.RLock()
	client := s.llmClient
	s.llmMu.RUnlock()

	if client == nil {
		return "", fmt.Errorf("bridge: LLM client not wired")
	}

	char := dtoToCharacter(character)
	for _, ve := range character.VoiceExamples {
		if strings.TrimSpace(ve.BeforeText) == "" || strings.TrimSpace(ve.AfterText) == "" {
			continue
		}
		char.VoiceExamples = append(char.VoiceExamples, characters.VoiceExample{
			ID:         ve.ID,
			BeforeText: ve.BeforeText,
			AfterText:  ve.AfterText,
		})
	}

	userMessage, isEmote := detectEmote(before)
	systemPrompt := buildTranslateSystemPrompt(char, isEmote)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	suggestion, err := client.Translate(ctx, systemPrompt, userMessage)
	if err != nil {
		return "", fmt.Errorf("generate voice example after: %w", err)
	}

	if isEmote {
		suggestion = emoteBody(suggestion)
	} else {
		suggestion = strings.TrimSpace(suggestion)
	}
	if suggestion == "" {
		return "", fmt.Errorf("generate voice example after: empty suggestion")
	}
	if isEmote {
		suggestion = "/em " + suggestion
	}
	return suggestion, nil
}

// ---------------------------------------------------------------------------
// Quick Phrases
// ---------------------------------------------------------------------------

// GetQuickPhrases returns all quick phrases for a character.
func (s *AppService) GetQuickPhrases(characterID int64) ([]QuickPhraseDTO, error) {
	if s.qpStore == nil {
		return nil, fmt.Errorf("bridge: quick phrase store not wired")
	}
	phrases, err := s.qpStore.ListByCharacter(characterID)
	if err != nil {
		return nil, err
	}
	dtos := make([]QuickPhraseDTO, len(phrases))
	for i, qp := range phrases {
		dtos[i] = qpToDTO(qp)
	}
	return dtos, nil
}

// CreateQuickPhrase creates a new quick phrase and returns it with its assigned ID.
func (s *AppService) CreateQuickPhrase(dto QuickPhraseDTO) (QuickPhraseDTO, error) {
	if s.qpStore == nil {
		return QuickPhraseDTO{}, fmt.Errorf("bridge: quick phrase store not wired")
	}
	qp := dtoToQP(dto)
	id, err := s.qpStore.Create(qp)
	if err != nil {
		return QuickPhraseDTO{}, fmt.Errorf("create quick phrase: %w", err)
	}
	dto.ID = id
	return dto, nil
}

// UpdateQuickPhrase updates an existing quick phrase.
func (s *AppService) UpdateQuickPhrase(dto QuickPhraseDTO) error {
	if s.qpStore == nil {
		return fmt.Errorf("bridge: quick phrase store not wired")
	}
	return s.qpStore.Update(dtoToQP(dto))
}

// DeleteQuickPhrase deletes a quick phrase by its ID.
func (s *AppService) DeleteQuickPhrase(id int64) error {
	if s.qpStore == nil {
		return fmt.Errorf("bridge: quick phrase store not wired")
	}
	return s.qpStore.Delete(id)
}

// ---------------------------------------------------------------------------
// History
// ---------------------------------------------------------------------------

// GetHistory returns recent translation history entries (default limit 50).
func (s *AppService) GetHistory() ([]TranslationDTO, error) {
	if s.histStore == nil {
		return nil, fmt.Errorf("bridge: history store not wired")
	}
	entries, err := s.histStore.Recent(50)
	if err != nil {
		return nil, err
	}
	dtos := make([]TranslationDTO, len(entries))
	for i, e := range entries {
		dtos[i] = translationToDTO(e)
	}
	return dtos, nil
}

// ClearHistory deletes all translation history entries.
func (s *AppService) ClearHistory() error {
	if s.histStore == nil {
		return fmt.Errorf("bridge: history store not wired")
	}
	return s.histStore.ClearAll()
}

// ---------------------------------------------------------------------------
// DTO mapping helpers
// ---------------------------------------------------------------------------

func characterToDTO(c characters.Character) CharacterDTO {
	dto := CharacterDTO{
		ID:        c.ID,
		Name:      c.Name,
		Race:      c.Race,
		Class:     c.Class,
		Backstory: c.Backstory,
		Notes:     c.Notes,
	}
	if len(c.VoiceExamples) > 0 {
		dto.VoiceExamples = make([]VoiceExampleDTO, len(c.VoiceExamples))
		for i, ve := range c.VoiceExamples {
			dto.VoiceExamples[i] = VoiceExampleDTO{
				ID:         ve.ID,
				BeforeText: ve.BeforeText,
				AfterText:  ve.AfterText,
			}
		}
	}
	return dto
}

func dtoToCharacter(dto CharacterDTO) characters.Character {
	return characters.Character{
		ID:        dto.ID,
		Name:      dto.Name,
		Race:      dto.Race,
		Class:     dto.Class,
		Backstory: dto.Backstory,
		Notes:     dto.Notes,
	}
}

func qpToDTO(qp quickphrases.QuickPhrase) QuickPhraseDTO {
	return QuickPhraseDTO{
		ID:          qp.ID,
		CharacterID: qp.CharacterID,
		Label:       qp.Label,
		Phrase:      qp.Phrase,
		SortOrder:   qp.SortOrder,
	}
}

func dtoToQP(dto QuickPhraseDTO) quickphrases.QuickPhrase {
	return quickphrases.QuickPhrase{
		ID:          dto.ID,
		CharacterID: dto.CharacterID,
		Label:       dto.Label,
		Phrase:      dto.Phrase,
		SortOrder:   dto.SortOrder,
	}
}

func translationToDTO(t history.Translation) TranslationDTO {
	return TranslationDTO{
		ID:             t.ID,
		CharacterID:    t.CharacterID,
		CharacterName:  t.CharacterName,
		OriginalText:   t.OriginalText,
		TranslatedText: t.TranslatedText,
		CreatedAt:      t.CreatedAt.Format(time.RFC3339),
	}
}
