package money

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// sampleLimit is a category to stay under: what is set aside each month,
// what each earlier month spent (the latest first), and what is spent this
// month day by day (the day of the month and the amount, in milli).
type sampleLimit struct {
	ref, groupRef, group, name string
	budgeted                   int64
	before                     []int64
	spends                     [][2]int64
	// carries keeps what is not spent for the next month, as money put by
	// for something now and then does: its balance grows month on month.
	carries bool
}

// samplePay is what comes in each month: the family is paid on the 1st and
// the 15th, so this month has half of it until the 15th.
const samplePay = 7_400_000

// sampleIncome is what came in in each earlier month, the latest first: a
// year-end bonus came in three months back.
var sampleIncome = []int64{7_400_000, 7_400_000, 8_150_000, 7_400_000, 7_400_000, 7_400_000}

// samplePot is a category being filled: what it aims for, what it held at
// the end of each earlier month (the latest first), and what is put in this
// month.
type samplePot struct {
	ref, name string
	target    int64
	// due is how many months from this one the target is meant to be reached by.
	due       int
	held      []int64
	thisMonth int64
}

var sampleLimits = []sampleLimit{
	{
		ref: "s-groceries", groupRef: "sg-everyday", group: "Everyday", name: "Groceries", budgeted: 800_000,
		before: []int64{786_000, 812_000, 744_000, 790_000, 801_000, 765_000},
		spends: [][2]int64{{1, 96_400}, {4, 73_200}, {8, 118_900}, {11, 64_500}, {15, 141_300}, {18, 52_800}, {22, 99_600}, {25, 87_100}, {29, 76_300}},
	},
	{
		ref: "s-eating", groupRef: "sg-everyday", group: "Everyday", name: "Eating out", budgeted: 250_000,
		before: []int64{231_000, 274_000, 198_000, 240_000, 262_000, 219_000},
		spends: [][2]int64{{2, 38_500}, {6, 64_200}, {9, 27_800}, {13, 83_100}, {16, 31_900}, {20, 71_400}, {27, 45_600}},
	},
	{
		ref: "s-fuel", groupRef: "sg-everyday", group: "Everyday", name: "Fuel", budgeted: 200_000,
		before: []int64{176_000, 189_000, 205_000, 168_000, 181_000, 194_000},
		spends: [][2]int64{{3, 58_000}, {10, 61_500}, {17, 55_200}, {24, 49_700}},
	},
	{
		ref: "s-fun", groupRef: "sg-family", group: "Family", name: "Fun", budgeted: 150_000,
		before: []int64{122_000, 168_000, 91_000, 140_000, 155_000, 110_000},
		spends: [][2]int64{{5, 42_000}, {12, 18_500}, {19, 66_300}, {26, 23_400}},
	},
	{
		ref: "s-pocket", groupRef: "sg-family", group: "Family", name: "Pocket money", budgeted: 80_000,
		before: []int64{80_000, 72_000, 80_000, 64_000, 80_000, 80_000},
		spends: [][2]int64{{7, 20_000}, {14, 20_000}, {21, 20_000}, {28, 20_000}},
	},
	{
		// Put by for birthdays and Christmas, and not touched since: the
		// quiet category a parent is asked about in Admin.
		ref: "s-gifts", groupRef: "sg-family", group: "Family", name: "Gifts", budgeted: 100_000,
		before: []int64{0, 0, 0, 0, 0, 0}, carries: true,
	},
}

// sampleBill is something set to come: who is paid (or pays), how many days
// after the seed's today it next comes, how often, the amount (above zero
// for money in) and the seeded category it comes out of, if any.
type sampleBill struct {
	ref, payee string
	in         int
	every      source.Frequency
	amount     int64
	category   string
}

