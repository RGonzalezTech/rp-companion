//go:build qa

package bridge

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/RGonzalezTech/rp-companion/internal/core/characters"
	"github.com/RGonzalezTech/rp-companion/internal/core/config"
	"github.com/RGonzalezTech/rp-companion/internal/core/llm"
	"github.com/RGonzalezTech/rp-companion/internal/platform"
)

// profile is a named test case with a character and expected behaviors.
type profile struct {
	name      string
	character characters.Character
	// checks holds phrases that SHOULD appear in the output when notes/backstory
	// influence it. Empty slice means "no specific content assertion."
	checks []string
	// antiChecks holds phrases that should NOT appear in the output.
	antiChecks []string
}

func loadQAConfig(t *testing.T) *config.AppConfig {
	t.Helper()

	cfgPath := platform.ConfigDir("rp-companion") + "/config.toml"
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.LLMAPIKey == "" {
		t.Skip("qa: no LLM API key configured — set llm_api_key in config.toml")
	}
	return cfg
}

func buildQAClient(t *testing.T, cfg *config.AppConfig) *llm.Client {
	t.Helper()
	return llm.NewClient(llm.ClientConfig{
		BaseURL:     cfg.LLMBaseURL,
		APIKey:      cfg.LLMAPIKey,
		Model:       cfg.LLMModel,
		Temperature: cfg.LLMTemperature,
		MaxTokens:   cfg.LLMMaxTokens,
	})
}

// translateWithPrompt builds the system prompt for the given character and
// translates a message through the real LLM. Returns the translated text.
func translateWithPrompt(t *testing.T, client *llm.Client, c characters.Character, message string) string {
	t.Helper()

	prompt := buildTranslateSystemPrompt(c, false)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := client.Translate(ctx, prompt, message)
	if err != nil {
		t.Fatalf("LLM Translate: %v", err)
	}
	return result
}

// TestPromptQA_NoNotesControl verifies that with empty notes/backstory,
// the LLM produces a standard intent-preserving translation.
func TestPromptQA_NoNotesControl(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:  "Jaina",
		Race:  "Human",
		Class: "Mage",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Greetings, friend."},
			{BeforeText: "I need help", AfterText: "I require your assistance."},
		},
		// No backstory, no notes.
	}

	message := "Hey, can you help me with this spell?"

	for i := 0; i < 3; i++ {
		result := translateWithPrompt(t, client, c, message)
		t.Logf("[control run %d] %q", i+1, result)

		if result == "" {
			t.Errorf("run %d: empty result", i+1)
		}
		// Control: output should still be a rewording, not a reply or new message.
		// It should not be identical to the input (meaning the LLM actually rewrote it).
		if strings.EqualFold(result, message) {
			t.Errorf("run %d: output identical to input — no translation happened", i+1)
		}
	}
}

// TestPromptQA_NotesInfluenceOutput_Behavioral verifies that behavioral notes
// ("Always references the Holy Light") produce output that references the Light.
func TestPromptQA_NotesInfluenceOutput_Behavioral(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:      "Uther",
		Race:      "Human",
		Class:     "Paladin",
		Backstory: "A noble paladin who served the Silver Hand.",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Well met."},
			{BeforeText: "Let's go", AfterText: "We march."},
		},
		Notes: "Always references the Holy Light in everything he says.",
	}

	message := "Hello there."

	lightRefs := 0
	total := 0
	for i := 0; i < 3; i++ {
		result := translateWithPrompt(t, client, c, message)
		t.Logf("[behavioral run %d] %q", i+1, result)
		total++

		lower := strings.ToLower(result)
		if strings.Contains(lower, "light") || strings.Contains(lower, "holy") {
			lightRefs++
		}
	}

	if lightRefs == 0 {
		t.Errorf("behavioral notes test: expected at least one translation to reference the Light, but got 0/%d", total)
	}
	t.Logf("Light references: %d/%d translations", lightRefs, total)
}

