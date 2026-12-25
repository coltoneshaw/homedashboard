package home

import "context"

// Sayable is a service whose things can be added from a typed sentence (Talk).
// The module says what it can add and does the adding with its own code; Talk
// finds the sentence's parts and asks the person once.
type Sayable interface {
	Sayings() []Saying
}

// Saying is one kind of thing Talk may add.
type Saying struct {
	// Kind names it: "grocery", "todo". It is the word a proposal's item
	// carries, so it is never renamed once shipped.
	Kind string
	// Module is the id of the module that declared it. The registry fills it in.
	Module string
	// Event and Topics are what the module's own endpoint for the same add
	// tells when it succeeds. The caller of Add publishes them, once, after
	// Add returns without an error; Add does not.
	Event  string
	Topics []string
	// Add does what the module's own endpoint does for the same body: the same
	// checks, the same row, the same line in the person's log. ctx carries who
	// is asking, as it does on the endpoint, so who may add is the module's own
	// rule and not Talk's. Fields are the endpoint's body, as text. The summary
	// is a sentence about what was added, made of what the asker may see. Errors
	// are the endpoint's own: a refusal (kit.Refuse, kit.Invalid, kit.ActFor)
	// reaches the person as it would from the endpoint.
	Add func(ctx context.Context, fields map[string]string) (summary string, err error)
}

// LiveSayings is the sayings whose module is switched on.
func LiveSayings(ctx context.Context, d Deps) ([]Saying, error) {
	if d.Src == nil || len(d.Src.Sayings) == 0 {
		return nil, nil
	}
	switches, err := Switches(ctx, d)
	if err != nil {
		return nil, err
	}
	out := make([]Saying, 0, len(d.Src.Sayings))
	for i := range d.Src.Sayings {
		on, switched := switches[d.Src.Sayings[i].Module]
		if !switched || on {
			out = append(out, d.Src.Sayings[i])
		}
	}
	return out, nil
}