// sampleBills are the month ahead: the bills a household pays and its two
// pay days, every one after the seed's today.
var sampleBills = []sampleBill{
	{ref: "s-pay", payee: "Payroll", in: 2, every: source.FrequencyEveryOtherWeek, amount: 3_700_000},
	{ref: "s-power", payee: "City Power and Light", in: 3, every: source.FrequencyMonthly, amount: -142_380},
	{ref: "s-streaming", payee: "Streamline TV", in: 5, every: source.FrequencyMonthly, amount: -17_990, category: "s-fun"},
	{ref: "s-internet", payee: "Lakeside Fiber", in: 8, every: source.FrequencyMonthly, amount: -79_000},
	{ref: "s-water", payee: "Water and Sewer", in: 11, every: source.FrequencyEveryOtherMon, amount: -96_450},
	{ref: "s-phone", payee: "Northline Mobile", in: 13, every: source.FrequencyMonthly, amount: -118_000},
	{ref: "s-pay-2", payee: "Payroll", in: 16, every: source.FrequencyEveryOtherWeek, amount: 3_700_000},
	{ref: "s-insurance", payee: "Harbor Auto Insurance", in: 19, every: source.FrequencyMonthly, amount: -163_200},
	{ref: "s-mortgage", payee: "Hometown Mortgage", in: 24, every: source.FrequencyMonthly, amount: -2_150_000},
	{ref: "s-allowance", payee: "Pocket money", in: 27, every: source.FrequencyWeekly, amount: -20_000, category: "s-pocket"},
}

var samplePots = []samplePot{
	{
		ref: "s-emergency", name: "Emergency fund", target: 10_000_000, due: 8,
		held:      []int64{6_900_000, 6_400_000, 5_800_000, 5_300_000, 4_700_000, 4_100_000, 3_600_000, 3_000_000, 2_400_000, 1_800_000, 1_200_000},
		thisMonth: 500_000,
	},
	{
		ref: "s-camp", name: "Summer camp", target: 2_400_000, due: 6,
		held: []int64{1_500_000, 1_250_000, 1_000_000, 750_000, 500_000, 250_000}, thisMonth: 250_000,
	},
}

