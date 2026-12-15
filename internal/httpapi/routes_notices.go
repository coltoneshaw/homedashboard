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
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerNotices wires what the dashboard is telling the family. It is the
// one feed: a tile's dot, the dock and an alert over the screen all read it,
// so they cannot disagree.
func (s *Server) registerNotices(api huma.API) {
	huma.Register(api, kit.Op("list-notices", http.MethodGet, "/notices", "What the dashboard is telling the family",
		"Notices", auth.CapWall, kit.Describe("Everything that is up: not cleared and not expired. Urgent first.")),
		s.listNotices)
	huma.Register(api, kit.Op("raise-notice", http.MethodPost, "/notices", "Put a notice up", "Notices", auth.CapWall,
		kit.Describe("A notice is named by its type, its subject and whose it is. Raising one that is already up "+
			"changes it in place, so a source can send the same thing again without keeping an id. "+
			"A new notice is also sent to webhooks as `notice.raised`, which is how it reaches a phone.")),
		s.raiseNotice)
	huma.Register(api, kit.Op("clear-notice", http.MethodDelete, "/notices/{id}", "Take a notice down", "Notices",
		auth.CapWall, kit.Status(http.StatusNoContent)), s.clearNotice)
	huma.Register(api, kit.Op("clear-notices", http.MethodDelete, "/notices", "Take down what is up for a type and subject",
		"Notices", auth.CapWall, kit.Status(http.StatusNoContent),
		kit.Describe("For a source that raised a notice and did not keep its id. Nothing up is not an error.")),
		s.clearNotices)
}

func toWireNotice(n *store.Notice) wire.Notice {
	module, _, _ := strings.Cut(n.Type, ".")
	return wire.Notice{
		ID:        n.ID,
		Type:      n.Type,
		Module:    module,
		Subject:   n.Subject,
		Kind:      n.Kind,
		Level:     n.Level,
		PersonID:  n.PersonID,
		Title:     n.Title,
		Detail:    n.Detail,
		Count:     n.Count,
		CreatedAt: n.CreatedAt,
		ExpiresAt: n.ExpiresAt,
	}
}

type noticeListOutput struct {
	Body wire.NoticeList
}

func (s *Server) listNotices(ctx context.Context, _ *struct{}) (*noticeListOutput, error) {
	list, err := s.db.NoticeList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.NoticeList{Notices: make([]wire.Notice, 0, len(list))}
	for i := range list {
		out.Notices = append(out.Notices, toWireNotice(&list[i]))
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
	module, _, _ := strings.Cut(in.Body.Type, ".")
	if _, ok := s.mods.Find(module); !ok {
		return nil, huma.Error422UnprocessableEntity("there is no module called " + module)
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
		return nil, huma.Error422UnprocessableEntity("a notice needs a title")
	}
	if in.Body.ExpiresInSeconds > 0 {
		at := s.clock.Now().Add(time.Duration(in.Body.ExpiresInSeconds) * time.Second)
		p.ExpiresAt = &at
	}
	n, isNew, err := s.db.NoticeRaise(ctx, p)
	if errors.Is(err, store.ErrReferenced) {
		return nil, huma.Error422UnprocessableEntity("there is no such person")
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	body := toWireNotice(&n)
	e := events.Event{Type: "notice.updated", Topics: []string{"notices"}}
	if isNew {
		// Only a new notice goes out to webhooks: a count ticking from 2 to 3
		// should not buzz a phone again.
		e.Type, e.Data = "notice.raised", body
	}
	s.publish(ctx, e)
	return &noticeOutput{Body: body}, nil
}

type noticeID struct {
	ID int64 `path:"id" minimum:"1"`
}

func (s *Server) clearNotice(ctx context.Context, in *noticeID) (*struct{}, error) {
	if err := s.db.NoticeClear(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.publish(ctx, events.Event{Type: "notice.cleared", Topics: []string{"notices"}})
	return nil, nil
}

type clearNoticesInput struct {
	Type    string `query:"type" required:"true" pattern:"^[a-z][a-z0-9]{0,29}\\.[a-z][a-zA-Z0-9]{0,39}$"`
	Subject string `query:"subject" maxLength:"120"`
}

func (s *Server) clearNotices(ctx context.Context, in *clearNoticesInput) (*struct{}, error) {
	n, err := s.db.NoticeClearSubject(ctx, in.Type, strings.TrimSpace(in.Subject))
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if n > 0 {
		s.publish(ctx, events.Event{Type: "notice.cleared", Topics: []string{"notices"}})
	}
	return nil, nil
}
