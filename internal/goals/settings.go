package goals

// moduleID is the module's own id: the name its settings are kept under. It
// is the one place a module's id is a literal in Goals.
const moduleID = "goals"

// Settings is what a parent can change about Goals in Admin. Any screen may
// read it, so nothing private is kept here.
type Settings struct {
	// KeepStreaks is what "Start the streak again" starts as, turned round,
	// when an unchanged goal is done again.
	KeepStreaks bool `json:"keepStreaks"`
	// PushAfter and BehindAfter are how many windows missed in a row make a
	// goal that stands alone read "push" and "behind". The kernel is handed
	// them as Definition.Slide.
	PushAfter   int `json:"pushAfter" minimum:"1" maximum:"11"`
	BehindAfter int `json:"behindAfter" minimum:"2" maximum:"12"`
}

// The ranges of the two thresholds.
const (
	minPushAfter   = 1
	maxPushAfter   = 11
	minBehindAfter = 2
	maxBehindAfter = 12
)

func defaults() Settings { return Settings{KeepStreaks: true, PushAfter: 2, BehindAfter: 3} }

// Valid puts each value back in range, and BehindAfter above PushAfter. A
// module reads its settings on every request, so a bad value is corrected
// here and never fails one.
func (s Settings) Valid() Settings {
	s.PushAfter = min(max(s.PushAfter, minPushAfter), maxPushAfter)
	s.BehindAfter = min(max(s.BehindAfter, minBehindAfter), maxBehindAfter)
	if s.BehindAfter <= s.PushAfter {
		s.BehindAfter = s.PushAfter + 1
	}
	return s
}