// Seed writes a sample budget for the wall: six limits with a half year of
// months and this month's spending day by day (one of them put by and not
// touched, which Admin asks about), the month ahead of bills and pay days,
// two savings pots with a year of growth, and what came in each month, so
// every Money tile has something true to draw. It also
// writes the visibility rows a parent would keep under Admin, Visibility, so
// a seeded kid's Money page has a goal and spending money: Fi sees Pocket
// money and Summer camp, Wren sees Fun, and the family shares the Emergency
// fund. The rows are upserts, so seeding twice leaves the same rows. The
// budget itself is not written when it already has months.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	connected, err := budgetConnected(ctx, env.DB)
	if err != nil {
		return err
	}
	if connected {
		// A budget app is set up: its first sync writes every row Money
		// keeps, so nothing seeded goes beside it. The rules still follow
		// what the app has brought, when it has.
		return seedVisibility(ctx, env.DB)
	}
	have, err := listMonths(ctx, env.DB)
	if err != nil {
		return fmt.Errorf("money: seed: %w", err)
	}
	if len(have) > 0 {
		return seedVisibility(ctx, env.DB)
	}
	now := env.Clock.Now()
	this := env.Today.MonthStart()
	save := func(c *category) error {
		if _, err := saveCategory(ctx, env.DB, c, now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
		return nil
	}
	order := 0
	for n := range sampleLimits {
		l := &sampleLimits[n]
		order++
		for back := 0; back < 7; back++ {
			c := category{
				Ref: l.ref, Month: this.AddMonths(-back), GroupRef: l.groupRef, Group: l.group, Name: l.name,
				BudgetedMilli: l.budgeted, SortOrder: order,
			}
			if back == 0 {
				c.SpentMilli = l.spentBy(env.Today.Day)
			} else {
				c.SpentMilli = l.before[back-1]
			}
			c.BalanceMilli = c.BudgetedMilli - c.SpentMilli
			if l.carries {
				c.BalanceMilli = l.carried(back, env.Today.Day)
			}
			if err := save(&c); err != nil {
				return err
			}
		}
		for i, sp := range l.spends {
			day := int(sp[0])
			if day > env.Today.Day {
				break
			}
			t := transaction{
				Ref: fmt.Sprintf("%s-%d", l.ref, i), AccountRef: "s-checking", On: this.AddDays(day - 1), AmountMilli: -sp[1],
				PayeeName: l.name, CategoryRef: l.ref, CategoryName: l.name, Cleared: source.IsCleared, Approved: true,
			}
			if err := saveTransaction(ctx, env.DB, &t, now); err != nil {
				return fmt.Errorf("money: seed: %w", err)
			}
		}
	}
	for back := 0; back <= len(sampleIncome); back++ {
		in := int64(samplePay)
		switch {
		case back > 0:
			in = sampleIncome[back-1]
		case env.Today.Day < 15:
			in = samplePay / 2
		}
		if err := saveIncome(ctx, env.DB, income{Month: this.AddMonths(-back), IncomeMilli: in}, now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
	}
	if err := seedBills(ctx, env, now); err != nil {
		return err
	}
	if err := seedPayees(ctx, env, now); err != nil {
		return err
	}
	// A parent has said Summer camp is money being built up.
	if err := setCategoryKind(ctx, env.DB, "s-camp", chosenBuilding, now); err != nil {
		return fmt.Errorf("money: seed: %w", err)
	}
	if err := seedCheckin(ctx, env, now); err != nil {
		return err
	}
	if err := seedAccounts(ctx, env, now); err != nil {
		return err
	}
	for _, p := range samplePots {
		order++
		for back := 0; back <= len(p.held); back++ {
			var balance int64
			if back == 0 {
				balance = p.held[0] + p.thisMonth
			} else {
				balance = p.held[back-1]
			}
			c := category{
				Ref: p.ref, Month: this.AddMonths(-back), GroupRef: "sg-saving", Group: "Saving", Name: p.name,
				BalanceMilli: balance, SortOrder: order, TargetKind: source.TargetBalance, TargetMilli: p.target,
				TargetPercent: int(min(balance*100/p.target, 100)), TargetDue: kit.Ptr(this.AddMonths(p.due)),
			}
			if back == 0 {
				c.BudgetedMilli = p.thisMonth
			}
			if err := save(&c); err != nil {
				return err
			}
		}
	}
	return seedVisibility(ctx, env.DB)
}

// seedBills writes the month ahead of scheduled bills and pay days, each
// first set up some months ago.
func seedBills(ctx context.Context, env *seed.Env, now time.Time) error {
	names := map[string]string{}
	for i := range sampleLimits {
		names[sampleLimits[i].ref] = sampleLimits[i].name
	}
	for _, b := range sampleBills {
		next := env.Today.AddDays(b.in)
		s := scheduled{
			Ref: b.ref, AccountRef: "s-checking", FirstOn: next.AddMonths(-8), NextOn: next, Every: b.every,
			AmountMilli: b.amount, PayeeName: b.payee, CategoryRef: b.category, CategoryName: names[b.category],
		}
		if err := saveScheduled(ctx, env.DB, &s, now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
	}
	return nil
}

// seedPayees writes who the household pays: every bill's payee and the
// limits the spending goes to.
func seedPayees(ctx context.Context, env *seed.Env, now time.Time) error {
	seen := map[string]bool{}
	names := make([]string, 0, len(sampleBills)+len(sampleLimits))
	for _, b := range sampleBills {
		names = append(names, b.payee)
	}
	for i := range sampleLimits {
		names = append(names, sampleLimits[i].name)
	}
	for n, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		p := payee{Ref: fmt.Sprintf("s-payee-%d", n+1), Name: name}
		if err := savePayee(ctx, env.DB, &p, now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
	}
	return nil
}

// sampleCheckinNotes is what a parent wrote last month, step by step.
var sampleCheckinNotes = []struct{ step, body string }{
	{"goals", "Summer camp is on track. Move $250 a month until June."},
	{"budget", "Groceries ran over. Raise the limit by $50."},
	{"savings", "Emergency fund grew by $500."},
	{"waiting", "Waiting on the insurance refund."},
}

// seedCheckin writes the check-in before the one that is due: finished,
// with a note on each step, so the month just ended shows what was said
// last time. The month just ended is left open.
func seedCheckin(ctx context.Context, env *seed.Env, now time.Time) error {
	month := previousMonth(checkinMonth(env.Today))
	id, err := startCheckin(ctx, env.DB, month, nil, now)
	if err != nil {
		return fmt.Errorf("money: seed: %w", err)
	}
	for _, n := range sampleCheckinNotes {
		if err := setCheckinNote(ctx, env.DB, id, n.step, n.body, nil, now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
	}
	if err := finishCheckin(ctx, env.DB, id, nil, now); err != nil {
		return fmt.Errorf("money: seed: %w", err)
	}
	return nil
}

// spentBy is what has been spent from the limit by a day of the month.
func (l *sampleLimit) spentBy(day int) int64 {
	var total int64
	for _, sp := range l.spends {
		if int(sp[0]) <= day {
			total += sp[1]
		}
	}
	return total
}

// carried is what a limit that carries holds at the end of a month some
// months back: everything set aside since the oldest month seeded, less
// what was spent.
func (l *sampleLimit) carried(back, today int) int64 {
	var held int64
	for month := len(l.before); month >= back; month-- {
		spent := l.spentBy(today)
		if month > 0 {
			spent = l.before[month-1]
		}
		held += l.budgeted - spent
	}
	return held
}

// visibilityRule says who sees one category, by the ref the seeded budget
// gives it or the ref the stand-in budget app gives the same kind of thing.
type visibilityRule struct {
	seeded, standIn string
	people          []string
}

// sampleVisibility is who sees which category. A rule is written only when
// its category is in the budget, so a real budget app's own refs never get
// a rule that points nowhere.
var sampleVisibility = []visibilityRule{
	{seeded: "s-pocket", standIn: "c-activities", people: []string{"Fi"}},
	{seeded: "s-camp", standIn: "c-vacation", people: []string{"Fi"}},
	{seeded: "s-fun", standIn: "c-kids", people: []string{"Wren"}},
	{seeded: "s-emergency", standIn: "c-savings"},
}

// budgetConnected is whether a budget app is set up: its sync owns the
// budget rows, so the seed leaves them to it.
func budgetConnected(ctx context.Context, db *store.DB) (bool, error) {
	in, err := db.Integration(ctx, ynab.Key)
	if err != nil {
		return false, fmt.Errorf("money: seed: %w", err)
	}
	return len(in.Settings) > 0 || in.OKAt != nil, nil
}

// seedVisibility says who sees which category, by the same rows the
// Visibility screen saves, through kit.ShowAtStart. It writes a rule only for
// a category the budget has, by the seeded ref or the stand-in's, and none
// for a real budget's. A category that has a rule keeps it: seeding again
// never replaces what a parent set.
func seedVisibility(ctx context.Context, db *store.DB) error {
	refs, err := store.QueryAll(ctx, db, "list budget refs", store.Value[string], `SELECT DISTINCT outside_ref FROM money_categories`)
	if err != nil {
		return fmt.Errorf("money: seed: %w", err)
	}
	have := map[string]bool{}
	for _, r := range refs {
		have[r] = true
	}
	ids := map[string]int64{}
	return db.InTx(ctx, func(tx store.Tx) error {
		for _, r := range sampleVisibility {
			ref := r.seeded
			if !have[ref] {
				ref = r.standIn
			}
			if !have[ref] {
				continue
			}
			thing := categoryThing(ref)
			held, err := store.VisibilityRulesOf(ctx, tx, []string{thing})
			if err != nil {
				return fmt.Errorf("money: seed: %w", err)
			}
			if len(held) > 0 {
				continue
			}
			a := kit.EveryoneRule()
			if len(r.people) > 0 {
				var people []int64
				for _, name := range r.people {
					id, ok := ids[name]
					if !ok {
						p, err := db.PersonByName(ctx, name)
						if err != nil {
							return fmt.Errorf("money: seed: %s: %w", name, err)
						}
						id = p.ID
						ids[name] = id
					}
					people = append(people, id)
				}
				a = kit.OnlyPeople(people...)
			}
			if err := kit.ShowAtStart(ctx, tx, ID, a, thing); err != nil {
				return fmt.Errorf("money: seed: %w", err)
			}
		}
		return nil
	})
}

// sampleAccounts is what the household keeps in the budget app: money to
// spend from, a savings account and a card that is owed.
var sampleAccounts = []account{
	{Ref: "s-checking", Name: "Checking", Kind: source.AccountChecking, OnBudget: true, BalanceMilli: 4_820_000},
	{Ref: "s-savings", Name: "Savings", Kind: source.AccountSavings, OnBudget: true, BalanceMilli: 9_150_000},
	{Ref: "s-cash", Name: "Cash", Kind: source.AccountCash, OnBudget: true, BalanceMilli: 240_000},
	{Ref: "s-card", Name: "Credit card", Kind: source.AccountCreditCard, OnBudget: true, BalanceMilli: -1_462_000},
}

// seedAccounts writes the sample accounts.
func seedAccounts(ctx context.Context, env *seed.Env, now time.Time) error {
	for i := range sampleAccounts {
		if err := saveAccount(ctx, env.DB, &sampleAccounts[i], now); err != nil {
			return fmt.Errorf("money: seed: %w", err)
		}
	}
	return nil
}
