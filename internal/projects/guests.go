package projects

import (
	"context"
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

// maxGuests is how many contacts a project has coming that the parent
// adding one may see. The guests they may not see are not counted, so a
// refusal never tells them one is there.
const maxGuests = 40

// guestTells is what a guest change tells: the project, and the contact's
// page, which shows what it is coming to.
var guestTells = kit.Tells(eventChanged, ID, "contacts")

var _ home.GuestSeer = (*Service)(nil)

func (s *Service) guestRoutes(api huma.API) {
	huma.Register(api, kit.Op("link-project-guest", http.MethodPost, "/projects/{id}/guests",
		"Add a contact coming to a project", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. A guest is only coming: never a person on the project and never given a task. "+
			"Adding again changes nothing. 404 for a contact the parent may not see or that is not there. 409 on a "+
			"project that is over, or with 40 guests the parent sees. Removing the contact takes it off."),
		guestTells), s.linkGuest)
	huma.Register(api, kit.Op("unlink-project-guest", http.MethodDelete, "/projects/{id}/guests/{contactId}",
		"Take a contact off a project", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. 404 when the contact is not coming or the parent may not see it. "+
			"409 on a project that is over."),
		guestTells), s.unlinkGuest)
}

type linkGuestInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectGuestInput
}

type projectGuestInput struct {
	ID        int64 `path:"id" minimum:"1" doc:"The project's id."`
	ContactID int64 `path:"contactId" minimum:"1" doc:"The contact's id."`
}

func (s *Service) linkGuest(ctx context.Context, in *linkGuestInput) (*struct{}, error) {
	contact := in.Body.ContactID
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		if !p.hasGuest(contact) {
			seen, err := s.seenContacts(ctx, []int64{contact})
			if err != nil {
				return err
			}
			if len(seen) == 0 {
				return store.ErrNotFound
			}
			if len(p.guests) >= maxGuests {
				return kit.Refuse(fmt.Sprintf("A project has at most %d guests.", maxGuests))
			}
		}
		return linkGuest(ctx, tx, p.id, contact, s.deps.Clock.Now())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) unlinkGuest(ctx context.Context, in *projectGuestInput) (*struct{}, error) {
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		if !p.hasGuest(in.ContactID) {
			return store.ErrNotFound
		}
		return unlinkGuest(ctx, tx, p.id, in.ContactID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// hasGuest is whether a contact the reader sees is coming to p.
func (p *projectRow) hasGuest(id int64) bool {
	return slices.ContainsFunc(p.guests, func(c home.SeenContact) bool { return c.ID == id })
}

// seenContacts is the contacts of ids the reader may see, with their names,
// asked of Contacts; none when no module answers.
func (s *Service) seenContacts(ctx context.Context, ids []int64) ([]home.SeenContact, error) {
	if len(ids) == 0 || s.deps.Src == nil || s.deps.Src.ContactSeer == nil {
		return nil, nil
	}
	seen, err := s.deps.Src.ContactSeer.SeenContacts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("projects: guests: %w", err)
	}
	return seen, nil
}

// seenGuests sets each project's guests: the contacts coming that the
// reader may see, in the order added, asked of Contacts once for all.
func (s *Service) seenGuests(ctx context.Context, rows ...*projectRow) error {
	var ids []int64
	for _, p := range rows {
		ids = append(ids, p.linkedGuests...)
	}
	seen, err := s.seenContacts(ctx, ids)
	if err != nil {
		return err
	}
	for _, p := range rows {
		p.guests = nil
		for _, id := range p.linkedGuests {
			if i := slices.IndexFunc(seen, func(c home.SeenContact) bool { return c.ID == id }); i >= 0 {
				p.guests = append(p.guests, seen[i])
			}
		}
	}
	return nil
}

// ComingTo is the projects a contact is coming to that the reader in ctx
// may see, by the rule GET /projects holds them to: the going first, by
// day (home.GuestSeer). It sends no one on a project and none of its lists.
func (s *Service) ComingTo(ctx context.Context, contactID int64) ([]home.GuestProject, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("projects: coming to: %w", err)
	}
	rows, err := projectsWithGuest(ctx, s.deps.DB, contactID)
	if err != nil {
		return nil, fmt.Errorf("projects: coming to: %w", err)
	}
	chains := make([][]string, len(rows))
	for i := range rows {
		chains[i] = projectChain(rows[i].id)
	}
	if err := sight.Prepare(chains...); err != nil {
		return nil, fmt.Errorf("projects: coming to: %w", err)
	}
	var out []home.GuestProject
	for i := range rows {
		p := &rows[i]
		if !sight.Can(true, projectChain(p.id)...) {
			continue
		}
		g := home.GuestProject{ID: p.id, Name: p.name, IsOver: p.state == "over", Page: s.boards.Page(p.boardKey)}
		if p.day != nil {
			g.Day = p.day.String()
		}
		out = append(out, g)
	}
	return out, nil
}
