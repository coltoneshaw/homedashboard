package kit

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a notice is when its source does not say.
const (
	noticeStanding  = "standing"
	noticeAttention = "attention"
)

// noticesTopic is what an open screen refetches when a notice changes.
const noticesTopic = "notices"

// RaiseOption changes how Raise puts a notice up.
type RaiseOption func(*store.NoticeParams)

// ForParents makes a notice only a parent is told: it is not in the list, the
// counts or the live stream of anyone else (a kid, the bare wall, a token
// without the admin scope). Raising the same type, subject and person for
// everyone is a different notice.
func ForParents() RaiseOption {
	return func(p *store.NoticeParams) { p.Audience = store.AudienceParents }
}

// For makes a notice for named people: they and every parent are told, and
// nobody else (not a brother or sister, not the wall with nobody signed in).
// The same set again changes the notice that is up; another set is another
// notice. Naming nobody is an error, and so is naming people and also
// ForParents.
func For(personIDs ...int64) RaiseOption {
	return func(p *store.NoticeParams) {
		// With ForParents also asked for, the audience stays parents and the
		// store refuses the people: the two never mix.
		if p.Audience != store.AudienceParents {
			p.Audience = store.AudiencePeople
		}
		p.People = append(p.People, personIDs...)
	}
}

// ComesBack makes a notice return after a person dismissed it: each raise is
// a new event they have not seen. Without it a dismissal stands until the
// source clears the notice or it would have expired, so a job that says the
// same thing every run does not put back what a parent took down.
func ComesBack() RaiseOption {
	return func(p *store.NoticeParams) { p.ComesBack = true }
}

// Raise puts a notice up: on the tile that names its type, in the dock's
// count, on the person's face, and over the screen when it is urgent. It is
// the one way anything on the server asks for the family's attention; the
// endpoint is this function behind a handler.
//
// A notice is named by its type ("module.name"), its subject and whose it
// is, so raising one that is already up changes it in place: a job can say
// the same thing every run and keep no id. Kind defaults to standing, Level
// to attention and Count to one. Only a new notice goes out to webhooks, so
// a count ticking from 2 to 3 does not buzz a phone again. The audience is
// part of the name: a notice for everyone and one for parents never meet.
// A new notice about a person also goes in their log, for the same audience.
//
// While a person's dismissal of the same notice stands, Raise puts nothing
// up, tells nobody and returns a zero Notice with no error.
func Raise(ctx context.Context, d home.Deps, p store.NoticeParams, opts ...RaiseOption) (store.Notice, error) {
	for _, o := range opts {
		o(&p)
	}
	p.Subject, p.Title, p.Detail = strings.TrimSpace(p.Subject), strings.TrimSpace(p.Title), strings.TrimSpace(p.Detail)
	if p.Kind == "" {
		p.Kind = noticeStanding
	}
	if p.Level == "" {
		p.Level = noticeAttention
	}
	p.Count = max(p.Count, 1)
	n, isNew, err := d.DB.NoticeRaise(ctx, p)
	if errors.Is(err, store.ErrDismissed) {
		return store.Notice{}, nil
	}
	if err != nil {
		return store.Notice{}, fmt.Errorf("kit: raise %s: %w", p.Type, err)
	}
	e := noticeEvent("notice.updated", &n)
	if isNew {
		e.Type, e.Data = "notice.raised", WireNotice(&n)
	}
	d.Bus.Publish(ctx, e)
	if isNew {
		logNotice(ctx, d, &n)
	}
	return n, nil
}

// Clear takes down whatever is up for a type and subject, for everyone and
// for parents: the thing was done, or is no longer true. It is the source's
// clear, so it also ends any dismissal of it: the next raise is new. Nothing
// up is not an error, so a source can clear without knowing whether it ever
// raised.
func Clear(ctx context.Context, d home.Deps, noticeType, subject string) error {
	return ClearFor(ctx, d, noticeType, subject, store.ParentReader)
}

