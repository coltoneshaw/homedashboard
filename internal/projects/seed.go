package projects

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// builtIn is a template that comes with the app: its tasks list's rows and
// any other lists.
type builtIn struct {
	row   templateRow
	items []templateItem
	extra []templateList
}

// lists is the built-in's lists, the tasks list first.
func (b *builtIn) lists() []templateList {
	return append([]templateList{{isTasks: true, items: b.items}}, b.extra...)
}

func keyOf(s string) *string { return &s }

// builtIns are the templates every household starts with, each by its key.
var builtIns = []builtIn{
	{
		row: templateRow{
			key: keyOf("hosting"), name: "Hosting friends", blurb: "Friends over for dinner: a menu, the shop and a clean house.",
			dayMeans: "on", hasDinner: true,
			notes: []string{"Ask about food allergies", "Spare blankets", "Bedtime"},
		},
		items: []templateItem{
			{title: "Pick a menu", who: whoParent, daysBefore: 7},
			{title: "Ask about allergies", who: whoParent, daysBefore: 7},
			{title: "Shop for food", who: whoParent, daysBefore: 2},
			{title: "Clean the living room", daysBefore: 1},
			{title: "Set the table", note: "Plates, glasses, napkins.", daysBefore: 0},
		},
	},
	{
		row: templateRow{
			key: keyOf("moving"), name: "Moving a room", blurb: "One room into another, done by the day.",
			dayMeans: "by",
			notes:    []string{"Label every box", "Keep the tools out"},
		},
		items: []templateItem{
			{title: "Clear out the old room", daysBefore: 14},
			{title: "Get boxes", who: whoParent, daysBefore: 10},
			{title: "Pack boxes", daysBefore: 7},
			{title: "Move the furniture", who: whoParent, daysBefore: 2},
			{title: "Unpack and set up", daysBefore: 0},
		},
	},
	{
		row: templateRow{
			key: keyOf("trip"), name: "A trip", blurb: "Away for a few days: where to stay, the car and the packing.",
			dayMeans: "on",
			notes:    []string{"Check the weather", "Leave a key with someone"},
		},
		items: []templateItem{
			{title: "Book where to stay", who: whoParent, daysBefore: 30},
			{title: "Check the car", who: whoParent, daysBefore: 7},
		},
		extra: []templateList{{
			name: "Packing",
			items: []templateItem{
				{title: "Clothes", daysBefore: 2},
				{title: "Chargers", daysBefore: 1},
				{title: "Snacks", daysBefore: 1},
				{title: "Toothbrushes", daysBefore: 0},
			},
		}},
	},
}

// Start keeps the built-in templates, once each: a key already there is left
// as it is.
func (s *Service) Start(ctx context.Context) error {
	return stockTemplates(ctx, s.deps.DB)
}

// Stop has nothing to stop.
func (s *Service) Stop(context.Context) error { return nil }

func stockTemplates(ctx context.Context, db *store.DB) error {
	err := db.InTx(ctx, func(tx store.Tx) error {
		for i := range builtIns {
			if _, err := createBuiltInTemplate(ctx, tx, &builtIns[i].row, builtIns[i].lists()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("projects: stock templates: %w", err)
	}
	return nil
}

// Seed keeps the built-in templates and one going project made from the
// first, as a parent would make it: through the same path and kits.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	if err := stockTemplates(ctx, env.DB); err != nil {
		return err
	}
	templates, err := listTemplates(ctx, env.DB, false)
	if err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	var hosting int64
	for i := range templates {
		if templates[i].key != nil && *templates[i].key == "hosting" {
			hosting = templates[i].id
		}
	}
	day := env.Day(5).String()
	in := &wire.ProjectNew{
		TemplateID: hosting, Name: "Game night", Day: &day,
		PersonIDs: []int64{env.P("Alex"), env.P("Fi")}, IsForEveryone: true,
	}
	if _, err := s.seedProject(ctx, env.DB, in); err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	snacks := []kit.ListRow{
		{Name: "Chips", PriceCents: kit.Ptr[int64](499)},
		{Name: "Lemonade", PriceCents: kit.Ptr[int64](350)},
		{Name: "Paper plates", PriceCents: kit.Ptr[int64](275)},
	}
	if err := s.seedList(ctx, env.DB, in.Name, "Snacks", snacks); err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	if err := seedGuests(ctx, env, in.Name, "Grandma Rose", "Uncle Ray"); err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	return nil
}

// seedGuests has the contacts of those names, as Contacts' seed marked
// them, coming to the project of that name. A contact the seed did not make
// this time is left out; adding one again changes nothing.
func seedGuests(ctx context.Context, env *seed.Env, project string, names ...string) error {
	have, err := listProjects(ctx, env.DB)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(have, func(p projectRow) bool { return p.name == project })
	if i < 0 {
		return nil
	}
	for _, name := range names {
		id, ok := env.Marked(seed.ContactMark(name))
		if !ok {
			continue
		}
		if err := linkGuest(ctx, env.DB, have[i].id, id, env.Clock.Now()); err != nil {
			return err
		}
	}
	return nil
}

// seedList gives the project of that name a second list with a price on
// its rows, unless
// it has or had more than its tasks list. Safe to run again. It goes by
// the count, since the kit tells a module list names only in a request.
func (s *Service) seedList(ctx context.Context, db *store.DB, project, name string, rows []kit.ListRow) error {
	have, err := listProjects(ctx, db)
	if err != nil {
		return err
	}
	for i := range have {
		p := &have[i]
		if p.name != project || len(p.lists)+len(p.putAway) > 1 {
			continue
		}
		return db.InTx(ctx, func(tx store.Tx) error {
			_, err := addProjectList(ctx, tx, s.lists.MakeAtStartTx, p, name, true, rows)
			return err
		})
	}
	return nil
}

// seedProject makes the project in as a parent's request would, unless one
// of its name is there, and says whether it made it. The seed is safe to run
// again: the project, its board and its list are made in one transaction,
// all of them or none.
func (s *Service) seedProject(ctx context.Context, db *store.DB, in *wire.ProjectNew) (bool, error) {
	have, err := listProjects(ctx, db)
	if err != nil {
		return false, err
	}
	for i := range have {
		if have[i].name == in.Name {
			return false, nil
		}
	}
	if _, err := s.makeProjectWith(ctx, in, s.seedMakers()); err != nil {
		return false, err
	}
	return true, nil
}

// seedMakers make the seed's board, list and rule with the kit's entries
// for a module's start: the request entries are a parent's, and the seed
// runs with nobody signed in and no request.
func (s *Service) seedMakers() makers {
	return makers{
		board: func(ctx context.Context, tx store.Tx, m *kit.MakeBoard) (store.MadeBoard, error) {
			return s.boards.MakeAtStartTx(ctx, tx, ID, m)
		},
		list: s.lists.MakeAtStartTx,
		show: func(ctx context.Context, tx store.Tx, a kit.Audience, chain ...string) error {
			return kit.ShowAtStart(ctx, tx, ID, a, chain[0])
		},
	}
}
