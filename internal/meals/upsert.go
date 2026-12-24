package meals

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a family may keep, and what a sync is refused past. A recipe over a cap
// is refused whole, never cut short: half a recipe would look finished.
const (
	// MaxRecipes is how many recipes are kept that are not archived.
	MaxRecipes = 500
	// MaxIngredients is the most ingredients one recipe may have.
	MaxIngredients = 60
	// MaxSteps is the most steps one recipe may have.
	MaxSteps = 40
	// MaxPrep is the most prep steps one recipe may have. A parent's own, so
	// the sync never meets it.
	MaxPrep = 10
)

// ErrTooBig is why a recipe from the source was refused: past a cap, or with
// a value the tables would not hold. The sync logs it and goes on.
var ErrTooBig = errors.New("meals: recipe is not storable")

// SourceIngredient is an ingredient as the source gives it. Text is the line
// as written; Name may be empty when only the line is known. Quantity is nil
// for none.
type SourceIngredient struct {
	Name     string
	Text     string
	Quantity *quantity.Quantity
	Unit     string
	Note     string
}

// SourceStep is a step as the source gives it. Uses are places in the
// recipe's ingredients, counting from 0.
type SourceStep struct {
	Text string
	Uses []int
}

// SourceRecipe is a recipe as the source gives it. SourceID is the source's id
// for it and is required.
type SourceRecipe struct {
	SourceID string
	// Slug is the source's short name for it, kept for a link back.
	Slug        string
	UpdatedAt   *time.Time
	Title       string
	Description string
	// Servings is how many it makes; nil when the source does not say.
	Servings    *int
	PrepMin     int
	CookMin     int
	Note        string
	URL         string
	Ingredients []SourceIngredient
	Steps       []SourceStep
	// ImageToken is the source's name for the recipe's picture: it changes
	// when the picture does. Empty for none.
	ImageToken string
}

// Upsert saves a recipe from the source in one transaction: a new one is
// added, a known one has its title, description, times, ingredients and steps
// replaced and is brought back if it was archived. The cook and the prep
// steps are the household's and are never touched. It returns the recipe's id.
// A recipe that cannot be stored is ErrTooBig, and nothing is written.
func Upsert(ctx context.Context, db *store.DB, in *SourceRecipe) (int64, error) {
	at := db.Now()
	r, err := sourced(in)
	if err != nil {
		return 0, err
	}
	var id int64
	err = db.InTx(ctx, func(tx store.Tx) error {
		// The lock comes first, so two of one source id cannot both find
		// nothing and then both insert.
		if err := store.Exec(ctx, tx, "lock recipes", `SELECT pg_advisory_xact_lock(hashtext('meal_recipes'))`); err != nil {
			return err
		}
		have, err := recipeBySource(ctx, tx, in.SourceID)
		switch {
		case err == nil:
			id = have.ID
			r.ID = id
			archived, err := recipeArchived(ctx, tx, id)
			if err != nil {
				return err
			}
			if archived {
				if err := checkRoom(ctx, tx); err != nil {
					return err
				}
			}
			if err := updateSourced(ctx, tx, &r, at); err != nil {
				return err
			}
			// A rename reaches the days still to come; days gone by keep
			// the name they were eaten under.
			if err := renamePlanned(ctx, tx, id, r.Title, at); err != nil {
				return err
			}
			if err := dropOtherImage(ctx, tx, id, r.ImageToken); err != nil {
				return err
			}
			if err := clearRecipeChildren(ctx, tx, id); err != nil {
				return err
			}
		case errors.Is(err, store.ErrNotFound):
			if err := checkRoom(ctx, tx); err != nil {
				return err
			}
			if id, err = insertRecipe(ctx, tx, &r, at); err != nil {
				return err
			}
		default:
			return err
		}
		return writeSourced(ctx, tx, id, in)
	})
	if err != nil {
		return 0, fmt.Errorf("meals: upsert: %w", err)
	}
	return id, nil
}

// checkRoom is ErrTooBig when there are already MaxRecipes recipes that are
// not archived. The caller holds the recipes lock.
func checkRoom(ctx context.Context, tx store.Tx) error {
	n, err := countRecipes(ctx, tx)
	if err != nil {
		return err
	}
	if n >= MaxRecipes {
		return fmt.Errorf("meals: more than %d recipes: %w", MaxRecipes, ErrTooBig)
	}
	return nil
}

