package kit

// RulesReadAgain is how many times a Sight has read rules since it was made:
// each Can that found no rule on a new thing, and each Prepare that read.
func RulesReadAgain(s Sight) int {
	if s.rules == nil {
		return 0
	}
	s.rules.mu.Lock()
	defer s.rules.mu.Unlock()
	return s.rules.reads
}
