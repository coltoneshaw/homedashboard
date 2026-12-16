package money

import (
	"context"
	"encoding/hex"
	"fmt"
	"hash/fnv"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// The things Money keeps that a parent can show to some of the family.
const (
	budgetThing   = "money.budget"
	accountsThing = "money.accounts"
)

// groupThing names a group of categories. The budget gives a group no id of
// its own, only its name, so the id is made from the name: renaming a group
// in the budget makes it a new thing, with no rule.
func groupThing(name string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	return "money.group." + hex.EncodeToString(h.Sum(nil))
}

// categoryThing names one category, by the budget's own id for it.
func categoryThing(ref string) string { return "money.category." + ref }

// accountThing names one account, by the budget's own id for it.
func accountThing(ref string) string { return "money.account." + ref }

// Things are the budget as the budget app arranges it (its groups, and the
// categories in each) and the accounts. Every one is the parents' alone
// until a parent gives it to someone: a child's own category, say.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	categories, err := listCategoryNames(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: things: %w", err)
	}
	accounts, err := listAccounts(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("money: things: %w", err)
	}
	out := []home.Thing{{ID: budgetThing, Name: "Budget"}}
	listed := map[string]bool{}
	for _, c := range categories {
		group := groupThing(c.Group)
		if !listed[group] {
			listed[group] = true
			name := c.Group
			if name == "" {
				name = "No group"
			}
			out = append(out, home.Thing{ID: group, Name: name, Parent: budgetThing})
		}
		out = append(out, home.Thing{ID: categoryThing(c.Ref), Name: c.Name, Parent: group})
	}
	out = append(out, home.Thing{ID: accountsThing, Name: "Accounts"})
	for i := range accounts {
		if !accounts[i].Closed {
			out = append(out, home.Thing{ID: accountThing(accounts[i].Ref), Name: accounts[i].Name, Parent: accountsThing})
		}
	}
	return out, nil
}