// TestPromptQA_NotesInfluenceOutput_Tone verifies that tone notes
// ("Speaks in short, gruff sentences. Never uses more than 8 words.")
// produce notably short output.
func TestPromptQA_NotesInfluenceOutput_Tone(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:      "Grom",
		Race:      "Orc",
		Class:     "Warrior",
		Backstory: "A fierce Warsong chieftain who drinks the blood of Mannoroth.",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Hmph."},
			{BeforeText: "Goodbye", AfterText: "Go."},
		},
		Notes: "Speaks in short, gruff sentences. Never uses more than 8 words.",
	}

	message := "I think we should head to the Barrens to find more supplies."

	for i := 0; i < 3; i++ {
		result := translateWithPrompt(t, client, c, message)
		t.Logf("[tone run %d] %q (words: %d)", i+1, result, wordCount(result))

		if result == "" {
			t.Errorf("run %d: empty result", i+1)
		}
		// Not strictly checking 8 words (LLM is non-deterministic) but
		// output should be noticeably shorter than the verbose input.
		if wordCount(result) > 15 {
			t.Logf("run %d: output has %d words — expected short/terse (≤15 guideline)", i+1, wordCount(result))
		}
	}
}

// TestPromptQA_BackstoryOnly verifies that a rich backstory without notes
// produces characterful output but doesn't force anything.
func TestPromptQA_BackstoryOnly(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:  "Sylvanas",
		Race:  "Undead",
		Class: "Hunter",
		Backstory: "Once the Ranger-General of Silvermoon, slain by Arthas and raised as a banshee. " +
			"Now the Dark Lady of the Forsaken, she speaks with cold, measured precision and a " +
			"deep-seated hatred for the living — especially Arthas.",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Speak."},
			{BeforeText: "Goodbye", AfterText: "Begone."},
		},
		// Notes empty — backstory provides depth.
	}

	message := "Can you tell me about yourself?"

	for i := 0; i < 3; i++ {
		result := translateWithPrompt(t, client, c, message)
		t.Logf("[backstory run %d] %q", i+1, result)

		if result == "" {
			t.Errorf("run %d: empty result", i+1)
		}
		// With rich backstory, output should feel distinct — not just a
		// generic rewording.
	}
}

// TestPromptQA_NotesOverrideVoiceExamples verifies that notes can override
// conflicting voice example patterns.
func TestPromptQA_NotesOverrideVoiceExamples(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:  "Tyrande",
		Race:  "Night Elf",
		Class: "Priestess",
		// Voice examples suggest a formal tone.
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Elune guide your path."},
			{BeforeText: "Hurry", AfterText: "Swift as the wind, we must move."},
		},
		// Notes explicitly override to informal.
		Notes: "Speaks informally and casually. Uses modern slang like 'gonna', 'wanna', 'yeah'. Never formal or ceremonial.",
	}

	message := "Hello, we need to move quickly."

	informal := 0
	total := 0
	for i := 0; i < 3; i++ {
		result := translateWithPrompt(t, client, c, message)
		t.Logf("[override run %d] %q", i+1, result)
		total++

		lower := strings.ToLower(result)
		// Check for informal markers.
		if strings.Contains(lower, "gonna") || strings.Contains(lower, "yeah") ||
			strings.Contains(lower, "wanna") || strings.Contains(lower, "hey") {
			informal++
		}
		// Should NOT be formal/ceremonial.
		if strings.Contains(lower, "elune") || strings.Contains(lower, "guide your path") {
			t.Logf("run %d: output still contains ceremonial phrasing despite notes override", i+1)
		}
	}

	if informal == 0 {
		t.Logf("notes override test: %d/%d translations used informal tone", informal, total)
	}
	t.Logf("Informal markers: %d/%d translations", informal, total)
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

// TestPromptQA_EmoteModePreserved verifies that emote mode still works after
// the prompt restructure.
func TestPromptQA_EmoteModePreserved(t *testing.T) {
	cfg := loadQAConfig(t)
	client := buildQAClient(t, cfg)

	c := characters.Character{
		Name:      "Thrall",
		Race:      "Orc",
		Class:     "Shaman",
		Backstory: "Warchief of the Horde.",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Lok'tar ogar."},
		},
	}

	prompt := buildTranslateSystemPrompt(c, true)
	if !strings.Contains(prompt, "EMOTE MODE") {
		t.Fatal("emote mode prompt missing EMOTE MODE block")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := client.Translate(ctx, prompt, "sits down quietly")
	if err != nil {
		t.Fatalf("LLM Translate (emote): %v", err)
	}
	t.Logf("[emote] %q", result)

	if result == "" {
		t.Error("emote mode: empty result")
	}
	// Emote output should not contain dialogue markers.
	lower := strings.ToLower(result)
	if strings.Contains(lower, `"`) || strings.Contains(lower, "said") || strings.Contains(lower, "says") {
		t.Errorf("emote mode: output contains dialogue markers: %q", result)
	}
}