// ArchiveSource archives the recipe the source no longer has. Its plan days
// keep their title. ErrNotFound when it is not there or already archived.
func ArchiveSource(ctx context.Context, db *store.DB, sourceID string) error {
	at := db.Now()
	err := db.InTx(ctx, func(tx store.Tx) error {
		if err := archiveBySource(ctx, tx, sourceID, at); err != nil {
			return err
		}
		// Its pictures go with it: an archived recipe is never shown, and
		// a revived one fetches them again.
		return dropImagesBySource(ctx, tx, sourceID)
	})
	if err != nil {
		return fmt.Errorf("meals: archive: %w", err)
	}
	return nil
}

// sourced checks a recipe from the source against the tables' limits and
// makes its row.
func sourced(in *SourceRecipe) (recipe, error) {
	bad := func(what string) (recipe, error) { return recipe{}, fmt.Errorf("meals: %s: %w", what, ErrTooBig) }
	title := strings.TrimSpace(in.Title)
	switch {
	case in.SourceID == "" || len(in.SourceID) > 100:
		return bad("source id")
	case title == "" || len([]rune(title)) > 120:
		return bad("title")
	case in.Servings != nil && (*in.Servings < 1 || *in.Servings > 200):
		return bad("servings")
	case in.PrepMin < 0 || in.PrepMin > 1440 || in.CookMin < 0 || in.CookMin > 1440:
		return bad("minutes")
	case len(in.Ingredients) > MaxIngredients:
		return bad("ingredients")
	case len(in.Steps) > MaxSteps:
		return bad("steps")
	case !imageTokenOK.MatchString(in.ImageToken):
		return bad("image")
	case len(in.Slug) > 200:
		return bad("slug")
	case len([]rune(in.Description)) > 2000 || len([]rune(in.Note)) > 500:
		return bad("words")
	case in.URL != "" && (len(in.URL) > 500 || !strings.HasPrefix(in.URL, "http://") && !strings.HasPrefix(in.URL, "https://")):
		return bad("link")
	}
	for i := range in.Ingredients {
		g := &in.Ingredients[i]
		if strings.TrimSpace(g.Name) == "" && strings.TrimSpace(g.Text) == "" ||
			len([]rune(g.Name)) > 80 || len([]rune(g.Text)) > 300 || len([]rune(g.Unit)) > 20 ||
			len([]rune(g.Note)) > 120 ||
			g.Quantity != nil && (*g.Quantity <= 0 || *g.Quantity > maxQuantity) {
			return bad("ingredient")
		}
	}
	for i := range in.Steps {
		st := &in.Steps[i]
		if strings.TrimSpace(st.Text) == "" || len([]rune(st.Text)) > 500 {
			return bad("step")
		}
		for _, u := range st.Uses {
			if u < 0 || u >= len(in.Ingredients) {
				return bad("step ingredient")
			}
		}
	}
	return recipe{
		Title: title, Description: in.Description, SourceID: kit.Ptr(in.SourceID), SourceAt: in.UpdatedAt,
		Servings: in.Servings, PrepMin: in.PrepMin, CookMin: in.CookMin, Note: in.Note, SourceURL: in.URL, SourceSlug: in.Slug,
		ImageToken: in.ImageToken,
	}, nil
}

// writeSourced saves the ingredients and steps of a checked recipe.
func writeSourced(ctx context.Context, tx store.Tx, id int64, in *SourceRecipe) error {
	ids := make([]int64, len(in.Ingredients))
	for i := range in.Ingredients {
		g := &in.Ingredients[i]
		row := ingredient{Name: strings.TrimSpace(g.Name), Text: strings.TrimSpace(g.Text), Unit: g.Unit, Note: g.Note}
		if g.Quantity != nil {
			row.Milli = kit.Ptr(g.Quantity.Reveal())
		}
		made, err := insertIngredient(ctx, tx, id, i, row)
		if err != nil {
			return err
		}
		ids[i] = made
	}
	for i := range in.Steps {
		uses := make([]int64, 0, len(in.Steps[i].Uses))
		seen := map[int]bool{}
		for _, u := range in.Steps[i].Uses {
			if !seen[u] {
				seen[u] = true
				uses = append(uses, ids[u])
			}
		}
		if err := insertStep(ctx, tx, id, i, strings.TrimSpace(in.Steps[i].Text), uses); err != nil {
			return err
		}
	}
	return nil
}
