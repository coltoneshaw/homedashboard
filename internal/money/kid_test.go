package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The family of these tests: Alex is the parent, Jo and Fi are the kids.
type kidFamily struct {
	alex, jo, fi store.Person
}

func aKidFamily(t *testing.T, db *store.DB) kidFamily {
	t.Helper()
	person := func(name, initial, color, role string, order int) store.Person {
		t.Helper()
		p, err := db.PersonCreate(t.Context(), store.PersonParams{
			Name: name, Initial: initial, Color: color, Role: role, SortOrder: order, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return kidFamily{
		alex: person("Alex", "A", "#4c6ef5", "parent", 1),
		jo:   person("Jo", "J", "#e8590c", "kid", 2),
		fi:   person("Fi", "F", "#2f9e44", "kid", 3),
	}
}

// keepKidBudget keeps six months of a budget in which each kid has a goal and
// spending money, the family has a shared goal and the parents have a goal
// and groceries. Each month ends further along; the amounts are large on
// purpose, so one that reached an answer would show.
func keepKidBudget(t *testing.T, env *apitest.Env) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	this := dates.Of(apitest.Now).MonthStart()
	for back := range 6 {
		month := this.AddMonths(-back)
		climbed := 80 - back*10
		save := func(ref, group, name string, budgeted, spent int64, pot bool, percent int) {
			t.Helper()
			c := money.Category{
				Ref: ref, Month: month, GroupRef: "g-" + group, Group: group, Name: name,
				BudgetedMilli: budgeted, SpentMilli: spent, BalanceMilli: budgeted - spent,
			}
			if pot {
				c.TargetKind, c.TargetMilli, c.TargetPercent = source.TargetBalance, 1_234_567_000, percent
				c.BalanceMilli = 987_654_000
			}
			if err := money.SaveCategory(ctx, env.DB, &c); err != nil {
				t.Fatal(err)
			}
		}
		save("c-jo-bike", "Jo", "Jo's bike", 100_000, 0, true, climbed)
		save("c-jo-pocket", "Jo", "Jo's pocket money", 40_000, 18_000, false, 0)
		save("c-fi-camp", "Fi", "Fi's camp", 100_000, 0, true, climbed/2)
		save("c-fi-pocket", "Fi", "Fi's pocket money", 40_000, 39_000, false, 0)
		save("c-holiday", "Family", "Summer holiday", 50_000, 0, true, 62)
		save("c-nest", "Parents", "Alex's nest egg", 50_000, 0, true, 33)
		save("c-groceries", "Everyday", "Groceries", 800_000, 412_340, false, 0)
	}
	buy := func(ref, category string, on dates.Date) {
		t.Helper()
		tr := money.Transaction{Ref: ref, AccountRef: "a-check", On: on, AmountMilli: -7_654_000, CategoryRef: category, Approved: true, Cleared: source.Uncleared}
		if err := money.SaveTransaction(ctx, env.DB, &tr); err != nil {
			t.Fatal(err)
		}
	}
	monday := dates.Of(apitest.Now).Monday()
	buy("t-jo-1", "c-jo-pocket", monday)
	buy("t-jo-2", "c-jo-pocket", monday.AddDays(0))
	buy("t-jo-old", "c-jo-pocket", monday.AddDays(-3))
	buy("t-fi-1", "c-fi-pocket", monday)
	if err := money.SaveScheduled(ctx, env.DB, &money.Scheduled{
		Ref: "s-rent", AccountRef: "a-check", FirstOn: monday, NextOn: monday.AddDays(2), Every: source.FrequencyMonthly,
		AmountMilli: -1_500_000, PayeeName: "Rent",
	}); err != nil {
		t.Fatal(err)
	}
}

// giveKidBudget says who sees what: each kid their own two categories, and
// everyone the summer holiday.
func giveKidBudget(t *testing.T, env *apitest.Env, family kidFamily) {
	t.Helper()
	parent := env.AsPerson(t, family.alex.ID)
	rule := func(thing string, in wire.VisibilityInput) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing, in), http.StatusOK)
	}
	for kid, refs := range map[int64][]string{family.jo.ID: {"c-jo-bike", "c-jo-pocket"}, family.fi.ID: {"c-fi-camp", "c-fi-pocket"}} {
		for _, ref := range refs {
			rule("money.category."+ref, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kid}})
		}
	}
	rule("money.category.c-holiday", wire.VisibilityInput{Audience: "everyone"})
	// What the family is paid and pays is given to everyone; a kid still is
	// not sent it.
	rule("money.ledger", wire.VisibilityInput{Audience: "everyone"})
}