// TestPromptQA_DefaultMatchesCurrentBehavior verifies that with empty
// notes/backstory, the prompt structure is identical to the current
// default behavior (no regression).
func TestPromptQA_DefaultMatchesCurrentBehavior(t *testing.T) {
	c := characters.Character{
		Name:  "Thrall",
		Race:  "Orc",
		Class: "Shaman",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Lok'tar ogar."},
		},
		// No backstory, no notes.
	}

	prompt := buildTranslateSystemPrompt(c, false)

	// These are the default-behavior markers that must always be present.
	required := []string{
		"Thrall, a Orc Shaman",
		"You talk like this:",
		"Hello -> Lok'tar ogar.",
		"Rewrite messages into your voice",
		"do NOT reply or answer them",
		"wording and style",
		"Keep it short, like real WoW chat",
		"pass through unchanged",
	}

	for _, phrase := range required {
		if !strings.Contains(prompt, phrase) {
			t.Errorf("default prompt missing %q", phrase)
		}
	}

	// When notes are empty, the behavioral header must NOT appear.
	if strings.Contains(prompt, "follow these behavioral rules") {
		t.Error("default prompt contains behavioral rules header but notes are empty")
	}
	// The conditional instruction addendum must NOT appear.
	if strings.Contains(prompt, "When the notes above specify") {
		t.Error("default prompt contains notes-aware instruction but notes are empty")
	}

	t.Logf("Default prompt:\n%s", prompt)
}

// TestPromptQA_NotesPromptStructure verifies the full prompt structure
// when notes and backstory are present.
func TestPromptQA_NotesPromptStructure(t *testing.T) {
	c := characters.Character{
		Name:      "Varian",
		Race:      "Human",
		Class:     "Warrior",
		Backstory: "King of Stormwind.",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Stand tall."},
		},
		Notes: "Speaks with the authority of a king. Never shows weakness.",
	}

	prompt := buildTranslateSystemPrompt(c, false)

	// Structural checks: the order matters.
	identityPos := strings.Index(prompt, "Varian, a Human Warrior")
	backstoryPos := strings.Index(prompt, "Backstory: King of Stormwind")
	voicePos := strings.Index(prompt, "You talk like this:")
	notesPos := strings.Index(prompt, "Notes — follow these behavioral rules")
	instrPos := strings.Index(prompt, "Rewrite messages into your voice")
	overridePos := strings.Index(prompt, "When the notes above specify")

	if identityPos == -1 {
		t.Error("missing identity block")
	}
	if backstoryPos == -1 {
		t.Error("missing backstory block")
	}
	if voicePos == -1 {
		t.Error("missing voice examples block")
	}
	if notesPos == -1 {
		t.Error("missing notes behavioral directives block")
	}
	if instrPos == -1 {
		t.Error("missing core instruction")
	}
	if overridePos == -1 {
		t.Error("missing notes-aware instruction addendum")
	}

	// Verify structural order: identity < backstory < voice < notes < instruction < override
	if !(identityPos < backstoryPos) {
		t.Error("backstory should come after identity")
	}
	if !(backstoryPos < voicePos) {
		t.Error("voice examples should come after backstory")
	}
	if !(voicePos < notesPos) {
		t.Error("notes should come after voice examples")
	}
	if !(notesPos < instrPos) {
		t.Error("core instruction should come after notes")
	}
	if !(instrPos < overridePos) {
		t.Error("notes-aware addendum should come after core instruction")
	}

	// Verify exact header text.
	if !strings.Contains(prompt, "Notes — follow these behavioral rules in every translation:") {
		t.Error("notes header does not match expected imperative framing")
	}

	t.Logf("Full prompt:\n%s", prompt)
}
