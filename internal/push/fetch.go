package push

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// neutralLine is what a phone says when it may not say more: a phone has to
// show something for every push it gets.
const neutralLine = "Something new on the wall."

type deliveryInput struct {
	Body wire.PushFetch
}

type deliveryOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         wire.PushLine
}

// delivery is the line for a push that arrived.
func (s *Service) delivery(ctx context.Context, in *deliveryInput) (*deliveryOutput, error) {
	line, err := s.line(ctx, in.Body.Token)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &deliveryOutput{CacheControl: "no-store", Body: wire.PushLine{Line: line}}, nil
}

// line answers the device a push was sent to and no other. The reader is the
// person the phone's notices are for, whoever else is signed in on it, and
// what they may be told is worked out again now.
func (s *Service) line(ctx context.Context, token string) (string, error) {
	p := auth.From(ctx)
	if p.Kind != auth.KindDevice && p.Kind != auth.KindPIN || p.DeviceID == 0 {
		return "", store.ErrNotFound
	}
	d, err := s.deps.DB.PushDeliveryByToken(ctx, auth.HashToken(token), p.DeviceID, s.deps.Clock.Now().Add(-tokenLife))
	if err != nil {
		return "", err
	}
	if !d.Active {
		return neutralLine, nil
	}
	lines, err := home.LivePushLines(ctx, s.deps)
	if err != nil {
		return "", err
	}
	n, err := s.notice(ctx, d.NoticeID, d.PersonID, d.Role, lines)
	if err != nil {
		return "", err
	}
	if n == nil {
		return neutralLine, nil
	}
	return lines[n.Type], nil
}
