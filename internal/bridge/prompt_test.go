package bridge

import (
	"strings"
	"testing"

	"github.com/RGonzalezTech/rp-companion/internal/core/characters"
)

// TestBuildPrompt_DefaultNoRegression verifies that with empty notes/backstory,
// the prompt structure is identical to the default behavior — no behavioral
// headers, no notes-aware instruction addendum.
func TestBuildPrompt_DefaultNoRegression(t *testing.T) {
	c := characters.Character{
		Name:  "Thrall",
		Race:  "Orc",
		Class: "Shaman",
		VoiceExamples: []characters.VoiceExample{
			{BeforeText: "Hello", AfterText: "Lok'tar ogar."},
		},
	}

	prompt := buildTranslateSystemPrompt(c, false)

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

	// Must NOT contain behavioral headers when notes are empty.
	if strings.Contains(prompt, "follow these behavioral rules") {
		t.Error("default prompt contains behavioral rules header but notes are empty")
	}
	if strings.Contains(prompt, "When the notes above specify") {
		t.Error("default prompt contains notes-aware instruction but notes are empty")
	}
}

// TestBuildPrompt_NotesStructure verifies the full prompt structure when notes
// and backstory are present: identity < backstory < voice examples < notes <
// instruction < override addendum.
func TestBuildPrompt_NotesStructure(t *testing.T) {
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

	identityPos := strings.Index(prompt, "Varian, a Human Warrior")
	backstoryPos := strings.Index(prompt, "Backstory: King of Stormwind")
	voicePos := strings.Index(prompt, "You talk like this:")
	notesPos := strings.Index(prompt, "Notes — follow these behavioral rules")
	instrPos := strings.Index(prompt, "Rewrite messages into your voice")
	overridePos := strings.Index(prompt, "When the notes above specify")

	positions := map[string]int{
		"identity":  identityPos,
		"backstory": backstoryPos,
		"voice":     voicePos,
		"notes":     notesPos,
		"instr":     instrPos,
		"override":  overridePos,
	}
	for name, pos := range positions {
		if pos == -1 {
			t.Errorf("missing %s block", name)
		}
	}

	// Verify structural order.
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

	if !strings.Contains(prompt, "Notes — follow these behavioral rules in every translation:") {
		t.Error("notes header does not match expected imperative framing")
	}
}
