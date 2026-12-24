package money_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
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
	if jo.Gone != 45 || jo.DaysLeft != 17 {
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
		{"a parent", env.AsPerson(t, family.alex.ID), http.StatusUnprocessableEntity},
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

// A parent signed in as a person reads one kid's view with personId: the
// kid's own, by the kid's rules, with nothing a parent alone sees. Everyone
// else is refused as before.
func TestAParentReadsAKidsViewByName(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := aKidFamily(t, env.DB)
	keepKidBudget(t, env)
	giveKidBudget(t, env, family)
	gone, err := env.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Old", Initial: "O", Color: "#ae3ec9", Role: "kid", SortOrder: 9, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		query  string
		want   int
		goal   string
	}{
		{"a parent for Jo", env.AsPerson(t, family.alex.ID), "?personId=%d", http.StatusOK, "Jo's bike"},
		{"a parent for Fi", env.AsPerson(t, family.alex.ID), "?personId=%d", http.StatusOK, "Fi's camp"},
		{"a parent with no one named", env.AsPerson(t, family.alex.ID), "", http.StatusUnprocessableEntity, ""},
		{"a parent naming a parent", env.AsPerson(t, family.alex.ID), "?personId=%d", http.StatusUnprocessableEntity, ""},
		{"a parent naming someone who left", env.AsPerson(t, family.alex.ID), "?personId=%d", http.StatusUnprocessableEntity, ""},
		{"a parent naming nobody known", env.AsPerson(t, family.alex.ID), "?personId=99999", http.StatusUnprocessableEntity, ""},
		{"a kid with no one named", env.AsPerson(t, family.jo.ID), "", http.StatusOK, "Jo's bike"},
		{"a kid naming themselves", env.AsPerson(t, family.jo.ID), "?personId=%d", http.StatusOK, "Jo's bike"},
		{"a kid naming a sibling", env.AsPerson(t, family.jo.ID), "?personId=%d", http.StatusForbidden, ""},
		{"a wall with nobody signed in", env.AsDevice(t), "?personId=%d", http.StatusForbidden, ""},
		{"a token with the admin scope", env.AsService(t, "admin"), "?personId=%d", http.StatusForbidden, ""},
		{"a token that reads", env.AsService(t, "read"), "?personId=%d", http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := map[string]int64{
				"a parent for Jo": family.jo.ID, "a parent for Fi": family.fi.ID, "a parent naming a parent": family.alex.ID,
				"a parent naming someone who left": gone.ID, "a kid naming themselves": family.jo.ID,
			}[tc.name]
			if target == 0 {
				target = family.fi.ID
			}
			q := tc.query
			if strings.Contains(q, "%d") {
				q = fmt.Sprintf(q, target)
			}
			resp := apitest.Do(t, tc.client, http.MethodGet, "/api/v1/money/kid"+q, nil)
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			apitest.WantStatus(t, resp, tc.want)
			if tc.want != http.StatusOK {
				if regexp.MustCompile(`bike|pocket|holiday|camp`).Match(raw) {
					t.Fatalf("something of a kid's in a refusal: %s", raw)
				}
				return
			}
			var kid wire.MoneyKid
			if err := json.Unmarshal(raw, &kid); err != nil {
				t.Fatal(err)
			}
			if kid.Goal == nil || kid.Goal.Name != tc.goal {
				t.Fatalf("goal %+v, want %q", kid.Goal, tc.goal)
			}
			// Nothing of the parents' or the family's budget.
			if regexp.MustCompile(`nest|Groceries|Rent`).Match(raw) {
				t.Fatalf("the family budget is in a kid's view: %s", raw)
			}
		})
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

// What a kid is sent of the rest of Money is what the wall is sent and what
// names them: nothing of a sibling's or the parents', however it was given.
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
	// What is for everyone (the whole budget) and what names Jo, and not
	// Alex's own, nor what is for the parents.
	if !slices.Equal(names, []string{"Alex's nest egg", "Groceries", "Jo's bike", "Jo's pocket money", "Summer holiday"}) {
		t.Fatalf("the categories a kid is sent: %v", names)
	}
	wall := apitest.Decode[wire.MoneyBudget](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/money/budget", nil))
	if len(budget.Groups) < len(wall.Groups) || budget.Total == nil || len(budget.Went) < len(wall.Went) {
		t.Fatalf("a kid is sent less than the wall: %+v %+v %+v", budget.Groups, budget.Total, budget.Went)
	}

	coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, jo, http.MethodGet, "/api/v1/money/coming", nil))
	// Given the ledger, a kid is told who is paid and when, and no category.
	if coming.Items == nil || len(*coming.Items) != 1 || (*coming.Items)[0].Category != "" || coming.IsMoreForParents {
		t.Fatalf("a kid is sent what is scheduled: %+v", coming)
	}
	// Given the ledger, a kid is sent the counts too: nothing waits.
	review := apitest.Decode[wire.MoneyReview](t, apitest.Do(t, jo, http.MethodGet, "/api/v1/money/review", nil))
	if review.Unapproved == nil || *review.Unapproved != 0 || review.Uncategorized == nil || *review.Uncategorized != 0 || review.IsMoreForParents {
		t.Fatalf("a kid is sent what waits for a parent: %+v", review)
	}
	// The same, still, for a parent.
	if coming := apitest.Decode[wire.MoneyComing](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/money/coming", nil)); coming.Items == nil || len(*coming.Items) != 1 {
		t.Fatalf("a parent is sent what is scheduled: %+v", coming.Items)
	}
}

