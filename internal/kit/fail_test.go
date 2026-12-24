package kit_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestFailMapsErrorsToAnswers(t *testing.T) {
	t.Parallel()
	secret := errors.New("pq: password authentication failed for user homedashboard")
	tests := []struct {
		err    error
		status int
		detail string
	}{
		{home.Refused{Msg: "You already spun this week."}, http.StatusConflict, "You already spun this week."},
		{fmt.Errorf("goals: %w", home.ErrForbidden), http.StatusForbidden, "You cannot see or change this."},
		{fmt.Errorf("store: get person: %w", store.ErrNotFound), http.StatusNotFound, "Not found"},
		{store.ErrConflict, http.StatusConflict, "That name is already taken"},
		{store.ErrReferenced, http.StatusConflict, "Still in use"},
		{store.ErrInvalid, http.StatusUnprocessableEntity, "That value is not allowed."},
		{store.ErrInsufficientStars, http.StatusConflict, "Not enough stars yet"},
		{huma.Error422UnprocessableEntity("date must be a date, as YYYY-MM-DD"), http.StatusUnprocessableEntity, "date must be a date, as YYYY-MM-DD"},
		{kit.Refuse("The oven is on."), http.StatusConflict, "The oven is on."},
		{kit.Invalid("The same tile is on the board twice."), http.StatusUnprocessableEntity, "The same tile is on the board twice."},
		{kit.When(store.ErrConflict, store.ErrConflict, "That day already has a dinner."), http.StatusConflict, "That day already has a dinner."},
		{kit.TryLater("Too many searches. Try again in a moment."), http.StatusTooManyRequests, "Too many searches. Try again in a moment."},
		// Anything else is a 500 that says nothing about why.
		{secret, http.StatusInternalServerError, "internal error"},
		{fmt.Errorf("wrapped: %w", secret), http.StatusInternalServerError, "internal error"},
	}
	for _, tt := range tests {
		got := kit.Fail(t.Context(), slog.New(slog.DiscardHandler), tt.err)
		status, ok := errors.AsType[huma.StatusError](got)
		if !ok {
			t.Errorf("%v: fail returned %T", tt.err, got)
			continue
		}
		if status.GetStatus() != tt.status || !strings.Contains(got.Error(), tt.detail) {
			t.Errorf("%v: got %d %q, want %d %q", tt.err, status.GetStatus(), got.Error(), tt.status, tt.detail)
		}
		if strings.Contains(got.Error(), "password") {
			t.Errorf("the cause leaked: %q", got.Error())
		}
	}
}

// A reader who leaves is logged at debug; every other failure stays an
// error line.
func TestFailLogsOnlyAReaderWhoLeftAtDebug(t *testing.T) {
	t.Parallel()
	broke := errors.New("pq: connection refused")
	tests := []struct {
		name      string
		read      bool
		canceled  bool
		err       error
		wantLevel slog.Level
		wantLeft  bool
	}{
		{"read canceled by its client", true, true, fmt.Errorf("store: list: %w", context.Canceled), slog.LevelDebug, true},
		{"real error on a read with a live context", true, false, broke, slog.LevelError, false},
		{"real error on a read whose client then leaves", true, true, broke, slog.LevelError, false},
		{"canceled write", false, true, fmt.Errorf("store: save: %w", context.Canceled), slog.LevelError, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			ctx, audit := kit.WithAudit(ctx)
			audit.Read = tt.read
			if tt.canceled {
				cancel()
			}
			defer cancel()
			var out bytes.Buffer
			log := slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
			_ = kit.Fail(ctx, log, tt.err)
			if got := kit.ClientLeft(ctx, tt.err); got != tt.wantLeft {
				t.Errorf("ClientLeft = %v, want %v", got, tt.wantLeft)
			}
			if want := "level=" + tt.wantLevel.String(); !strings.Contains(out.String(), want) {
				t.Errorf("log %q has no %s", out.String(), want)
			}
		})
	}
}

func TestFailNeedsParentSaysParentNeededOnlyWhereAParentCouldStepIn(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		who  auth.Principal
		want string
	}{
		{"a wall with nobody", auth.Principal{Kind: auth.KindDevice}, kit.ParentNeeded},
		{"a kid by PIN", auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid}, kit.ParentNeeded},
		{"a kid through the proxy", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid}, ""},
		{"a write token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}, ""},
		{"a read token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := auth.With(t.Context(), auth.Identity{Principal: tt.who})
			err := kit.Fail(ctx, slog.Default(), fmt.Errorf("goals: change: %w", kit.NeedsParent()))
			var m *huma.ErrorModel
			if !errors.As(err, &m) || m.Status != http.StatusForbidden || m.Type != tt.want || m.Detail != kit.NeedsParentSentence {
				t.Fatalf("got %#v", err)
			}
		})
	}
	if kit.CodeOf(kit.NeedsParent()) != kit.CodeForbidden {
		t.Error("the log still says forbidden")
	}
}

func TestRefuseAsCarriesItsTypeAndRefuseDoesNot(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		err  error
		want string
	}{
		{"typed", kit.RefuseAs("recipe_changed", "This recipe changed."), "recipe_changed"},
		{"plain", kit.Refuse("The list is full."), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := kit.Fail(t.Context(), slog.New(slog.DiscardHandler), tt.err)
			model, ok := errors.AsType[*huma.ErrorModel](got)
			if !ok || model.Status != http.StatusConflict {
				t.Fatalf("got %T %v, want a 409 problem", got, got)
			}
			if model.Type != tt.want && (tt.want != "" || model.Type != "about:blank") {
				t.Errorf("type = %q, want %q", model.Type, tt.want)
			}
		})
	}
}
