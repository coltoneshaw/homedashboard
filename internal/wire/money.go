package wire

// MoneyMonth is how far one budget category had got in one month.
type MoneyMonth struct {
	// Month is the first day of the month, YYYY-MM-DD.
	Month string `json:"month" format:"date"`
	// Percent is the same share as MoneyCategory.Percent, for that month.
	Percent int `json:"percent" minimum:"0" maximum:"999"`
}

// MoneyAmounts is what a category holds in money, in whole cents. Only a
// parent is ever sent one (see MoneyBudget); everyone else's answer has no
// "amounts" at all.
type MoneyAmounts struct {
	// SpentCents and LimitCents are set for a limit: what has been spent
	// this month, and what there was to spend (spent and what is left), the
	// two the share is worked out from.
	SpentCents *int64 `json:"spentCents,omitempty"`
	LimitCents *int64 `json:"limitCents,omitempty"`
	// SavedCents and TargetCents are set for a pot: what it holds now and,
	// when it has one, what it aims for.
	SavedCents  *int64 `json:"savedCents,omitempty"`
	TargetCents *int64 `json:"targetCents,omitempty"`
}

// MoneyCategoryMoney is one category in money, for a parent:
// its name and kind, what is left in it (carried over money included) and
// what its share is worked out from. Whole cents.
type MoneyCategoryMoney struct {
	ID   string `json:"id" doc:"The category's thing id, money.category.<ref>."`
	Name string `json:"name"`
	Kind string `json:"kind" enum:"limit,pot" tstype:"'limit' | 'pot'"`
	// LeftCents is what the budget app says is available in it now, money
	// carried over from before included. Less than nothing when overspent.
	LeftCents    int64 `json:"leftCents"`
	MoneyAmounts `tstype:",extends"`
}

// MoneySpend is what several limits spent this month, in whole cents, and
// what there was to spend in them. Only a parent is sent one.
type MoneySpend struct {
	SpentCents int64 `json:"spentCents"`
	LimitCents int64 `json:"limitCents"`
}

// MoneyCategory is one category of the budget as a share. Its amount is
// sent to a parent only.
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
	// Amounts is the category in money. Absent unless the reader is a
	// parent.
	Amounts *MoneyAmounts `json:"amounts,omitempty"`
}

// MoneyBudget is the answer from GET /api/v1/money/budget: this month's
// budget as its reader may see it. It is shares, and no amount of money, for
// everyone but a parent: a parent (signed in by PIN at the wall, or through
// the proxy, or a token with the admin scope) is also sent the amounts, in
// the "amounts" and "...Cents" fields, which are left out of every other
// reader's JSON altogether.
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
	// Spending is each day of the month so far as a share of the month's
	// busiest day, over the limits the reader may see. Every day from the
	// 1st to today is in it, a day with nothing spent too. Only a parent
	// is sent the amounts (SpentCents).
	Spending []MoneyDay `json:"spending"`
	// SpendingFacts are what Spending says, in words, as OutputAnswer.Facts:
	// worked out from each day's Percent, so they say nothing the shares do
	// not. Left out when there is nothing to say.
	SpendingFacts []OutputFact `json:"spendingFacts,omitempty"`
	// Savings is the pots the reader may see, added up, at the end of each
	// month that is kept: the oldest month first and this month last. Empty
	// when they may see no pot. A balance is sent only to a parent (SavedCents).
	Savings []MoneySavings `json:"savings"`
	// Went is where this month's spending went: each limit the reader may
	// see as a share of what the reader's limits spent together, the biggest
	// first. Empty when nothing was spent.
	Went []MoneyWentShare `json:"went"`
	// Goals are the savings goals the reader may see (a pot with a target),
	// each with when it is due, when it will be done at the rate it is
	// being fed and what a month adds against what a month needs. Empty when
	// they may see none. Amounts only for a parent.
	Goals []MoneyGoal `json:"goals"`
	// PerDayCents is what the limits the reader may see have left, shared
	// over the days still to come (today not counted; on the last day, today).
	// Only a parent is sent it, and only with Total's amounts.
	PerDayCents *int64 `json:"perDayCents,omitempty"`
	// BiggestDays are up to five days of this month on which the most was
	// spent, the biggest first, each with what it went on. Empty when
	// nothing was spent. Amounts only for a parent.
	BiggestDays []MoneyBigDay `json:"biggestDays"`
	// Flow is money in against money out, this month and each month kept
	// before it. Sent only to a reader a parent has given "Money in and
	// out" (money.flow); anyone else's answer has no flow at all.
	Flow *MoneyFlow `json:"flow,omitempty"`
	// IsMoreForParents is true when a category with something to show was
	// left out for this reader, so an empty list can say it is not empty
	// for the parents. Money in and out says it by its absence (Flow).
	IsMoreForParents bool `json:"isMoreForParents"`
}

