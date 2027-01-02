package contacts

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seed adds a few sample contacts with their dates, counted from the seed's
// day so one birthday is always coming soon. One is for the parents only.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	// dayFrom is the month and day offset days from today, as a date kept
	// every year; February 29 becomes the 28th, so a known year is never
	// refused.
	dayFrom := func(offset int, kind string, label *string, yearsAgo int) dateRow {
		d := env.Today.AddDays(offset)
		if d.Month == 2 && d.Day == 29 {
			d = dates.New(d.Year, d.Month, 28)
		}
		row := dateRow{kind: kind, label: label, month: int(d.Month), day: d.Day}
		if yearsAgo > 0 {
			y := d.Year - yearsAgo
			row.year = &y
		}
		return row
	}
	text := func(v string) *string { return &v }
	jo := env.P("Jo")
	// Rose's private part is made up: a 555 number, an example.com address.
	rose := detailsRow{
		phone: text("555-0142"), email: text("rose.sample@example.com"),
		address: text("12 Sample Lane, Exampletown"), notes: text("Calls on Sunday afternoons."),
	}
	contacts := []newContact{
		{
			name: "Grandma Rose", who: text("Jo's mother"), addedBy: env.P("Jo"),
			group: text("family"), relatedTo: &jo, asTheir: text("mother"),
			likes: text("Lemon cake, black tea"), allergies: text("No nuts"),
			dates: []dateRow{
				dayFrom(3, "birthday", nil, 77), dayFrom(40, "anniversary", nil, 52),
				dayFrom(120, "other", text("Retired"), 12),
			},
		},
		{
			name: "Uncle Ray", who: text("Alex's brother"), addedBy: env.P("Alex"), group: text("family"),
			dates: []dateRow{dayFrom(18, "birthday", nil, 0)},
		},
		{
			name: "Maya", who: text("Fi's school friend"), addedBy: env.P("Jo"), group: text("school"),
			dates: []dateRow{dayFrom(9, "birthday", nil, 9)},
		},
		{
			name: "Mr. Patel", who: text("Next door"), addedBy: env.P("Alex"), group: text("neighbor"),
			dates: []dateRow{dayFrom(65, "other", text("Moved in"), 6)},
		},
		{
			name: "Dana", who: text("Jo's old friend"), isParentsOnly: true, addedBy: env.P("Jo"), group: text("friend"),
			dates: []dateRow{dayFrom(12, "birthday", nil, 41)},
		},
	}
	err := env.DB.InTx(ctx, func(tx store.Tx) error {
		for i := range contacts {
			id, err := insertContact(ctx, tx, &contacts[i], env.Clock.Now())
			if err != nil {
				return err
			}
			if i == 0 {
				if err := saveDetails(ctx, tx, id, &rose, env.Clock.Now()); err != nil {
					return err
				}
				if err := seedTouches(ctx, tx, env, id); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("contacts: seed: %w", err)
	}
	return nil
}

// seedTouches gives Grandma Rose a rhythm of every four weeks and half a
// year of calls and visits from both parents, the newest nine days ago.
func seedTouches(ctx context.Context, tx store.Tx, env *seed.Env, id int64) error {
	every := 4
	if err := setEveryWeeks(ctx, tx, id, &every, env.Clock.Now()); err != nil {
		return err
	}
	jo, alex := env.P("Jo"), env.P("Alex")
	for _, t := range []struct {
		daysAgo int
		kind    string
		by      int64
	}{
		{9, "call", jo},
		{19, "call", alex},
		{33, "visit", jo},
		{41, "call", jo},
		{55, "call", alex},
		{70, "visit", alex},
		{84, "call", jo},
		{100, "call", jo},
		{118, "visit", jo},
		{131, "call", alex},
		{150, "call", jo},
		{172, "call", alex},
	} {
		if err := insertTouch(ctx, tx, id, t.kind, env.Today.AddDays(-t.daysAgo), &t.by, env.Clock.Now()); err != nil {
			return err
		}
	}
	return nil
}
