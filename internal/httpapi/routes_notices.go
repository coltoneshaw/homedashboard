package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerNotices wires what the dashboard is telling the family. It is the
// one feed: a tile's dot, the dock and an alert over the screen all read it,
// so they cannot disagree.
// ownModule owns every notice type the platform raises for itself
// (admin.integration, admin.pinDayFull). A type is "module.name", so POST
// /notices refuses the whole module: an outside source cannot pose as the
// dashboard, and a new platform type needs no list kept in step.
const ownModule = "admin"

func (s *Server) registerNotices(api huma.API) {
	huma.Register(api, kit.Op("list-notices", http.MethodGet, "/notices", "What the dashboard is telling the family",
		"Notices", auth.CapWall, kit.Describe("Everything that is up for this reader: not cleared and not expired. "+
			"A notice for parents is in the list for a parent and nobody else; a notice for named people is in it for them and for a parent. "+
			"A notice from a module none of whose pages the reader may open is not in it. Urgent first. "+
			"A wall while the household is away is sent only the urgent ones for everyone, and of each only "+
			"`id`, `level`, `title`, `kind` and `createdAt`.")),
		s.listNotices)
	huma.Register(api, kit.Op("raise-notice", http.MethodPost, "/notices", "Put a notice up", "Notices", auth.CapWall,
		kit.Describe("A notice is named by its type, its subject and whose it is. Raising one that is already up "+
			"changes it in place, so a source can send the same thing again without keeping an id. "+
			"Only a parent or a service token with the write scope may raise one: a kid or a screen with nobody signed in is told it needs a parent. "+
			"A type that belongs to Admin is the platform's own and is refused for everyone. "+
			"It is always for everyone, and never changes or shows one for parents with the same name. "+
			"A new notice is also sent to webhooks as `notice.raised`, which is how it reaches a phone."), kit.Touches("notices")),
		s.raiseNotice)
	huma.Register(api, kit.Op("clear-notice", http.MethodDelete, "/notices/{id}", "Take a notice down", "Notices",
		auth.CapWall, kit.Status(http.StatusNoContent), kit.Touches("notices"),
		kit.Describe("A notice a reader may not read is not found, the same as an id that is not there. "+
			"At a wall while the household is away that is every notice but an urgent one for everyone, whoever is signed in.")),
		s.clearNotice)
	huma.Register(api, kit.Op("clear-notices", http.MethodDelete, "/notices", "Take down what is up for a type and subject",
		"Notices", auth.CapWall, kit.Status(http.StatusNoContent),
		kit.Describe("For a source that raised a notice and did not keep its id. Nothing up is not an error. "+
			"A reader takes down only what they may read, and the answer is the same either way."), kit.Touches("notices")),
		s.clearNotices)
}

type noticeListOutput struct {
	Body wire.NoticeList
}

func (s *Server) listNotices(ctx context.Context, _ *struct{}) (*noticeListOutput, error) {
	reader, err := s.noticeReader(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	list, err := s.db.NoticeList(ctx, reader)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.NoticeList{Notices: make([]wire.Notice, 0, len(list))}
	for i := range list {
		out.Notices = append(out.Notices, kit.WireNotice(&list[i]))
	}
	return &noticeListOutput{Body: out}, nil
}

type raiseNoticeInput struct {
	Body wire.NoticeInput
}

type noticeOutput struct {
	Body wire.Notice
}

func (s *Server) raiseNotice(ctx context.Context, in *raiseNoticeInput) (*noticeOutput, error) {
	// Raising is for what sits outside the family's screens: a source with a
	// write token, or a parent. A kid or a bare wall is asked for a parent.
	if who := auth.From(ctx); !who.Parent() && who.Kind != auth.KindService {
		return nil, kit.Fail(ctx, s.log, kit.NeedsParent())
	}
	module, _, _ := strings.Cut(in.Body.Type, ".")
	if module == ownModule {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("only the dashboard itself raises a notice of type "+in.Body.Type))
	}
	if _, ok := s.mods.Find(module); !ok {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("there is no module called "+module))
	}
	p := store.NoticeParams{
		Type:     in.Body.Type,
		Subject:  strings.TrimSpace(in.Body.Subject),
		Kind:     in.Body.Kind,
		Level:    in.Body.Level,
		PersonID: in.Body.PersonID,
		Title:    strings.TrimSpace(in.Body.Title),
		Detail:   strings.TrimSpace(in.Body.Detail),
		Count:    max(in.Body.Count, 1),
	}
	if p.Title == "" {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("a notice needs a title"))
	}
	if in.Body.ExpiresInSeconds > 0 {
		at := s.clock.Now().Add(time.Duration(in.Body.ExpiresInSeconds) * time.Second)
		p.ExpiresAt = &at
	}
	// An outside system raises once per event, so each raise comes back even
	// after a dismissal: it is something new the family has not seen.
	n, err := kit.Raise(ctx, s.home, p, kit.ComesBack())
	if errors.Is(err, store.ErrReferenced) {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("there is no such person"))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &noticeOutput{Body: kit.WireNotice(&n)}, nil
}

type noticeID struct {
	ID int64 `path:"id" minimum:"1"`
}

func (s *Server) clearNotice(ctx context.Context, in *noticeID) (*struct{}, error) {
	reader, err := s.clearer(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := kit.ClearID(ctx, s.home, in.ID, reader); err != nil {
		if kit.AwayWall(ctx) && errors.Is(err, store.ErrNotFound) {
			err = errNothingHere()
		}
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

// clearer is who is taking a notice down: a person, only what GET /notices
// sends them. A service key is a source, so it takes down a notice for
// everyone that it raised for a module whose pages are closed.
func (s *Server) clearer(ctx context.Context) (store.NoticeReader, error) {
	p := auth.From(ctx)
	if p.Kind == auth.KindService && !kit.AwayWall(ctx) {
		return p.NoticeReader(), nil
	}
	return s.noticeReader(ctx)
}

type clearNoticesInput struct {
	Type    string `query:"type" required:"true" pattern:"^[a-z][a-z0-9]{0,29}\\.[a-z][a-zA-Z0-9]{0,39}$"`
	Subject string `query:"subject" maxLength:"120"`
}

// clearNotices is the source's clear only for a service key: a signed-in
// person who calls it dismisses what they may read, so they cannot make a
// dismissal look like the thing was done.
func (s *Server) clearNotices(ctx context.Context, in *clearNoticesInput) (*struct{}, error) {
	p := auth.From(ctx)
	take := kit.DismissFor
	if p.Kind == auth.KindService {
		take = kit.ClearFor
	}
	reader, err := s.clearer(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := take(ctx, s.home, in.Type, in.Subject, reader); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}
