package money_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A group is a thing of its own: a reader given one category of it is sent
// that category under the whole budget, with no group name and no row for
// the group, until a parent gives them the group too. Every reader is a row
// under each rule, in a world of its own.
func TestAGroupIsSentOnlyToWhoMaySeeIt(t *testing.T) {
	t.Parallel()
	readers := []string{"a parent", "Fi", "Wren", "the wall", "a locked wall", "a reading token", "a writing token"}
	// all is what a parent is sent: every category by its group, and a row
	// for each group that holds a limit.
	all := sent{
		categories: map[string]string{
			"Groceries": "Everyday", "Eating out": "Everyday", "Christmas": "Everyday",
			"Fi's pocket money": "Kids", "Summer camp": "Saving",
		},
		groups: []string{"money.group.g-everyday", "money.group.g-kids"},
	}
	nothing := sent{categories: map[string]string{}, groups: []string{}}
	for _, tc := range []struct {
		name  string
		rules []rule
		// want is what each reader is sent; a reader not named is sent
		// nothing.
		want map[string]sent
	}{
		{name: "no rule", want: map[string]sent{"a parent": all}},
		{
			name:  "Fi's pocket money for Fi",
			rules: []rule{{"money.category.c-pocket", wire.VisibilityInput{Audience: "people"}}},
			want: map[string]sent{
				"a parent": all,
				"Fi":       {categories: map[string]string{"Fi's pocket money": ""}, groups: []string{}},
			},
		},
		{
			name:  "the Kids group for Fi",
			rules: []rule{{"money.group.g-kids", wire.VisibilityInput{Audience: "people"}}},
			want: map[string]sent{
				"a parent": all,
				"Fi":       {categories: map[string]string{"Fi's pocket money": "Kids"}, groups: []string{"money.group.g-kids"}},
			},
		},
		{
			name: "Fi's pocket money for Fi, and the Kids group for the parents",
			rules: []rule{
				{"money.category.c-pocket", wire.VisibilityInput{Audience: "people"}},
				{"money.group.g-kids", wire.VisibilityInput{Audience: "parents"}},
			},
			want: map[string]sent{
				"a parent": all,
				"Fi":       {categories: map[string]string{"Fi's pocket money": ""}, groups: []string{}},
			},
		},
		{
			name:  "Groceries for everyone",
			rules: []rule{{"money.category.c-groceries", wire.VisibilityInput{Audience: "everyone"}}},
			want: map[string]sent{
				"a parent": all, "Fi": {categories: map[string]string{"Groceries": ""}, groups: []string{}},
				"Wren":            {categories: map[string]string{"Groceries": ""}, groups: []string{}},
				"the wall":        {categories: map[string]string{"Groceries": ""}, groups: []string{}},
				"a locked wall":   {categories: map[string]string{"Groceries": ""}, groups: []string{}},
				"a reading token": {categories: map[string]string{"Groceries": ""}, groups: []string{}},
				"a writing token": {categories: map[string]string{"Groceries": ""}, groups: []string{}},
			},
		},
		{
			name:  "the whole budget for everyone",
			rules: []rule{{"money.budget", wire.VisibilityInput{Audience: "everyone"}}},
			want: map[string]sent{
				"a parent": all, "Fi": all, "Wren": all, "the wall": all, "a locked wall": all,
				"a reading token": all, "a writing token": all,
			},
		},
	} {
		for _, reader := range readers {
			t.Run(tc.name+", "+reader, func(t *testing.T) {
				t.Parallel()
				env := moduletest.New(t)
				keepBudget(t, env)
				for _, r := range tc.rules {
					if r.in.Audience == "people" {
						r.in.PersonIDs = []int64{env.Person(t, "Fi").ID}
					}
					apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+r.thing, r.in), http.StatusOK)
				}
				want, ok := tc.want[reader]
				if !ok {
					want = nothing
				}
				raw, budget := decodeRaw[wire.MoneyBudget](t, apitest.Do(t, readerOf(t, env, reader), http.MethodGet, "/api/v1/money/budget", nil))
				got := sent{categories: map[string]string{}, groups: []string{}}
				for _, c := range budget.Categories {
					got.categories[c.Name] = c.Group
				}
				for _, g := range budget.Groups {
					got.groups = append(got.groups, g.ID)
				}
				if !maps.Equal(got.categories, want.categories) || !slices.Equal(got.groups, want.groups) {
					t.Fatalf("%s is sent %+v, want %+v: %s", reader, got, want, raw)
				}
				// A limit sent with no group still counts in the whole.
				limits := slices.ContainsFunc(slices.Collect(maps.Keys(want.categories)), func(name string) bool { return name != "Summer camp" })
				if limits && budget.Total == nil {
					t.Fatalf("%s is sent no total: %s", reader, raw)
				}
			})
		}
	}
}

// sent is what a reader is sent of the budget's groups: each category's
// group name by the category's name, and the ids of the group rows.
type sent struct {
	categories map[string]string
	groups     []string
}
