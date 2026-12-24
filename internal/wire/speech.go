package wire

// SpeechSay is a sentence for the wall to say aloud. The answer is the audio.
type SpeechSay struct {
	// Text is one sentence as the screen shows it, plain text. The server
	// cleans it (no control characters, one line) and keeps it nowhere.
	Text string `json:"text" minLength:"1" maxLength:"160"`
}
