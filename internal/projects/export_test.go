package projects

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// SeedList runs the seed's list step for a project of name from the first
// template, and answers the list's id and whether the project is still to
// make.
func SeedList(ctx context.Context, s *Service, db *store.DB, name, day string) (int64, bool, error) {
	templates, err := listTemplates(ctx, db)
	if err != nil {
		return 0, false, err
	}
	in := &wire.ProjectNew{TemplateID: templates[0].id, Name: name, Day: day, IsForEveryone: true}
	list, made, err := s.seedList(ctx, &seed.Env{DB: db}, in, templates[0].id)
	return list.ID, made, err
}
