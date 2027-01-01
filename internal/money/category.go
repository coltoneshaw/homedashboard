package money

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// One category in money, for a parent, and which categories are there for
// another module that keeps a link to one (home.MoneySeer). Only a parent
// is ever sent an amount, so the whole route is a parent's: anyone else is
// refused before a category is looked for, the same for one that is there
// and one that never was.

// categoryRoutes are the endpoints that read one category.
func (s *Service) categoryRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-money-category", http.MethodGet, "/money/categories/{ref}",
		"One category, in money", "Money", auth.CapParent,
		kit.Describe("Its name and kind, what is left in it now (money carried over included, less than nothing when "+
			"overspent), and for a limit what was spent and what there was to spend, for a pot what it holds and aims "+
			"for. Whole cents. The month is the latest kept, not after this one, so in the hours before a new month is "+
			"read it is still the last. 404 for a category the budget does not have that month or hides.")), s.getCategory)
}

type categoryInput struct {
	Ref string `path:"ref" minLength:"1" maxLength:"100" doc:"The budget app's own id for the category."`
}

type categoryOutput struct {
	Body wire.MoneyCategoryMoney
}

func (s *Service) getCategory(ctx context.Context, in *categoryInput) (*categoryOutput, error) {
	rows, err := s.seenCategories(ctx, []string{in.Ref})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: category: %w", err))
	}
	if len(rows) == 0 {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: category: %w", store.ErrNotFound))
	}
	c := &rows[0]
	return &categoryOutput{Body: wire.MoneyCategoryMoney{
		ID: categoryThing(c.Ref), Name: c.Name, Kind: c.kind(), LeftCents: cents(c.BalanceMilli),
		MoneyAmounts: *c.amounts(),
	}}, nil
}

// SeenCategories is which of refs name a category in the latest kept month that the
// budget does not hide and the reader may see, in the order asked, each
// once (home.MoneySeer).
func (s *Service) SeenCategories(ctx context.Context, refs []string) ([]string, error) {
	rows, err := s.seenCategories(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("money: seen categories: %w", err)
	}
	there := map[string]bool{}
	for i := range rows {
		there[rows[i].Ref] = true
	}
	out := []string{}
	for _, ref := range refs {
		if there[ref] && !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	return out, nil
}

// seenCategories is the latest kept month's rows, not after this one, for
// refs that the budget does not
// hide and the reader may see, with what a parent chose each is.
func (s *Service) seenCategories(ctx context.Context, refs []string) ([]category, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, err
	}
	rows, err := listLatestCategories(ctx, s.deps.DB, local.Today.MonthStart(), refs)
	if err != nil {
		return nil, err
	}
	chosen, err := listCategoryKinds(ctx, s.deps.DB)
	if err != nil {
		return nil, err
	}
	seen := rows[:0]
	for i := range rows {
		if sight.Can(false, chainOf(rows[i].Ref, rows[i].GroupRef)...) {
			rows[i].Chosen = chosen[rows[i].Ref]
			seen = append(seen, rows[i])
		}
	}
	return seen, nil
}

var _ home.TileSeer = (*Service)(nil)

// NamingWidgets is the Money tile that names a category (home.TileSeer).
func (s *Service) NamingWidgets() []string { return []string{"money.linked"} }

// HiddenTiles hides a Money tile whose category the reader may not see or
// that is gone, asking once for every category named (home.TileSeer). A
// tile with no category yet is not hidden.
func (s *Service) HiddenTiles(ctx context.Context, tiles []home.Tile) ([]bool, error) {
	refs := make([]string, len(tiles))
	var asked []string
	for i := range tiles {
		var set struct {
			Ref string `json:"ref"`
		}
		if json.Unmarshal(tiles[i].Settings, &set) == nil && set.Ref != "" {
			refs[i] = set.Ref
			if !slices.Contains(asked, set.Ref) {
				asked = append(asked, set.Ref)
			}
		}
	}
	seen, err := s.SeenCategories(ctx, asked)
	if err != nil {
		return nil, fmt.Errorf("money: hidden tiles: %w", err)
	}
	hidden := make([]bool, len(tiles))
	for i, ref := range refs {
		hidden[i] = ref != "" && !slices.Contains(seen, ref)
	}
	return hidden, nil
}
