package wire

// VoiceHear is what a person typed for Talk to place. It is kept nowhere.
type VoiceHear struct {
	// Text is the sentence, plain text, cleaned of control characters.
	Text string `json:"text" minLength:"1" maxLength:"600"`
}

// VoiceItem is one thing a sentence asked for, before anyone has agreed to it.
type VoiceItem struct {
	// Kind is what it is: a grocery or a to-do.
	Kind string `json:"kind" enum:"grocery,todo" tstype:"'grocery' | 'todo'"`
	// Summary is a sentence the sheet shows: what will be done and for whom.
	Summary string `json:"summary"`
	// Fields are what the kind's own endpoint takes, as text. They go back in
	// the confirm, edited or not.
	Fields map[string]string `json:"fields" maxProperties:"8"`
	// IsSure says the sentence asked for this plainly, so the sheet ticks it.
	// False is a guess, a bare list such as "milk and eggs", offered with its
	// tick off for one tap to keep.
	IsSure bool `json:"isSure"`
	// Guessed are fields filled from a name that was heard but not matched
	// exactly, so the sheet asks before keeping them.
	Guessed []VoiceGuess `json:"guessed,omitempty" maxItems:"2"`
}

// VoiceGuess is one field Talk filled from a name it was not sure it heard.
type VoiceGuess struct {
	// Field is the field it filled.
	Field string `json:"field" enum:"personId" tstype:"'personId'"`
	// Heard is the word as it was heard.
	Heard string `json:"heard" maxLength:"40"`
	// Name is who it took the word to mean.
	Name string `json:"name"`
}

// VoiceProposal is what Talk made of a sentence. Nothing has been added.
type VoiceProposal struct {
	// Items are the things to add, in the order said.
	Items []VoiceItem `json:"items"`
	// Unclear are parts of the sentence it could not place, cut short, shown
	// as text with nothing to tick.
	Unclear []string `json:"unclear"`
	// PlacedBy says what placed the sentence: the in-house reader, or the
	// rules when no reader is set up.
	PlacedBy string `json:"placedBy" enum:"rules,reader" tstype:"'rules' | 'reader'"`
}

// VoiceHeard is what Talk heard in a recording and made of it. Nothing has
// been added and the recording is kept nowhere.
type VoiceHeard struct {
	// Heard is the sentence as it was heard, cleaned of noise marks.
	Heard string `json:"heard"`
	// Items are the things to add, in the order said.
	Items []VoiceItem `json:"items"`
	// Unclear are parts of the sentence it could not place.
	Unclear []string `json:"unclear"`
}

// VoiceSaid is one item a person kept.
type VoiceSaid struct {
	// Kind is what it is.
	Kind string `json:"kind" enum:"grocery,todo" tstype:"'grocery' | 'todo'"`
	// Fields are the kind's own endpoint's body, as text.
	Fields map[string]string `json:"fields" maxProperties:"8"`
}

// VoiceConfirm is the items a person kept. The server trusts nothing from
// the proposal: each is checked as its own endpoint checks it.
type VoiceConfirm struct {
	Items []VoiceSaid `json:"items" minItems:"1" maxItems:"12"`
}

// VoiceResult is what became of one kept item.
type VoiceResult struct {
	// Kind is what it was.
	Kind string `json:"kind"`
	// IsDone says it was added.
	IsDone bool `json:"isDone"`
	// Message is a sentence: what was added, or why not.
	Message string `json:"message"`
}

// VoiceConfirmed is what became of each item, in order. One that was refused
// does not undo the others.
type VoiceConfirmed struct {
	Results []VoiceResult `json:"results"`
}
