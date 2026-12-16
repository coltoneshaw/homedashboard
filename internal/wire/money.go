package wire

// MoneyMonth is how far one budget category had got in one month.
type MoneyMonth struct {
	// Month is the first day of the month, YYYY-MM-DD.
	Month string `json:"month" format:"date"`
	// Percent is the same share as MoneyCategory.Percent, for that month.
	Percent int `json:"percent" minimum:"0" maximum:"999"`
}

// MoneyCategory is one category of the budget as a share, never an amount.
type MoneyCategory struct {
	// ID is the id it has under Admin, Visibility, and the one a tile or a
	// goal follows it by: "money.category.<the budget's own id>".
	ID   string `json:"id"`
	Name string `json:"name"`
	// Group is the name of the group the budget keeps it in.
	Group string `json:"group"`
	// Kind is limit for money set aside to be spent this month, and pot for
	// a balance being built up or a debt being paid down.
	Kind string `json:"kind" enum:"limit,pot" tstype:"'limit' | 'pot'"`
	// Percent is how much of this month's limit is used (100 or more is
	// over), or how far along a pot is.
	Percent int `json:"percent" minimum:"0" maximum:"999"`
	// Months is the year that is kept, the oldest month first and this
	// month last. A month the category had no limit or target in is left out.
	Months []MoneyMonth `json:"months"`
}

// MoneyBudget is the answer from GET /api/v1/money/budget: this month's
// budget as its reader may see it. No amount of money is in it.
type MoneyBudget struct {
	// Month is the first day of the month the numbers are for, where the
	// household lives.
	Month string `json:"month" format:"date"`
	// Day is which day of the month today is, and Days how many it has.
	Day  int `json:"day" minimum:"1" maximum:"31"`
	Days int `json:"days" minimum:"28" maximum:"31"`
	// Gone is how much of the month has passed, 0 to 100: where a category
	// that is spent evenly would be.
	Gone int `json:"gone" minimum:"0" maximum:"100"`
	// Categories are the ones the reader may see, in the budget's own
	// order. A category the budget hides, or one with neither a limit this
	// month nor a target, is not among them.
	Categories []MoneyCategory `json:"categories"`
}