// MoneyFlow is what went out of the budget as a share of what came in, for
// this month, with the months kept before it. Its amounts go to a parent
// only, even when someone else is shown the share.
type MoneyFlow struct {
	// InOutPercent is this month's money out as a share of its money in: 100
	// is all of it spent, more is more out than came in. Left out when
	// nothing came in and nothing went out.
	InOutPercent *int `json:"inOutPercent,omitempty" minimum:"0" maximum:"999"`
	// InCents and OutCents are this month's money in and out. Parents only.
	InCents  *int64 `json:"inCents,omitempty"`
	OutCents *int64 `json:"outCents,omitempty"`
	// Months are the months kept, the oldest first and this month last, each
	// with its share; a month with nothing in and nothing out is left out.
	Months []MoneyFlowMonth `json:"months"`
}

// MoneyFlowMonth is one month of MoneyFlow.
type MoneyFlowMonth struct {
	// Month is the first day of the month, YYYY-MM-DD.
	Month string `json:"month" format:"date"`
	// InOutPercent is the month's money out as a share of its money in.
	InOutPercent int `json:"inOutPercent" minimum:"0" maximum:"999"`
	// InCents and OutCents are the month's money in and out. Parents only.
	InCents  *int64 `json:"inCents,omitempty"`
	OutCents *int64 `json:"outCents,omitempty"`
}

// MoneyGoal is one savings goal and its pace, as shares of its target.
type MoneyGoal struct {
	// ID is "money.category.<the budget's own id>".
	ID   string `json:"id"`
	Name string `json:"name"`
	// Percent is how far toward the target, 0 to 100.
	Percent int `json:"percent" minimum:"0" maximum:"100"`
	// Due is the first day of the month it is meant to be reached by. Left
	// out when the goal has no date.
	Due *string `json:"due,omitempty" format:"date"`
	// Forecast is the first day of the month it is done at the rate of the
	// months kept. Left out when it is already done or is not growing.
	Forecast *string `json:"forecast,omitempty" format:"date"`
	// LateMonths is how many months after Due the Forecast falls: negative
	// when it comes early, 0 when on time. Left out unless there is both.
	LateMonths *int `json:"lateMonths,omitempty" minimum:"-240" maximum:"240"`
	// AddsPercent is what a month adds now, as a share of the target: the
	// average over the months kept, never below 0.
	AddsPercent int `json:"addsPercent" minimum:"0" maximum:"100"`
	// NeedsPercent is what each month from now to Due must add, as a share
	// of the target, to be on time. Left out when there is no Due or the
	// goal is already done.
	NeedsPercent *int `json:"needsPercent,omitempty" minimum:"0" maximum:"100"`
	// AddsCents and NeedsCents are the same two in money, in whole cents.
	// Absent unless the reader is a parent.
	AddsCents  *int64 `json:"addsCents,omitempty"`
	NeedsCents *int64 `json:"needsCents,omitempty"`
}

