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
	// Percent is how far along a pot is, or how much of a limit is used:
	// of what there was to spend this month (what is still available and
	// what has been spent), how much has been spent. 100 is exactly used up
	// and more is over: only a limit with money left is under 100.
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
	// Groups are the budget's groups that hold a limit the reader may see,
	// each as how much of those limits is used together, in the budget's
	// order.
	Groups []MoneyGroup `json:"groups"`
	// Total is every limit the reader may see, together: how much of the
	// month's spending money is used. Left out when they may see none.
	Total *MoneyGroup `json:"total,omitempty"`
}

// MoneyGroup is several limits taken together, as a share, never an amount:
// a group of the budget, or all of it.
type MoneyGroup struct {
	// ID is "money.group.<the budget's own id>" for a group, and
	// "money.budget" for the whole budget.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Percent is MoneyCategory.Percent for its limits added together: 100
	// is exactly used up, and more is over.
	Percent int `json:"percent" minimum:"0" maximum:"999"`
	// Months is the year that is kept, the oldest first and this month
	// last, over the same categories.
	Months []MoneyMonth `json:"months"`
}

// MoneyComing is the answer from GET /api/v1/money/coming: what is
// scheduled in the next days, by who is paid and when. Never an amount.
type MoneyComing struct {
	// Until is the last day it looks at, YYYY-MM-DD.
	Until string `json:"until" format:"date"`
	// Items are the soonest first. Empty when nothing is coming, or the
	// reader may not see what is scheduled.
	Items []MoneyComingItem `json:"items"`
}

// MoneyComingItem is one scheduled transaction.
type MoneyComingItem struct {
	// ID is the budget app's own id for it.
	ID string `json:"id"`
	// Payee is who is paid, or who pays when IsIncome.
	Payee string `json:"payee"`
	// On is the day it next comes, YYYY-MM-DD.
	On string `json:"on" format:"date"`
	// Category is the category it is in; "" for a split or a transfer.
	Category string `json:"category"`
	// Every is how often it comes.
	Every string `json:"every" enum:"once,daily,weekly,every_other_week,twice_a_month,every_4_weeks,monthly,every_other_month,every_3_months,every_4_months,twice_a_year,yearly,every_other_year,other" tstype:"'once' | 'daily' | 'weekly' | 'every_other_week' | 'twice_a_month' | 'every_4_weeks' | 'monthly' | 'every_other_month' | 'every_3_months' | 'every_4_months' | 'twice_a_year' | 'yearly' | 'every_other_year' | 'other'"`
	// IsIncome says money comes in rather than goes out.
	IsIncome bool `json:"isIncome"`
}

// MoneyReview is the answer from GET /api/v1/money/review: how much in the
// budget app waits for a parent, as counts.
type MoneyReview struct {
	// Unapproved is how many transactions wait to be approved.
	Unapproved int `json:"unapproved" minimum:"0"`
	// Uncategorized is how many transactions, or lines of a split, in an
	// account on the budget have no category yet.
	Uncategorized int `json:"uncategorized" minimum:"0"`
	// App names the budget app they are in, and Link is where a parent
	// opens the budget in it with LinkLabel on the button. All three are ""
	// until the budget has been read.
	App       string `json:"app"`
	Link      string `json:"link"`
	LinkLabel string `json:"linkLabel"`
}
