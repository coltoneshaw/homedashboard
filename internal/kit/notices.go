package kit

import (
	"context"
	"fmt"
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

// Raise puts a notice up: on the tile that names its type, in the dock's
// count, on the person's face, and over the screen when it is urgent. It is
// the one way anything on the server asks for the family's attention; the
// endpoint is this function behind a handler.
//
// A notice is named by its type ("module.name"), its subject and whose it
// is, so raising one that is already up changes it in place: a job can say
// the same thing every run and keep no id. Kind defaults to standing, Level
// to attention and Count to one. Only a new notice goes out to webhooks, so
// a count ticking from 2 to 3 does not buzz a phone again.
func Raise(ctx context.Context, d home.Deps, p store.NoticeParams) (store.Notice, error) {
	p.Subject, p.Title, p.Detail = strings.TrimSpace(p.Subject), strings.TrimSpace(p.Title), strings.TrimSpace(p.Detail)
	if p.Kind == "" {
		p.Kind = noticeStanding
	}
	if p.Level == "" {
		p.Level = noticeAttention
	}
	p.Count = max(p.Count, 1)
	n, isNew, err := d.DB.NoticeRaise(ctx, p)
	if err != nil {
		return store.Notice{}, fmt.Errorf("kit: raise %s: %w", p.Type, err)
	}
	e := events.Event{Type: "notice.updated", Topics: []string{noticesTopic}}
	if isNew {
		e.Type, e.Data = "notice.raised", WireNotice(&n)
	}
	d.Bus.Publish(ctx, e)
	return n, nil
}

// Clear takes down whatever is up for a type and subject: the thing was
// done, or is no longer true. Nothing up is not an error, so a source can
// clear without knowing whether it ever raised.
func Clear(ctx context.Context, d home.Deps, noticeType, subject string) error {
	n, err := d.DB.NoticeClearSubject(ctx, noticeType, strings.TrimSpace(subject))
	if err != nil {
		return fmt.Errorf("kit: clear %s: %w", noticeType, err)
	}
	if n > 0 {
		d.Bus.Publish(ctx, events.Event{Type: "notice.cleared", Topics: []string{noticesTopic}})
	}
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
		Title:     n.Title,
		Detail:    n.Detail,
		Count:     n.Count,
		CreatedAt: n.CreatedAt,
		ExpiresAt: n.ExpiresAt,
	}
}
