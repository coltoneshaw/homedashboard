package kit

import (
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// DayFacts is the facts of a window's days in the words given (nil for the
// platform's), as the wire sends them: nil when there is nothing to say, so
// the field is left out.
func DayFacts(days []home.DayValue, words *home.DayWords) []wire.OutputFact {
	facts := home.DayFactsOf(days).Say(words)
	if len(facts) == 0 {
		return nil
	}
	out := make([]wire.OutputFact, 0, len(facts))
	for _, f := range facts {
		out = append(out, wire.OutputFact{Label: f.Label, Words: f.Words})
	}
	return out
}