// MoneyBigDay is one of the days this month on which the most was spent.
type MoneyBigDay struct {
	// Day is the day of the month, 1 to 31.
	Day int `json:"day" minimum:"1" maximum:"31"`
	// Percent is the day as a share of the month's busiest day (MoneyDay.Percent).
	Percent int `json:"percent" minimum:"1" maximum:"100"`
	// Categories are what it went on, the most spent first, at most three.
	Categories []MoneyBigDayCategory `json:"categories"`
	// SpentCents is what was spent that day, in whole cents. Absent unless
	// the reader is a parent.
	SpentCents *int64 `json:"spentCents,omitempty"`
}

// MoneyBigDayCategory is a category a day's money went on.
type MoneyBigDayCategory struct {
	// ID is "money.category.<the budget's own id>".
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MoneyDay is how much was spent on one day of this month, as a share.
type MoneyDay struct {
	// Day is the day of the month, 1 to 31.
	Day int `json:"day" minimum:"1" maximum:"31"`
	// Percent is the day as a share of the month's busiest day so far: 100
	// for that day, 0 for a day with nothing spent.
	Percent int `json:"percent" minimum:"0" maximum:"100"`
	// Level is Percent in five steps for a shade: 0 nothing spent, 1 up to
	// a quarter of the busiest day, 2 up to half, 3 up to three quarters,
	// 4 the rest.
	Level int `json:"level" minimum:"0" maximum:"4"`
	// SpentCents is what was spent that day, in whole cents. Absent unless
	// the reader is a parent.
	SpentCents *int64 `json:"spentCents,omitempty"`
}

// MoneySavings is the savings at the end of one month, as shares.
type MoneySavings struct {
	// Month is the first day of the month, YYYY-MM-DD.
	Month string `json:"month" format:"date"`
	// OfHighest is the savings as a share of their highest month that is
	// kept: 100 for the highest.
	OfHighest int `json:"ofHighest" minimum:"0" maximum:"100"`
	// OfTarget is the savings as a share of the targets of the same pots in
	// that month; 100 is every target met and it is not above 100. Left out
	// when the pots have no target.
	OfTarget *int `json:"ofTarget,omitempty" minimum:"0" maximum:"100"`
	// SavedCents is what the pots held at the end of that month, and
	// TargetCents what their targets add up to (absent when none has one),
	// in whole cents. Absent unless the reader is a parent.
	SavedCents  *int64 `json:"savedCents,omitempty"`
	TargetCents *int64 `json:"targetCents,omitempty"`
	// NeededOfTarget is the share of those targets the pots would hold at
	// the end of that month to be on time for the dates they are due: each
	// pot with a due date climbs in a straight line from the first month
	// kept to its target, and one without a date needs only what it holds.
	// Left out when the pots have no target.
	NeededOfTarget *int `json:"neededOfTarget,omitempty" minimum:"0" maximum:"100"`
	// NeededCents is that in money, in whole cents. Absent unless the
	// reader is a parent.
	NeededCents *int64 `json:"neededCents,omitempty"`
}

// MoneyWentShare is one category's share of this month's spending.
type MoneyWentShare struct {
	// ID is "money.category.<the budget's own id>", as MoneyCategory.ID.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Percent is a whole number; the shares of one answer add up to 100.
	Percent int `json:"percent" minimum:"1" maximum:"100"`
	// LastMonthPercent is the same share for last month, over the same
	// categories: 0 when nothing was spent in it last month. Left out when
	// nothing at all was spent last month, so there is nothing to compare.
	LastMonthPercent *int `json:"lastMonthPercent,omitempty" minimum:"0" maximum:"100"`
}

// MoneyGroup is several limits taken together, as a share (and a parent also gets the amounts):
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
	// Amounts is what those limits spent this month and had to spend.
	// Absent unless the reader is a parent.
	Amounts *MoneySpend `json:"amounts,omitempty"`
}

