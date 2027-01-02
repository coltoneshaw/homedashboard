package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerHouseLink wires the Home Assistant link token (docs/house-link.md
// section 19): a parent makes it, reads when it was made and last used, and
// revokes it. Making and revoking tell tokenRevokedEvent, so whatever the old
// token held open asks whether its token is still live and ends if not, as a
// revoked service token's stream does.
func (s *Server) registerHouseLink(api huma.API) {
	huma.Register(api, kit.Op("get-house-link-token", http.MethodGet, "/house/link/token",
		"The Home Assistant link token", "Devices", auth.CapParent,
		kit.Describe("When it was made, by whom and when it was last used. Never the token.")), s.getHouseLinkToken)
	huma.Register(api, kit.Op("make-house-link-token", http.MethodPost, "/house/link/token",
		"Make the Home Assistant link token", "Devices", auth.CapParent, kit.NeedsPIN(kit.EveryTime),
		kit.Status(http.StatusCreated),
		kit.Describe("The secret is shown once. At most one exists: a live one stops working at once."),
		kit.Tells(tokenRevokedEvent, "tokens")), s.makeHouseLinkToken)
	huma.Register(api, kit.Op("revoke-house-link-token", http.MethodDelete, "/house/link/token",
		"Revoke the Home Assistant link token", "Devices", auth.CapParent,
		kit.Describe("It stops working at once. 404 when there is none."),
		kit.Tells(tokenRevokedEvent, "tokens")), s.revokeHouseLinkToken)
}

type houseLinkTokenOutput struct {
	Body wire.HouseLinkTokenState
}

func (s *Server) getHouseLinkToken(ctx context.Context, _ *struct{}) (*houseLinkTokenOutput, error) {
	t, err := s.db.HouseLinkTokenGet(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return &houseLinkTokenOutput{}, nil
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	w, err := s.wireHouseLinkToken(ctx, t)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &houseLinkTokenOutput{Body: wire.HouseLinkTokenState{Token: &w}}, nil
}

type houseLinkTokenMadeOutput struct {
	Body wire.HouseLinkTokenMade
}

func (s *Server) makeHouseLinkToken(ctx context.Context, _ *struct{}) (*houseLinkTokenMadeOutput, error) {
	var by *int64
	if id, ok := kit.Actor(ctx); ok {
		by = &id
	}
	t, secret, replaced, err := s.auth.HouseLinkTokenMake(ctx, by)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	title := s.whoDid(ctx) + " made a Home Assistant link token"
	if replaced {
		title += "; the old one stopped working"
	}
	s.recordHouseLinkToken(ctx, "house_link_token_made", title)
	w, err := s.wireHouseLinkToken(ctx, t)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &houseLinkTokenMadeOutput{Body: wire.HouseLinkTokenMade{Token: w, Secret: secret}}, nil
}

func (s *Server) revokeHouseLinkToken(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := s.db.HouseLinkTokenRevoke(ctx); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	s.recordHouseLinkToken(ctx, "house_link_token_revoked", s.whoDid(ctx)+" revoked the Home Assistant link token")
	return nil, nil
}

// recordHouseLinkToken writes what was done into Admin's log: who and what,
// never the token or its hash.
func (s *Server) recordHouseLinkToken(ctx context.Context, kind, title string) {
	err := kit.Record(context.WithoutCancel(ctx), s.home, kit.Entry{
		Source: kit.SourceAPI, Module: platformModule, Kind: kind, Title: title,
	})
	if err != nil {
		kit.Log(ctx, s.log).Error("could not write the Home Assistant link token into the log", "error", err)
	}
}

// whoDid names the parent behind this request for the log, "A parent" when
// the request names nobody.
func (s *Server) whoDid(ctx context.Context) string {
	if id, ok := kit.Actor(ctx); ok {
		if person, err := s.db.PersonGet(ctx, id); err == nil {
			return person.Name
		}
	}
	return "A parent"
}

func (s *Server) wireHouseLinkToken(ctx context.Context, t store.HouseLinkToken) (wire.HouseLinkToken, error) {
	w := wire.HouseLinkToken{CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt}
	if t.CreatedBy != nil {
		person, err := s.db.PersonGet(ctx, *t.CreatedBy)
		switch {
		case errors.Is(err, store.ErrNotFound):
		case err != nil:
			return wire.HouseLinkToken{}, err
		default:
			w.CreatedBy = &person.Name
		}
	}
	return w, nil
}