// A child signed in as themselves has their own Money screen, a thing under
// the Money page: with no rule they are sent the page and answered
// GET /money/kid, and a parent's rule on the page or on the screen decides,
// the nearer one first. Nobody else gains it.
func TestAKidsMoneyScreenFollowsAParentsRules(t *testing.T) {
	t.Parallel()
	type rule struct {
		thing    string
		audience string
		people   func(kidFamily) []int64
	}
	only := func(pick func(kidFamily) store.Person) func(kidFamily) []int64 {
		return func(f kidFamily) []int64 { return []int64{pick(f).ID} }
	}
	jo := only(func(f kidFamily) store.Person { return f.jo })
	for _, tc := range []struct {
		name  string
		rules []rule
		// who is asking; wantPage and wantKid are the answers for each.
		cases []struct {
			who  string
			page bool
			kid  int
		}
	}{
		{"no rule", nil, []struct {
			who  string
			page bool
			kid  int
		}{
			{"parent", true, http.StatusUnprocessableEntity},
			{"the kid", true, http.StatusOK},
			{"a sibling", true, http.StatusOK},
			{"face tap, no PIN", true, http.StatusOK},
			{"bare wall", false, http.StatusForbidden},
			{"read token", false, http.StatusForbidden},
		}},
		{"page for the parents", []rule{{"money.page", "parents", nil}}, []struct {
			who  string
			page bool
			kid  int
		}{
			{"parent", true, http.StatusUnprocessableEntity},
			{"the kid", false, http.StatusForbidden},
			{"a sibling", false, http.StatusForbidden},
			{"face tap, no PIN", false, http.StatusForbidden},
			{"bare wall", false, http.StatusForbidden},
		}},
		{"page for Jo only", []rule{{"money.page", "people", jo}}, []struct {
			who  string
			page bool
			kid  int
		}{
			{"the kid", true, http.StatusOK},
			{"a sibling", false, http.StatusForbidden},
		}},
		{"kid screen for the parents", []rule{{"money.page.kid", "parents", nil}}, []struct {
			who  string
			page bool
			kid  int
		}{
			{"parent", true, http.StatusUnprocessableEntity},
			{"the kid", false, http.StatusForbidden},
			{"a sibling", false, http.StatusForbidden},
			{"face tap, no PIN", false, http.StatusForbidden},
		}},
		{"kid screen for everyone under a closed page", []rule{
			{"money.page", "parents", nil}, {"money.page.kid", "everyone", nil},
		}, []struct {
			who  string
			page bool
			kid  int
		}{
			{"the kid", true, http.StatusOK},
			{"a sibling", true, http.StatusOK},
			{"bare wall", false, http.StatusForbidden},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			family := aKidFamily(t, env.DB)
			parent := env.AsPerson(t, family.alex.ID)
			for _, r := range tc.rules {
				in := wire.VisibilityInput{Audience: r.audience}
				if r.people != nil {
					in.PersonIDs = r.people(family)
				}
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+r.thing, in), http.StatusOK)
			}
			clients := map[string]func() *apitest.Client{
				"parent":    func() *apitest.Client { return parent },
				"the kid":   func() *apitest.Client { return env.AsPerson(t, family.jo.ID) },
				"a sibling": func() *apitest.Client { return env.AsPerson(t, family.fi.ID) },
				"face tap, no PIN": func() *apitest.Client {
					wall := env.AsDevice(t)
					apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/face",
						wire.StartFaceSession{PersonID: family.jo.ID}), http.StatusOK)
					return wall
				},
				"bare wall":  func() *apitest.Client { return env.AsDevice(t) },
				"read token": func() *apitest.Client { return env.AsService(t, "read") },
			}
			for _, c := range tc.cases {
				client := clients[c.who]()
				resp := apitest.Do(t, client, http.MethodGet, "/api/v1/modules", nil)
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
				if got != c.page {
					t.Errorf("%s: /money listed: %v, want %v", c.who, got, c.page)
				}
				kid := apitest.Do(t, client, http.MethodGet, "/api/v1/money/kid", nil)
				apitest.WantStatus(t, kid, c.kid)
				_ = kid.Body.Close()
			}
		})
	}
}

// The days left in a month are the days after today, as the family's tile
// counts them: the kid's tile once counted today as well and read one more.
func TestDaysLeft(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		today dates.Date
		want  int
	}{
		"first day":         {dates.New(2027, 1, 1), 30},
		"a middle day":      {dates.New(2027, 1, 14), 17},
		"last day":          {dates.New(2027, 1, 31), 0},
		"leap February":     {dates.New(2028, 2, 10), 19},
		"leap February end": {dates.New(2028, 2, 29), 0},
		"plain February":    {dates.New(2027, 2, 1), 27},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := money.DaysLeft(tc.today); got != tc.want {
				t.Fatalf("days left on %v: %d, want %d", tc.today, got, tc.want)
			}
		})
	}
}