func readKid(t *testing.T, c *apitest.Client) (wire.MoneyKid, string) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/kid", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var kid wire.MoneyKid
	if err := json.Unmarshal(raw, &kid); err != nil {
		t.Fatal(err)
	}
	return kid, string(raw)
}

// Money sends a kid only what is theirs, as shares and words.
func TestAKidIsSentTheirOwnGoalAndSpendingMoney(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	keepKidBudget(t, env)
	giveKidBudget(t, env, family)

	jo, raw := readKid(t, env.AsPerson(t, family.jo.ID))
	if jo.Goal == nil || jo.Goal.Name != "Jo's bike" || jo.Goal.Percent != 80 || jo.Goal.Words == "" ||
		len(jo.Goal.Climb) != 6 || jo.Goal.Climb[0].Percent != 30 || jo.Goal.Climb[5].Percent != 80 ||
		jo.Goal.Streak != 6 || len(jo.Goal.LastSix) != 6 || jo.Goal.DoneBy == nil {
		t.Fatalf("Jo's goal: %+v", jo.Goal)
	}
	// 18,000 of the 40,000 set aside is spent: 55 left.
	if jo.Spending == nil || jo.Spending.Left != 55 || jo.Spending.Words != "Room to spare" ||
		jo.Spending.BuysThisWeek != 2 || !slices.Equal(jo.Spending.BuysByDay, []int{2, 0, 0, 0, 0, 0, 0}) ||
		len(jo.Spending.KeptByMonth) != 5 {
		t.Fatalf("Jo's spending money: %+v", jo.Spending)
	}
	// The family's goal is the only other thing: not Fi's, not the parents'.
	if len(jo.Family) != 1 || jo.Family[0].Name != "Summer holiday" || jo.Family[0].Percent != 62 || jo.Family[0].Words != "On track" {
		t.Fatalf("the family's goals: %+v", jo.Family)
	}
	if jo.Gone != 45 || jo.DaysLeft != 18 {
		t.Fatalf("the month: gone %d, left %d", jo.Gone, jo.DaysLeft)
	}
	// Never an amount, and nothing of a sibling or the parents.
	if regexp.MustCompile(`\d{5,}|milli|budgeted|spent|Fi|Alex|nest|Groceries|Rent`).MatchString(raw) {
		t.Fatalf("what is not Jo's, or an amount, in the answer: %s", raw)
	}

	fi, raw := readKid(t, env.AsPerson(t, family.fi.ID))
	if fi.Goal == nil || fi.Goal.Name != "Fi's camp" || fi.Spending == nil || fi.Spending.Left != 2 ||
		fi.Spending.Words != "Nearly gone" || fi.Spending.BuysThisWeek != 1 {
		t.Fatalf("Fi's money: %+v %+v", fi.Goal, fi.Spending)
	}
	if regexp.MustCompile(`Jo|bike|\d{5,}`).MatchString(raw) {
		t.Fatalf("what is not Fi's in the answer: %s", raw)
	}
}

// Only a kid signed in as themselves is answered: not the wall with nobody
// signed in, not a parent, not a token, not a stranger.
func TestOnlyAKidSignedInIsSentTheirMoney(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	keepKidBudget(t, env)
	giveKidBudget(t, env, family)
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		want   int
	}{
		{"a wall with nobody signed in", env.AsDevice(t), http.StatusForbidden},
		{"a parent", env.AsPerson(t, family.alex.ID), http.StatusForbidden},
		{"a token that reads", env.AsService(t, "read"), http.StatusForbidden},
		{"a token with the admin scope", env.AsService(t, "admin"), http.StatusForbidden},
		{"nobody", env.Anonymous(), http.StatusUnauthorized},
		{"a kid at the wall with their PIN session", env.AsPerson(t, family.jo.ID), http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodGet, "/api/v1/money/kid", nil)
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			apitest.WantStatus(t, resp, tc.want)
			if tc.want != http.StatusOK && regexp.MustCompile(`bike|pocket|holiday`).Match(raw) {
				t.Fatalf("something of a kid's in a refusal: %s", raw)
			}
		})
	}
	// A kid's PIN session on the device is the kid's alone: a sibling's
	// session is sent the sibling's.
	if jo, _ := readKid(t, env.AsPerson(t, family.jo.ID)); jo.Goal.Name != "Jo's bike" {
		t.Fatalf("Jo is sent %+v", jo.Goal)
	}
}

