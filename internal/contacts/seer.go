package contacts

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

var _ home.ContactSeer = (*Service)(nil)

// SeenContacts is the contacts of ids the reader in ctx may see, by the one
// rule in visible, in the order asked, each once (home.ContactSeer). It
// sends the name alone: never the line, the dates, the private part or
// keeping in touch. A contact that is hidden and one that is not there are
// dropped the same way, with one query, and no one signed in sees none.
func (s *Service) SeenContacts(ctx context.Context, ids []int64) ([]home.SeenContact, error) {
	viewer := auth.From(ctx)
	if len(ids) == 0 || !viewer.Authenticated() {
		return nil, nil
	}
	rows, err := contactsAmong(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("contacts: seen contacts: %w", err)
	}
	seen, err := s.visible(ctx, viewer, rows)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(seen))
	for i := range seen {
		names[seen[i].id] = seen[i].name
	}
	var out []home.SeenContact
	for _, id := range ids {
		name, ok := names[id]
		if !ok || slices.ContainsFunc(out, func(c home.SeenContact) bool { return c.ID == id }) {
			continue
		}
		out = append(out, home.SeenContact{ID: id, Name: name})
	}
	return out, nil
}

// comingTo is the projects a contact the reader sees is coming to, asked of
// Projects, which holds them to the reader's sight; none when no module
// answers.
func (s *Service) comingTo(ctx context.Context, id int64) ([]wire.PeopleProject, error) {
	if s.deps.Src == nil || s.deps.Src.GuestSeer == nil {
		return nil, nil
	}
	got, err := s.deps.Src.GuestSeer.ComingTo(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("contacts: projects of %d: %w", id, err)
	}
	var out []wire.PeopleProject
	for i := range got {
		p := wire.PeopleProject{ProjectID: got[i].ID, Name: got[i].Name, IsOver: got[i].IsOver, Page: got[i].Page}
		if got[i].Day != "" {
			day := got[i].Day
			p.Day = &day
		}
		out = append(out, p)
	}
	return out, nil
}
