package projects

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// SeedProject runs the seed's project step for a project of name from the
// first template, and says whether it made it.
func SeedProject(ctx context.Context, s *Service, db *store.DB, name, day string) (bool, error) {
	templates, err := listTemplates(ctx, db)
	if err != nil {
		return false, err
	}
	in := &wire.ProjectNew{TemplateID: templates[0].id, Name: name, Day: day, IsForEveryone: true}
	return s.seedProject(ctx, db, in)
}
