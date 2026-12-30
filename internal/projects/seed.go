package projects

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// builtIn is a template that comes with the app.
type builtIn struct {
	row   templateRow
	items []templateItem
}

func keyOf(s string) *string { return &s }

// builtIns are the templates every household starts with, each by its key.
var builtIns = []builtIn{
	{
		row: templateRow{
			key: keyOf("hosting"), name: "Hosting friends", blurb: "Friends over for dinner: a menu, the shop and a clean house.",
			dayMeans: "on", hasDinner: true,
		},
		items: []templateItem{
			{title: "Pick a menu", daysBefore: 7},
			{title: "Ask about allergies", daysBefore: 7},
			{title: "Shop for food", daysBefore: 2},
			{title: "Clean the living room", daysBefore: 1},
			{title: "Set the table", note: "Plates, glasses, napkins.", daysBefore: 0},
		},
	},
	{
		row: templateRow{
			key: keyOf("moving"), name: "Moving a room", blurb: "One room into another, done by the day.",
			dayMeans: "by",
		},
		items: []templateItem{
			{title: "Clear out the old room", daysBefore: 14},
			{title: "Get boxes", daysBefore: 10},
			{title: "Pack boxes", daysBefore: 7},
			{title: "Move the furniture", daysBefore: 2},
			{title: "Unpack and set up", daysBefore: 0},
		},
	},
	{
		row: templateRow{
			key: keyOf("trip"), name: "A trip", blurb: "Away for a few days: where to stay, the car and the packing.",
			dayMeans: "on",
		},
		items: []templateItem{
			{title: "Book where to stay", daysBefore: 30},
			{title: "Check the car", daysBefore: 7},
			{title: "Pack clothes", daysBefore: 2},
			{title: "Pack chargers", daysBefore: 1},
			{title: "Pack snacks", daysBefore: 1},
		},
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
			if _, err := createBuiltInTemplate(ctx, tx, &builtIns[i].row, builtIns[i].items); err != nil {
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
	templates, err := listTemplates(ctx, env.DB)
	if err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	var hosting int64
	for i := range templates {
		if templates[i].key != nil && *templates[i].key == "hosting" {
			hosting = templates[i].id
		}
	}
	in := &wire.ProjectNew{
		TemplateID: hosting, Name: "Game night", Day: env.Day(5).String(),
		PersonIDs: []int64{env.P("Alex"), env.P("Fi")}, IsForEveryone: true,
	}
	list, made, err := s.seedList(ctx, env, in, hosting)
	if err != nil || !made {
		return err
	}
	_, err = s.makeProjectWith(ctx, in, seedMakers(list))
	if err != nil {
		return fmt.Errorf("projects: seed: %w", err)
	}
	return nil
}

// seedList is the sample project's list, made or found, and whether the
// project is still to make. Outside a request the list kit makes a list only
// with MakeAtStart, in a transaction of its own, so the seed makes the list
// first and the project and its board then hold it. The seed is safe to run
// again: a project of the name already there means nothing is left to do,
// and an open list of the kind that no project holds, left by a seed that
// failed after making it, is taken again rather than made twice.
func (s *Service) seedList(ctx context.Context, env *seed.Env, in *wire.ProjectNew, templateID int64) (store.List, bool, error) {
	have, err := listProjects(ctx, env.DB)
	if err != nil {
		return store.List{}, false, fmt.Errorf("projects: seed: %w", err)
	}
	held := map[int64]bool{}
	for i := range have {
		if have[i].name == in.Name {
			return store.List{}, false, nil
		}
		held[have[i].listID] = true
	}
	open, err := store.ListsOpen(ctx, env.DB, TasksKind)
	if err != nil {
		return store.List{}, false, fmt.Errorf("projects: seed: %w", err)
	}
	for i := range open {
		if !held[open[i].ID] && open[i].Name == in.Name {
			return open[i], true, nil
		}
	}
	items, err := listTemplateItems(ctx, env.DB, templateID)
	if err != nil {
		return store.List{}, false, fmt.Errorf("projects: seed: %w", err)
	}
	day, err := dates.Parse(in.Day)
	if err != nil {
		return store.List{}, false, fmt.Errorf("projects: seed: %w", err)
	}
	list, err := s.lists.MakeAtStart(ctx, tasksList(in.Name, day, audience(in.IsForEveryone), items))
	if err != nil {
		return store.List{}, false, fmt.Errorf("projects: seed: %w", err)
	}
	return list, true, nil
}

// seedMakers make the seed's board and rule with the store, as goals' seed
// writes its rules: the kit's entries are for a parent's request, and the
// seed has none. The list is the one seedList made or found; it is put under
// the project here and its own rule dropped, as MakeTx would have made it.
func seedMakers(list store.List) makers {
	return makers{
		board: func(ctx context.Context, tx store.Tx, m *kit.MakeBoard, everyone bool) (store.MadeBoard, error) {
			b, err := store.MadeBoardCreateHeldTx(ctx, tx, &store.HeldBoard{
				Module: ID, KeyBase: m.Key, Name: m.Name, Thing: kit.BoardThing, Everyone: everyone, Under: m.Under,
			})
			if err != nil {
				return store.MadeBoard{}, fmt.Errorf("projects: seed board: %w", err)
			}
			return b, nil
		},
		list: func(ctx context.Context, tx store.Tx, m *kit.MakeList) (store.List, error) {
			if err := store.ListPutUnderTx(ctx, tx, list.ID, m.Under); err != nil {
				return store.List{}, fmt.Errorf("projects: seed list under: %w", err)
			}
			if err := store.VisibilityForgetTx(ctx, tx, kit.ListThing(list.ID)); err != nil {
				return store.List{}, fmt.Errorf("projects: seed list rule: %w", err)
			}
			list.Under = m.Under
			return list, nil
		},
		show: func(ctx context.Context, tx store.Tx, _ kit.Audience, everyone bool, chain ...string) error {
			if everyone {
				return nil
			}
			rule := store.VisibilityRule{Thing: chain[0], Audience: store.AudienceParents}
			if err := store.VisibilityShowTx(ctx, tx, rule); err != nil {
				return fmt.Errorf("projects: seed rule: %w", err)
			}
			return nil
		},
	}
}
