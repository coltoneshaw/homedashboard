package wire

// What a module's offer puts on the wire (docs/goals/architecture/04-plugin-seam.md,
// 07-backend-and-api.md section 10). A type key, a field key and a picked
// value are plain strings: no enum here lists a module and no field exists
// for one module.

// GoalSourceState says where a goal's numbers come from and what state that
// is in.
type GoalSourceState struct {
	// OfferKey is the offer the goal was made from, "<module id>.<name>".
	OfferKey string `json:"offerKey"`
	// Module is the module's id; a screen looks its name up in the platform's
	// module list.
	Module string `json:"module"`
	// State is what the last read said (ok, partial, missing), or not
	// connected or paused, which are worked out on read.
	State string `json:"state" enum:"ok,partial,missing,not_connected,paused" tstype:"'ok' | 'partial' | 'missing' | 'not_connected' | 'paused'"`
	// PausedReason is module_off when the offer is still in the registry and
	// its module is switched off, gone when the offer is no longer in code;
	// empty unless the state is paused.
	PausedReason string `json:"pausedReason,omitempty" enum:"module_off,gone" tstype:"'module_off' | 'gone'"`
	// Detail is the offer's sentence, with counts and no names.
	Detail string `json:"detail"`
	// LastReadAt is when the source was last read; left out before the first.
	LastReadAt *string `json:"lastReadAt,omitempty" format:"date-time"`
	// PausedOn is the day reads stopped; left out unless paused.
	PausedOn *string `json:"pausedOn,omitempty" format:"date"`
	// OpenLabel and OpenURL are where the number is kept up: "Open in YNAB"
	// and its address. Both are empty when there is nowhere to send a person.
	OpenLabel string `json:"openLabel,omitempty"`
	OpenURL   string `json:"openUrl,omitempty"`
	// Hand says whether entries logged by hand count beside the module's.
	Hand string `json:"hand" enum:"none,beside" tstype:"'none' | 'beside'"`
}

// GoalTypeField is one thing a parent picks when making a goal of an offered
// type.
type GoalTypeField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help"`
	// Kind is one of a list, several of a list, or on and off.
	Kind       string `json:"kind" enum:"one,many,switch" tstype:"'one' | 'many' | 'switch'"`
	IsRequired bool   `json:"isRequired"`
}

// GoalChoice is one thing a field can be set to. It carries no amount.
type GoalChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
	// Group is the heading it sits under; empty when there is none.
	Group string `json:"group"`
	// Thing is the id of the platform thing the choice is; empty when it is
	// not one.
	Thing string `json:"thing"`
}

// GoalChoiceList is the answer of GET /goal-types/{key}/fields/{field}/choices.
type GoalChoiceList struct {
	Choices []GoalChoice `json:"choices"`
}

// GoalSourceInput is what a parent picked for a goal's offer. The map is at
// most 4 KiB as JSON; the handler refuses a larger one.
type GoalSourceInput struct {
	// Picked is a list of values for each field key.
	Picked map[string][]string `json:"picked"`
}

// GoalSourceCheckInput is what the form asks the offer about.
type GoalSourceCheckInput struct {
	// Picked is a list of values for each field key; at most 4 KiB as JSON.
	Picked map[string][]string `json:"picked"`
}

// GoalSourceCheck is what the form shows once something is picked.
type GoalSourceCheck struct {
	// State is whether what was picked can be read.
	State string `json:"state" enum:"ok,partial,missing" tstype:"'ok' | 'partial' | 'missing'"`
	// Detail is the offer's sentence, with counts and no names.
	Detail string `json:"detail"`
	// Since is the earliest day the offer can answer for; left out when it
	// has no limit.
	Since *string `json:"since,omitempty" format:"date"`
	// SuggestedTargetMilli is a target to copy once into the form; left out
	// when the offer has none.
	SuggestedTargetMilli *int64 `json:"suggestedTargetMilli,omitempty"`
	// OpenLabel and OpenURL are where the number is kept up.
	OpenLabel string `json:"openLabel,omitempty"`
	OpenURL   string `json:"openUrl,omitempty"`
}
