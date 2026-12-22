package ynab

import (
	"fmt"
	"time"
)

// The data is invented: a household of Alex, Jo, Fi and Wren, a made-up
// market and cafe, and amounts in YNAB's milliunits (1000 is one unit). It
// runs for a year of months up to the day it is asked for, so the screens
// that read it always have a current month.

type line struct {
	ID                string  `json:"id"`
	TransactionID     string  `json:"transaction_id,omitempty"`
	Amount            int64   `json:"amount"`
	Memo              *string `json:"memo"`
	PayeeID           *string `json:"payee_id"`
	PayeeName         *string `json:"payee_name"`
	CategoryID        *string `json:"category_id"`
	CategoryName      *string `json:"category_name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

type transaction struct {
	line
	Date      string  `json:"date"`
	Cleared   string  `json:"cleared"`
	Approved  bool    `json:"approved"`
	FlagColor *string `json:"flag_color"`
	AccountID string  `json:"account_id"`
	Lines     []line  `json:"subtransactions"`
}

type scheduledTransaction struct {
	ID           string  `json:"id"`
	DateFirst    string  `json:"date_first"`
	DateNext     string  `json:"date_next"`
	Frequency    string  `json:"frequency"`
	Amount       int64   `json:"amount"`
	Memo         *string `json:"memo"`
	AccountID    string  `json:"account_id"`
	PayeeID      *string `json:"payee_id"`
	PayeeName    *string `json:"payee_name"`
	CategoryID   *string `json:"category_id"`
	CategoryName *string `json:"category_name"`
	Deleted      bool    `json:"deleted"`
	Lines        []line  `json:"subtransactions"`
}

type account struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	OnBudget  bool   `json:"on_budget"`
	Closed    bool   `json:"closed"`
	Balance   int64  `json:"balance"`
	Cleared   int64  `json:"cleared_balance"`
	Uncleared int64  `json:"uncleared_balance"`
	Deleted   bool   `json:"deleted"`
}

type payee struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	TransferAccountID *string `json:"transfer_account_id"`
	Deleted           bool    `json:"deleted"`
}

// category is a row of the month's budget.
type category struct {
	ID        string
	Group     string
	GroupID   string
	Name      string
	Budgeted  int64
	Goal      string
	Target    int64
	Cadence   int
	Frequency int
}

var categoryList = []category{
	{ID: "c-groceries", Group: "Everyday", GroupID: "g-everyday", Name: "Groceries", Budgeted: 850000, Goal: "NEED", Target: 850000, Cadence: 1, Frequency: 1},
	{ID: "c-eating", Group: "Everyday", GroupID: "g-everyday", Name: "Eating out", Budgeted: 220000},
	{ID: "c-gas", Group: "Everyday", GroupID: "g-everyday", Name: "Gas", Budgeted: 140000},
	{ID: "c-health", Group: "Everyday", GroupID: "g-everyday", Name: "Health", Budgeted: 90000},
	{ID: "c-rent", Group: "Home", GroupID: "g-home", Name: "Rent", Budgeted: 1850000, Goal: "NEED", Target: 1850000, Cadence: 1, Frequency: 1},
	{ID: "c-activities", Group: "Kids", GroupID: "g-kids", Name: "Activities", Budgeted: 120000},
	{ID: "c-kids", Group: "Kids", GroupID: "g-kids", Name: "Kids extras", Budgeted: 40000},
	{ID: "c-subscriptions", Group: "Fun", GroupID: "g-fun", Name: "Subscriptions", Budgeted: 30000},
	{ID: "c-savings", Group: "Saving", GroupID: "g-saving", Name: "Emergency fund", Budgeted: 150000, Goal: "MF", Target: 150000},
	{ID: "c-vacation", Group: "Saving", GroupID: "g-saving", Name: "Summer trip", Budgeted: 200000, Goal: "TBD", Target: 2400000},
}

// monthsUpTo lists the first day of each month of a year ending in now's,
// oldest first, as YNAB writes them.
func monthsUpTo(now time.Time) []string {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := make([]string, 12)
	for i := range out {
		out[len(out)-1-i] = first.AddDate(0, -i, 0).Format(time.DateOnly)
	}
	return out
}

// categories is the budget of a month that is age months before now's. The
// month that is not over has spent only the part of its budget that its days
// so far would.
func categories(now time.Time, age int) []map[string]any {
	out := make([]map[string]any, 0, len(categoryList)+2)
	for i, c := range categoryList {
		percent := int64(70 + (age*13+i*29)%45)
		if age == 0 {
			percent = percent * int64(now.Day()) / int64(daysIn(now))
		}
		activity := -c.Budgeted * percent / 100
		row := map[string]any{
			"id": c.ID, "category_group_id": c.GroupID, "category_group_name": c.Group, "name": c.Name,
			"hidden": false, "deleted": false, "budgeted": c.Budgeted, "activity": activity, "balance": c.Budgeted + activity,
			"goal_type": nil, "goal_target": nil, "goal_percentage_complete": nil,
		}
		if c.Goal != "" {
			row["goal_type"], row["goal_target"], row["goal_percentage_complete"] = c.Goal, c.Target, min(100, c.Budgeted*100/c.Target)
		}
		if c.Cadence != 0 {
			row["goal_cadence"], row["goal_cadence_frequency"] = c.Cadence, c.Frequency
		}
		if c.Goal == "TBD" {
			row["goal_target_month"] = time.Date(now.Year(), now.Month()+6, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
		}
		out = append(out, row)
	}
	// YNAB's own groups: what is ready to assign, and what pays the card.
	// The reader leaves both out.
	return append(out,
		map[string]any{
			"id": "c-inflow", "category_group_id": "g-internal", "category_group_name": "Internal Master Category",
			"name": "Inflow: Ready to Assign", "budgeted": 0, "activity": 3050000, "balance": 0,
		},
		map[string]any{
			"id": "c-visa", "category_group_id": "g-cards", "category_group_name": "Credit Card Payments",
			"name": "Visa", "budgeted": 0, "activity": 62000, "balance": 62000,
		})
}

func daysIn(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func accounts() []account {
	return []account{
		{ID: "a-check", Name: "Joint checking", Type: "checking", OnBudget: true, Balance: 4286500, Cleared: 4251500, Uncleared: 35000},
		{ID: "a-save", Name: "Family savings", Type: "savings", OnBudget: true, Balance: 12450000, Cleared: 12450000},
		{ID: "a-wren", Name: "Wren's savings", Type: "savings", OnBudget: false, Balance: 640000, Cleared: 640000},
		{ID: "a-visa", Name: "Visa", Type: "creditCard", OnBudget: true, Balance: -184200, Cleared: -150000, Uncleared: -34200},
		{ID: "a-old", Name: "Old store card", Type: "creditCard", OnBudget: true, Closed: true},
	}
}

func payees() []payee {
	each := func(id, name string) payee { return payee{ID: id, Name: name} }
	save, check := "a-save", "a-check"
	return []payee{
		each("p-fernwood", "Fernwood Market"), each("p-greens", "Corner Greens"), each("p-bluebird", "Bluebird Cafe"),
		each("p-noodle", "Noodle House"), each("p-quickfill", "Quick Fill"), each("p-payroll", "Harbor Studio Payroll"),
		each("p-pottery", "Jo's pottery orders"), each("p-pharmacy", "Elm Street Pharmacy"),
		each("p-landlord", "Maple Court Rentals"), each("p-music", "Notes Music"), each("p-swim", "Lakeside Swim Club"),
		each("p-art", "Little Easel Art"),
		{ID: "p-to-save", Name: "Transfer : Family savings", TransferAccountID: &save},
		{ID: "p-to-check", Name: "Transfer : Joint checking", TransferAccountID: &check},
	}
}

func ptr(s string) *string { return &s }

var (
	payeeNames = func() map[string]string {
		m := map[string]string{}
		for _, p := range payees() {
			m[p.ID] = p.Name
		}
		return m
	}()
	categoryNames = func() map[string]string {
		m := map[string]string{"c-inflow": "Inflow: Ready to Assign"}
		for _, c := range categoryList {
			m[c.ID] = c.Name
		}
		return m
	}()
)

// part is one line of a split: a category and its amount.
type part struct {
	cat    string
	amount int64
}

// entry is one thing that happens each month: on a day, to a payee, for a
// category, in an account. A change moves the amount from month to month.
type entry struct {
	day              int
	payee, cat, acct string
	amount, wobble   int64
	memo             string
	split            []part
	transfersTo      string
}

var monthly = []entry{
	{day: 1, payee: "p-landlord", cat: "c-rent", acct: "a-check", amount: -1850000},
	{day: 2, payee: "p-payroll", cat: "c-inflow", acct: "a-check", amount: 2400000, memo: "Alex"},
	{day: 16, payee: "p-payroll", cat: "c-inflow", acct: "a-check", amount: 2400000, memo: "Alex"},
	{day: 9, payee: "p-pottery", cat: "c-inflow", acct: "a-check", amount: 650000, wobble: 50000, memo: "Jo"},
	{day: 3, payee: "p-fernwood", cat: "c-groceries", acct: "a-check", amount: -95000, wobble: 12000},
	{day: 10, payee: "p-fernwood", cat: "c-groceries", acct: "a-check", amount: -102000, wobble: 12000},
	{day: 17, payee: "p-fernwood", cat: "c-groceries", acct: "a-check", amount: -88000, wobble: 12000},
	{day: 24, payee: "p-fernwood", cat: "c-groceries", acct: "a-check", amount: -97000, wobble: 12000},
	{day: 18, payee: "p-fernwood", cat: "c-groceries", acct: "a-visa", amount: -62000, wobble: 9000, memo: "party supplies"},
	{day: 6, payee: "p-greens", cat: "c-groceries", acct: "a-check", amount: -28000, wobble: 4000},
	{day: 5, payee: "p-bluebird", cat: "c-eating", acct: "a-visa", amount: -18000, wobble: 3000},
	{day: 12, payee: "p-noodle", cat: "c-eating", acct: "a-check", amount: -46000, wobble: 6000, memo: "Fi's birthday"},
	{day: 20, payee: "p-bluebird", cat: "c-eating", acct: "a-visa", amount: -21000, wobble: 3000},
	{day: 7, payee: "p-quickfill", cat: "c-gas", acct: "a-check", amount: -52000, wobble: 5000},
	{day: 21, payee: "p-quickfill", cat: "c-gas", acct: "a-check", amount: -49000, wobble: 5000},
	{day: 14, payee: "p-pharmacy", cat: "c-health", acct: "a-check", amount: -34500, memo: "Fi's allergy refill"},
	{day: 8, payee: "p-swim", cat: "c-activities", acct: "a-check", amount: -60000, memo: "Fi swim term"},
	{day: 11, payee: "p-art", cat: "c-activities", acct: "a-check", amount: -45000, memo: "Wren art class"},
	{
		day: 15, payee: "p-music", cat: "split", acct: "a-check", amount: -15990, memo: "family plan",
		split: []part{{"c-subscriptions", -9990}, {"c-kids", -6000}},
	},
	{day: 26, payee: "p-to-save", acct: "a-check", amount: -150000, transfersTo: "a-save", memo: "to savings"},
}

// transactions is a year of the household's money, up to the day of now.
func transactions(now time.Time) []transaction {
	today := now.Format(time.DateOnly)
	months := monthsUpTo(now)
	var out []transaction
	for k, month := range months {
		first, _ := time.Parse(time.DateOnly, month)
		for n := range monthly {
			e := &monthly[n]
			day := first.AddDate(0, 0, e.day-1).Format(time.DateOnly)
			if day > today {
				continue
			}
			amount := e.amount
			if e.wobble != 0 {
				step := int64((k*7+n*5)%5 - 2)
				if amount < 0 {
					step = -step
				}
				amount += step * e.wobble / 2
			}
			id := fmt.Sprintf("t-%s-%02d", month[:7], n)
			t := transaction{
				line:    line{ID: id, Amount: amount, PayeeID: ptr(e.payee), PayeeName: ptr(payeeNames[e.payee])},
				Date:    day,
				Cleared: "reconciled", Approved: true, AccountID: e.acct, Lines: []line{},
			}
			if e.memo != "" {
				t.Memo = ptr(e.memo)
			}
			if e.cat == "split" {
				t.CategoryID, t.CategoryName = ptr("c-split"), ptr("Split")
				for i, p := range e.split {
					t.Lines = append(t.Lines, line{
						ID: fmt.Sprintf("%s-%d", id, i), TransactionID: id, Amount: p.amount,
						CategoryID: ptr(p.cat), CategoryName: ptr(categoryNames[p.cat]),
					})
				}
			} else if e.cat != "" {
				t.CategoryID, t.CategoryName = ptr(e.cat), ptr(categoryNames[e.cat])
			}
			if e.transfersTo != "" {
				t.TransferAccountID = ptr(e.transfersTo)
			}
			// What is not yet a week old is not reconciled, and the newest
			// has not been looked at.
			if age := now.Sub(first.AddDate(0, 0, e.day-1)); age < 7*24*time.Hour {
				t.Cleared, t.Approved = "cleared", age > 2*24*time.Hour
				if age < 2*24*time.Hour {
					t.Cleared = "uncleared"
				}
			}
			out = append(out, t)
		}
	}
	return out
}

// scheduled is what is set to come: the rent, the music plan split two
// ways, and Fi's swim lessons.
func scheduled(now time.Time) []scheduledTransaction {
	next := func(day int) string {
		d := time.Date(now.Year(), now.Month(), day, 0, 0, 0, 0, time.UTC)
		if !d.After(now) {
			d = d.AddDate(0, 1, 0)
		}
		return d.Format(time.DateOnly)
	}
	started := now.AddDate(-1, 0, 0).Format(time.DateOnly)
	return []scheduledTransaction{
		{
			ID: "sch-rent", DateFirst: started, DateNext: next(1), Frequency: "monthly", Amount: -1850000, AccountID: "a-check",
			PayeeID: ptr("p-landlord"), PayeeName: ptr("Maple Court Rentals"), CategoryID: ptr("c-rent"), CategoryName: ptr("Rent"), Lines: []line{},
		},
		{
			ID: "sch-music", DateFirst: started, DateNext: next(15), Frequency: "monthly", Amount: -15990, AccountID: "a-check",
			PayeeID: ptr("p-music"), PayeeName: ptr("Notes Music"), CategoryID: ptr("c-split"), CategoryName: ptr("Split"), Memo: ptr("family plan"),
			Lines: []line{
				{ID: "sch-music-a", Amount: -9990, CategoryID: ptr("c-subscriptions"), CategoryName: ptr("Subscriptions")},
				{ID: "sch-music-b", Amount: -6000, CategoryID: ptr("c-kids"), CategoryName: ptr("Kids extras"), Memo: ptr("Wren")},
			},
		},
		{
			ID: "sch-swim", DateFirst: started, DateNext: next(8), Frequency: "monthly", Amount: -60000, AccountID: "a-check",
			PayeeID: ptr("p-swim"), PayeeName: ptr("Lakeside Swim Club"), CategoryID: ptr("c-activities"), CategoryName: ptr("Activities"),
			Memo: ptr("Fi swim term"), Lines: []line{},
		},
	}
}
