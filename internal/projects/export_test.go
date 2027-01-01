package projects

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// SeedProject runs the seed's project step for a project of name from the
// first template, and says whether it made it.
func SeedProject(ctx context.Context, s *Service, db *store.DB, name, day string) (bool, error) {
	templates, err := listTemplates(ctx, db, false)
	if err != nil {
		return false, err
	}
	in := &wire.ProjectNew{TemplateID: templates[0].id, Name: name, Day: &day, IsForEveryone: true}
	return s.seedProject(ctx, db, in)
}

// HandOut is whom rows of the given whos go to, for the people picked, in
// a family of the given parents and kids (gone are people no longer active).
func HandOut(whos []string, picked, parents, kids, gone []int64, everyone bool, maker int64) []int64 {
	items := make([]templateItem, len(whos))
	for i := range whos {
		items[i] = templateItem{title: "row", who: whos[i]}
	}
	people := make([]store.Person, 0, len(parents)+len(kids)+len(gone))
	for _, id := range parents {
		people = append(people, store.Person{ID: id, Role: "parent", Active: true})
	}
	for _, id := range kids {
		people = append(people, store.Person{ID: id, Role: "kid", Active: true})
	}
	for _, id := range gone {
		people = append(people, store.Person{ID: id, Role: "kid"})
	}
	return handOut(items, len(picked), helpersOf(people, picked), everyone, maker)
}
