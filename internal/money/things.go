package money

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// The things Money keeps that a parent can show to some of the family.
const (
	budgetThing   = "money.budget"
	accountsThing = "money.accounts"
	// ledgerThing is the transactions and what is scheduled: who is paid
	// and when. It holds no category, so giving a child a category never
	// shows them where the family's money goes.
	ledgerThing = "money.ledger"
	// flowThing is money in against money out. It stands on its own and
	// not under the budget: a share of the family's income says more than
	// any category does, so giving someone the whole budget does not give
	// them this.
	flowThing = "money.flow"
)

// groupThing names a group of categories, by the budget's own id for it:
// renaming the group in the budget leaves its rule where it was.
func groupThing(ref string) string { return "money.group." + ref }

// categoryThing names one category, by the budget's own id for it.
func categoryThing(ref string) string { return "money.category." + ref }

// accountThing names one account, by the budget's own id for it.
func accountThing(ref string) string { return "money.account." + ref }

// chainOf is a category as kit.Sees is asked about it: itself, the group it is
// in, the budget. A category of a month read before groups were kept by
// their id has no group to name until that month is read again, and sits in
// the budget itself.
func chainOf(ref, groupRef string) []string {
	if groupRef == "" {
		return []string{categoryThing(ref), budgetThing}
	}
	return []string{categoryThing(ref), groupThing(groupRef), budgetThing}
}

// chain is the category's own chain.
func (c *namedCategory) chain() []string { return chainOf(c.Ref, c.GroupRef) }

// Things are the budget as the budget app arranges it (its groups, and the
// categories in each), the transactions and bills, and the accounts. Every
// one is the parents' alone until a parent gives it to someone: a child's
// own category, say.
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
		in := c.chain()
		// A group is listed once, before the first category in it.
		if group := in[1]; group != budgetThing && !listed[group] {
			listed[group] = true
			name := c.Group
			if name == "" {
				name = "No group"
			}
			out = append(out, home.Thing{ID: group, Name: name, Parent: budgetThing})
		}
		out = append(out, home.Thing{ID: in[0], Name: c.Name, Parent: in[1]})
	}
	out = append(out, home.Thing{ID: ledgerThing, Name: "Transactions and bills"}, home.Thing{ID: flowThing, Name: "Money in and out"},
		home.Thing{ID: accountsThing, Name: "Accounts"})
	for i := range accounts {
		if !accounts[i].Closed {
			out = append(out, home.Thing{ID: accountThing(accounts[i].Ref), Name: accounts[i].Name, Parent: accountsThing})
		}
	}
	return out, nil
}