// MoneyComing is the answer from GET /api/v1/money/coming: what is
// scheduled in the next days, by who is paid and when, with the amount for a parent.
type MoneyComing struct {
	// Until is the last day it looks at, YYYY-MM-DD.
	Until string `json:"until" format:"date"`
	// Items are the soonest first; empty when nothing is coming. Left out
	// altogether for a reader who may not see what is scheduled, so a screen
	// never says nothing is coming when it is only not theirs to see.
	Items *[]MoneyComingItem `json:"items,omitempty"`
	// IsMoreForParents is true when something was left out for this reader:
	// what is scheduled, or the category of something scheduled.
	IsMoreForParents bool `json:"isMoreForParents"`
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
	// AmountCents is how much, in whole cents and never negative. Only a
	// parent is sent it, for anyone else it is not in the answer.
	AmountCents *int64 `json:"amountCents,omitempty"`
}

// MoneyReview is the answer from GET /api/v1/money/review: how much in the
// budget app waits for a parent, as counts.
type MoneyReview struct {
	// Unapproved is how many transactions wait to be approved. It and every
	// field below are left out for a reader who may not see the
	// transactions, so a screen never says nothing waits when it is only
	// not theirs to see.
	Unapproved *int `json:"unapproved,omitempty" minimum:"0"`
	// Uncategorized is how many transactions, or lines of a split, in an
	// account on the budget have no category yet.
	Uncategorized *int `json:"uncategorized,omitempty" minimum:"0"`
	// App names the budget app they are in, and Link is where a parent
	// opens the budget in it with LinkLabel on the button. All three are
	// left out until the budget has been read.
	App       string `json:"app,omitempty"`
	Link      string `json:"link,omitempty"`
	LinkLabel string `json:"linkLabel,omitempty"`
	// Items are up to five of them, the newest first, each with why it waits.
	// Left out with the counts, for the same readers.
	Items *[]MoneyWaitingItem `json:"items,omitempty"`
	// IsMoreForParents is true when the counts were left out for this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// MoneyWaitingItem is one transaction that waits for a parent.
type MoneyWaitingItem struct {
	// ID is the budget app's own id for it.
	ID string `json:"id"`
	// Payee is who was paid, or who paid.
	Payee string `json:"payee"`
	// On is the day it happened, YYYY-MM-DD.
	On string `json:"on" format:"date"`
	// Reason is why it waits: it has no category, it is a bill that came to a
	// different amount from the last (amountChanged), or nobody has approved it.
	Reason string `json:"reason" enum:"uncategorized,amountChanged,unapproved" tstype:"'uncategorized' | 'amountChanged' | 'unapproved'"`
	// PreviousAmountCents is what the bill was the time before, for
	// amountChanged. Only a parent is sent it.
	PreviousAmountCents *int64 `json:"previousAmountCents,omitempty"`
	// AmountCents is how much, in whole cents and never negative. Only a
	// parent is sent it, for anyone else it is not in the answer.
	AmountCents *int64 `json:"amountCents,omitempty"`
}

// MoneyCategoryKinds is the answer from GET /api/v1/money/categories: each
// category of this month, and whether it is spending money or builds up.
type MoneyCategoryKinds struct {
	Categories []MoneyCategoryKind `json:"categories"`
}

// MoneyCategoryKind is one category as a parent sorts it: spending money
// (a limit on a screen) or money that builds up (a pot), and why.
type MoneyCategoryKind struct {
	// ID is its id under Admin, Visibility: "money.category.<the budget's own id>".
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	// Is is what it is on the screens: what a parent chose, or else what
	// its target makes it.
	Is string `json:"is" enum:"spending,building" tstype:"'spending' | 'building'"`
	// ByTarget is what its target makes it, and Target says why in words.
	ByTarget string `json:"byTarget" enum:"spending,building" tstype:"'spending' | 'building'"`
	Target   string `json:"target"`
	// Chosen is what a parent said it is, or target when they left it to
	// what its target makes it.
	Chosen string `json:"chosen" enum:"target,spending,building" tstype:"'target' | 'spending' | 'building'"`
	// QuietMonths is how many months in a row, this one included, nothing
	// was spent from it, of the months kept.
	QuietMonths int `json:"quietMonths" minimum:"0" maximum:"13"`
	// Quiet says it looks like money that builds up: spending money by its
	// target that a parent has not sorted, with money in it, money set aside
	// in those months and nothing spent for at least three. A parent
	// confirms it with PUT kind building, or keeps it with spending.
	Quiet bool `json:"quiet"`
}

// MoneyCategoryKindInput is the body of PUT /api/v1/money/categories/{ref}/kind.
type MoneyCategoryKindInput struct {
	// Kind is spending, building, or target to leave it to its target.
	Kind string `json:"kind" enum:"target,spending,building" tstype:"'target' | 'spending' | 'building'"`
}

// MoneyKid is the answer from GET /api/v1/money/kid: what a child is sent on
// their Money screen, as shares and words. Never an amount, and nothing of
// a sibling's or of the family's budget: only their own saving goal, their
// own spending money and the goals the whole family shares.
type MoneyKid struct {
	// Goal is the building-up category a parent gave this child. Left out
	// when they have none.
	Goal *MoneyKidGoal `json:"goal,omitempty"`
	// Spending is the spending category a parent gave this child. Left out
	// when they have none.
	Spending *MoneyKidSpending `json:"spending,omitempty"`
	// Family are the building-up categories a parent showed to everyone.
	Family []MoneyKidFamilyGoal `json:"family"`
	// Gone is how much of this month has passed, 0 to 100, and DaysLeft how
	// many days of it are left, today included.
	Gone     int `json:"gone" minimum:"0" maximum:"100"`
	DaysLeft int `json:"daysLeft" minimum:"0" maximum:"31"`
}

// MoneyKidGoal is a child's own saving goal.
type MoneyKidGoal struct {
	Name string `json:"name"`
	// Percent is how far toward the target, 0 to 100.
	Percent int `json:"percent" minimum:"0" maximum:"100"`
	// Pace is where the goal would be today if it kept to its plan, 0 to 100.
	Pace int `json:"pace" minimum:"0" maximum:"100"`
	// Words say how it is going and never scold: "Ahead of plan", "On
	// track", "A little behind" or "Reached".
	Words string `json:"words" enum:"Ahead of plan,On track,A little behind,Reached" tstype:"'Ahead of plan' | 'On track' | 'A little behind' | 'Reached'"`
	// DoneBy is the first day of the month it is done at the pace so far.
	// Left out when it is already done or is not moving.
	DoneBy *string `json:"doneBy,omitempty" format:"date"`
	// Climb is how far along it was at the end of each of the last six
	// months, the oldest first.
	Climb []MoneyMonth `json:"climb"`
	// Streak is how many months in a row, ending this month, something was
	// set aside; LastSix is whether each of the last six months had, the
	// oldest first.
	Streak  int    `json:"streak" minimum:"0"`
	LastSix []bool `json:"lastSix"`
}

// MoneyKidSpending is a child's own spending money.
type MoneyKidSpending struct {
	// Left is how much of this month's spending money is left, 0 to 100.
	Left int `json:"left" minimum:"0" maximum:"100"`
	// Words say how it is going and never scold: "Room to spare", "Some
	// left", "Nearly gone" or "All used up".
	Words string `json:"words" enum:"Room to spare,Some left,Nearly gone,All used up" tstype:"'Room to spare' | 'Some left' | 'Nearly gone' | 'All used up'"`
	// BuysThisWeek is how many buys there were this week; BuysByDay is how
	// many on each day, Monday first. Counts, never amounts.
	BuysThisWeek int   `json:"buysThisWeek" minimum:"0"`
	BuysByDay    []int `json:"buysByDay"`
	// KeptByMonth is how much was left over at the end of each earlier
	// month (up to six), the oldest first, 0 to 100.
	KeptByMonth []MoneyMonth `json:"keptByMonth"`
}

// MoneyKidFamilyGoal is a goal the whole family shares.
type MoneyKidFamilyGoal struct {
	// ID is "money.category.<the budget's own id>".
	ID   string `json:"id"`
	Name string `json:"name"`
	// Percent is how far toward the target, 0 to 100.
	Percent int `json:"percent" minimum:"0" maximum:"100"`
	// Words say how far along it is: "Just starting", "Getting there", "On
	// track", "Almost there" or "Reached".
	Words string `json:"words" enum:"Just starting,Getting there,On track,Almost there,Reached" tstype:"'Just starting' | 'Getting there' | 'On track' | 'Almost there' | 'Reached'"`
}

// MoneyAccounts is the answer from GET /api/v1/money/accounts: the budget's
// open accounts that this reader may see, by name and kind.
type MoneyAccounts struct {
	// Accounts are the open accounts the reader may see, in the budget's
	// own order. Never an account number.
	Accounts []MoneyAccount `json:"accounts"`
	// IsMoreForParents is true when an open account was left out for this
	// reader, so an empty list can say it is not empty for the parents.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// MoneyAccount is one account in the budget.
type MoneyAccount struct {
	// Ref is the budget app's own id for the account, as Money keeps it and
	// as the money.balance account choice carries it: it stays across a
	// rename and no two of the household's accounts share it. A tile that
	// picks accounts keeps these.
	Ref string `json:"ref" minLength:"1" maxLength:"100"`
	// Name is the account's name in the budget app.
	Name string `json:"name"`
	// Kind is what sort of account it is.
	Kind string `json:"kind" enum:"checking,savings,cash,credit_card,line_of_credit,mortgage,loan,investment,other_asset,other_liability" tstype:"'checking' | 'savings' | 'cash' | 'credit_card' | 'line_of_credit' | 'mortgage' | 'loan' | 'investment' | 'other_asset' | 'other_liability'"`
	// IsOwed is true for money owed (a card, a loan), false for money held.
	IsOwed bool `json:"isOwed"`
	// OnBudget is true when the account's money is part of the budget.
	OnBudget bool `json:"onBudget"`
	// BalanceCents is what it holds, or what is owed as a negative number,
	// in whole cents. Sent only to a parent: for anyone else it is not in
	// the JSON at all.
	BalanceCents *int64 `json:"balanceCents,omitempty"`
}

// MoneyCheckin is the answer from GET /api/v1/money/checkin: one month's
// check-in, a parent's walk through the month just ended.
type MoneyCheckin struct {
	// Month is the month looked back on, "YYYY-MM".
	Month string `json:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	// Steps are the steps in order: goals, budget, savings, waiting.
	Steps []string `json:"steps"`
	// Notes are what a parent wrote this month, at most one per step.
	Notes []MoneyCheckinNote `json:"notes"`
	// Last are the notes of the month before, to read on the way.
	Last []MoneyCheckinNote `json:"last"`
	// Finished says a parent finished it. A finished month, or one that is
	// not the month to look back on now, is read-only.
	Finished bool `json:"finished"`
	// ReadOnly says notes cannot be written: the month is finished or past.
	ReadOnly bool `json:"readOnly"`
	// Due says it is the days of the month when this check-in is asked for
	// and it is not finished.
	Due bool `json:"due"`
}

// MoneyCheckinNote is one parent's note on one step.
type MoneyCheckinNote struct {
	Step string `json:"step" enum:"goals,budget,savings,waiting" tstype:"'goals' | 'budget' | 'savings' | 'waiting'"`
	Body string `json:"body" minLength:"1" maxLength:"2000"`
	// WrittenBy is the person who wrote it, when still known.
	WrittenBy *int64 `json:"writtenBy,omitempty"`
}

// MoneyCheckinNoteInput is the body of PUT /api/v1/money/checkin/{month}/notes/{step}.
// An empty body takes the note away.
type MoneyCheckinNoteInput struct {
	Body string `json:"body" maxLength:"2000" doc:"The note. Empty takes it away."`
}
