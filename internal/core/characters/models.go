package characters

// Character represents a roleplaying character stored in the database.
type Character struct {
	ID            int64
	Name          string
	Race          string
	Class         string
	Backstory     string
	Notes         string
	VoiceExamples []VoiceExample
}

// VoiceExample represents a before/after translation pair
// that defines a character's voice and speech patterns.
type VoiceExample struct {
	ID         int64
	BeforeText string
	AfterText  string
}
