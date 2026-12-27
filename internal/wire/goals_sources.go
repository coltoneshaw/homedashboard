package wire

// GoalPicked is what a parent picked for a goal made from a module's offer:
// for each of the offer's field keys, the values picked. One pick is a list
// of one. The values are the module's own and carry no amount.
type GoalPicked map[string][]string

// GoalTypeField is one thing a parent picks for a goal of an offered type.
type GoalTypeField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help"`
	// Kind is one of a list, several of a list, or a switch.
	Kind       string `json:"kind" enum:"one,many,switch" tstype:"'one' | 'many' | 'switch'"`
	IsRequired bool   `json:"isRequired"`
}

// GoalChoice is one value a field of an offered type may be set to, as the
// offering module shows it to the reader.
type GoalChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
	// Group gathers choices under a heading; empty for none.
	Group string `json:"group"`
	// Thing is the id of the thing the choice is, when it is one.
	Thing string `json:"thing,omitempty"`
	// Tag is the module's own word for what sort of choice it is, for a
	// picker to filter by: pot or limit for a budget category. Left out for
	// none.
	Tag string `json:"tag,omitempty"`
}

// GoalChoiceList is the answer of GET /goal-types/{key}/fields/{field}/choices.
type GoalChoiceList struct {
	Choices []GoalChoice `json:"choices"`
}

// GoalSourcePick is what checking an offered type, or making a goal of one,
// says was picked.
type GoalSourcePick struct {
	// Picked holds at most 4 KiB as JSON.
	Picked GoalPicked `json:"picked" nullable:"false"`
}

// GoalSourceCheck is what the offering module says about a pick before a
// goal is made from it: whether it can be read, from which day, a target to
// copy once into the form, and where the number is kept up.
type GoalSourceCheck struct {
	State string `json:"state" enum:"ok,partial,missing" tstype:"'ok' | 'partial' | 'missing'"`
	// Detail is the module's sentence about the state; empty when all is well.
	Detail string `json:"detail"`
	// Since is the earliest day the module can answer for; left out when it
	// has no limit.
	Since *string `json:"since,omitempty" format:"date"`
	// SuggestedTargetMilli is a target to copy once into the form; left out
	// when the module has none.
	SuggestedTargetMilli *int64 `json:"suggestedTargetMilli,omitempty"`
	// OpenLabel and OpenURL say where the number is kept up; empty when
	// nowhere.
	OpenLabel string `json:"openLabel"`
	OpenURL   string `json:"openUrl"`
}

// GoalSourceState says where the numbers of a goal made from a module's offer
// come from and how the last read went. What only a parent is sent is left
// out for anyone else: the module's sentence, where the number is kept up,
// and what was picked.
type GoalSourceState struct {
	OfferKey string `json:"offerKey"`
	// Module is the id of the module that offered it.
	Module string `json:"module"`
	// State is the last read's (ok, partial, missing), paused while the
	// offering module is switched off and nothing reads it, or unread while
	// the module is on but no read has worked for two hours. While unread,
	// the days since the last read are a gap, not misses. Retired is a
	// source whose offer no module's code has any more: paused for good,
	// until a parent logs the goal by hand or puts it away.
	State string `json:"state" enum:"ok,partial,missing,paused,unread,retired" tstype:"'ok' | 'partial' | 'missing' | 'paused' | 'unread' | 'retired'"`
	// Hand says whether entries logged by hand count beside the module's.
	Hand string `json:"hand" enum:"none,beside" tstype:"'none' | 'beside'"`
	// LastReadAt is when the module was last read well, in UTC; left out
	// before the first good read, unread included.
	LastReadAt *string `json:"lastReadAt,omitempty" format:"date-time"`
	// AsOf is the household's day the module's numbers were last current,
	// while the outside system they come from is not answering; left out
	// while they are current. Three whole days after it the goal is paused.
	AsOf *string `json:"asOf,omitempty" format:"date"`
	// Detail is the module's sentence about the state, for a parent; empty
	// when all is well.
	Detail string `json:"detail,omitempty"`
	// OpenLabel and OpenURL say where the number is kept up, for a parent.
	OpenLabel string `json:"openLabel,omitempty"`
	OpenURL   string `json:"openUrl,omitempty"`
	// Picked is what was picked, for a parent.
	Picked GoalPicked `json:"picked,omitempty"`
}