// noticeEvent is a notice's event, marked so the stream sends it only to a
// reader who may read the notice: its existence is as private as its text.
func noticeEvent(kind string, n *store.Notice) events.Event {
	e := events.Event{Type: kind, Topics: []string{noticesTopic}}
	switch n.Audience {
	case store.AudienceParents:
		e.Parents = true
	case store.AudiencePeople:
		e.People = append([]int64{}, n.People...)
	case store.AudienceEveryone:
		e.Urgent = n.Level == "urgent"
	}
	return e
}

// ClearFor is Clear for a reader: they take down only what they may read,
// and are told nothing of the rest.
func ClearFor(ctx context.Context, d home.Deps, noticeType, subject string, r store.NoticeReader) error {
	cleared, err := d.DB.NoticeClearSubject(ctx, noticeType, strings.TrimSpace(subject), r)
	if err != nil {
		return fmt.Errorf("kit: clear %s: %w", noticeType, err)
	}
	publishCleared(ctx, d, cleared)
	logCleared(ctx, d, cleared)
	return nil
}

// DismissFor is a person taking down what is up for a type and subject: only
// what they may read, and it stays down while the source keeps raising it,
// until the source clears it or it would have expired.
func DismissFor(ctx context.Context, d home.Deps, noticeType, subject string, r store.NoticeReader) error {
	cleared, err := d.DB.NoticeDismissSubject(ctx, noticeType, strings.TrimSpace(subject), r)
	if err != nil {
		return fmt.Errorf("kit: dismiss %s: %w", noticeType, err)
	}
	publishCleared(ctx, d, cleared)
	logCleared(ctx, d, cleared)
	return nil
}

// publishCleared tells of notices taken down. One for everyone is one open
// event that covers the rest (the event holds topics and no notice); without
// one, each narrower audience is told on its own. The open one is urgent when
// a notice for everyone among them was.
func publishCleared(ctx context.Context, d home.Deps, cleared []store.Notice) {
	if len(cleared) == 0 {
		return
	}
	open, urgent := false, false
	for i := range cleared {
		if cleared[i].Audience == store.AudienceEveryone {
			open = true
			urgent = urgent || noticeEvent("notice.cleared", &cleared[i]).Urgent
		}
	}
	if open {
		d.Bus.Publish(ctx, events.Event{Type: "notice.cleared", Topics: []string{noticesTopic}, Urgent: urgent})
		return
	}
	parents := false
	for i := range cleared {
		if cleared[i].Audience == store.AudienceParents {
			parents = true
			continue
		}
		d.Bus.Publish(ctx, noticeEvent("notice.cleared", &cleared[i]))
	}
	if parents {
		d.Bus.Publish(ctx, events.Event{Type: "notice.cleared", Topics: []string{noticesTopic}, Parents: true})
	}
}

// ClearID is a person dismissing one notice by its id: it stays down while
// its source keeps raising it (see DismissFor). ErrNotFound when it is not up, and
// for a reader who may not read it, which is the answer an unknown id gets.
func ClearID(ctx context.Context, d home.Deps, id int64, r store.NoticeReader) error {
	n, err := d.DB.NoticeClear(ctx, id, r)
	if err != nil {
		return fmt.Errorf("kit: clear notice: %w", err)
	}
	publishCleared(ctx, d, []store.Notice{n})
	logCleared(ctx, d, []store.Notice{n})
	return nil
}

// WireNotice is a stored notice as it goes on the wire and to webhooks.
func WireNotice(n *store.Notice) wire.Notice {
	module, _, _ := strings.Cut(n.Type, ".")
	return wire.Notice{
		ID:        n.ID,
		Type:      n.Type,
		Module:    module,
		Subject:   n.Subject,
		Kind:      n.Kind,
		Level:     n.Level,
		PersonID:  n.PersonID,
		PersonIDs: peopleOf(n),
		Title:     n.Title,
		Detail:    n.Detail,
		Count:     n.Count,
		CreatedAt: n.CreatedAt,
		ExpiresAt: n.ExpiresAt,
	}
}

// peopleOf is the people a notice names, nil for any other audience.
func peopleOf(n *store.Notice) []int64 {
	if n.Audience != store.AudiencePeople || len(n.People) == 0 {
		return nil
	}
	return slices.Clone(n.People)
}