// A kid with no goal or no spending category is sent an answer without them.
func TestAKidWithNothingGivenIsSentAnEmptyAnswer(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	// No budget at all, then a budget nobody was given a category of.
	for _, kept := range []bool{false, true} {
		if kept {
			keepKidBudget(t, env)
		}
		got, _ := readKid(t, env.AsPerson(t, family.jo.ID))
		if got.Goal != nil || got.Spending != nil || len(got.Family) != 0 || got.Family == nil {
			t.Fatalf("a kid with nothing given (budget kept: %v): %+v", kept, got)
		}
	}
	// Only a goal.
	parent := env.AsPerson(t, family.alex.ID)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/money.category.c-jo-bike",
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{family.jo.ID}}), http.StatusOK)
	got, _ := readKid(t, env.AsPerson(t, family.jo.ID))
	if got.Goal == nil || got.Spending != nil {
		t.Fatalf("a kid with only a goal: %+v", got)
	}
}

// What a kid is sent of the rest of Money has nothing of the family's
// budget, a sibling's or the ledger in it, however it was given.
func TestAKidIsSentNothingOfTheFamilyBudget(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	keepKidBudget(t, env)
	giveKidBudget(t, env, family)
	// The whole budget and the parents' group are also open to everyone.
	parent := env.AsPerson(t, family.alex.ID)
	for _, thing := range []string{"money.budget", "money.group.g-Everyday"} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing,
			wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
	}
	jo := env.AsPerson(t, family.jo.ID)

	resp := apitest.Do(t, jo, http.MethodGet, "/api/v1/money/budget", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	budget := apitest.Decode[wire.MoneyBudget](t, resp)
	names := make([]string, 0, len(budget.Categories))
	for _, c := range budget.Categories {
		names = append(names, c.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"Jo's bike", "Jo's pocket money"}) {
		t.Fatalf("the categories a kid is sent: %v", names)
	}
	if len(budget.Groups) != 0 || budget.Total != nil || len(budget.Went) != 0 {
		t.Fatalf("a kid is sent the family's totals: %+v %+v %+v", budget.Groups, budget.Total, budget.Went)
	}

	coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, jo, http.MethodGet, "/api/v1/money/coming", nil))
	// Given the ledger, a kid is told who is paid and when, and no category.
	if len(coming.Items) != 1 || coming.Items[0].Category != "" {
		t.Fatalf("a kid is sent what is scheduled: %+v", coming.Items)
	}
	apitest.WantStatus(t, apitest.Do(t, jo, http.MethodGet, "/api/v1/money/review", nil), http.StatusOK)
	review := apitest.Decode[wire.MoneyReview](t, apitest.Do(t, jo, http.MethodGet, "/api/v1/money/review", nil))
	if review != (wire.MoneyReview{}) {
		t.Fatalf("a kid is sent what waits for a parent: %+v", review)
	}
	// The same, still, for a parent.
	if coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/coming", nil)); len(coming.Items) != 1 {
		t.Fatalf("a parent is sent what is scheduled: %+v", coming.Items)
	}
}

// A kid signed in as themselves is let open the Money page, which for them
// is their own screen; nobody else is let in who was not before.
func TestAKidIsListedTheMoneyPageAndNobodyElseNewly(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		want   bool
	}{
		{"a kid with their PIN session", env.AsPerson(t, family.jo.ID), true},
		{"a sibling with their PIN session", env.AsPerson(t, family.fi.ID), true},
		{"a parent", env.AsPerson(t, family.alex.ID), true},
		{"a wall with nobody signed in", env.AsDevice(t), false},
		{"a token that reads", env.AsService(t, "read"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodGet, "/api/v1/modules", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			var list wire.ModuleList
			if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			got := false
			for _, m := range list.Modules {
				if m.ID == "money" {
					got = slices.Contains(m.Pages, "/money")
				}
			}
			if got != tc.want {
				t.Fatalf("/money listed: %v, want %v", got, tc.want)
			}
		})
	}
}
