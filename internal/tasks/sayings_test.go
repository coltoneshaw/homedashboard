package tasks_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// todoSaying is the to-do Talk may add, as the registry holds it.
func todoSaying(t *testing.T, w *world) home.Saying {
	t.Helper()
	for _, s := range w.env.Src.Sayings {
		if s.Kind == "todo" {
			return s
		}
	}
	t.Fatal("no to-do saying registered")
	return home.Saying{}
}

func TestTheSayingTellsWhatTheEndpointTells(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	s := todoSaying(t, w)
	if s.Module != "me" || s.Event != "tasks.added" {
		t.Fatalf("saying %+v: want module me, event tasks.added", s)
	}
	want := map[string]bool{"me": true, "todos": true, "people": true}
	for _, topic := range s.Topics {
		delete(want, topic)
	}
	if len(want) != 0 {
		t.Fatalf("topics %v miss %v", s.Topics, want)
	}
}

// TestSayingRefusesWhatTheEndpointRefuses holds Add to the add endpoint, row
// for row: the same status and the same words for the same body and asker.
func TestSayingRefusesWhatTheEndpointRefuses(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	s := todoSaying(t, w)
	kid := auth.Principal{Kind: auth.KindPIN, PersonID: w.fi, Role: auth.RoleKid}
	parent := auth.Principal{Kind: auth.KindPIN, PersonID: w.alex, Role: auth.RoleParent}
	wall := auth.Principal{Kind: auth.KindDevice}
	tests := []struct {
		name   string
		who    auth.Principal
		person int64
		title  string
	}{
		{name: "a parent adds for a kid", who: parent, person: w.fi, title: "Pack the bag"},
		{name: "a kid adds for themselves", who: kid, person: w.fi, title: "Find my shoes"},
		{name: "a kid adds for a sibling", who: kid, person: w.wren, title: "Find my shoes"},
		{name: "the bare wall adds", who: wall, person: w.fi, title: "Find my shoes"},
		{name: "a parent adds for nobody", who: parent, person: 9999, title: "Anything"},
		{name: "a blank title", who: parent, person: w.fi, title: "   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := auth.With(context.Background(), auth.Identity{Principal: tt.who})
			_, err := s.Add(ctx, map[string]string{
				"title": tt.title, "personId": strconv.FormatInt(tt.person, 10),
			})
			as := w.parent
			switch {
			case tt.who.Kid():
				as = w.kidFi
			case tt.who.Kind == auth.KindDevice:
				as = w.env.AsDevice(t)
			}
			status, _ := w.add(t, as, tt.person, tt.title, nil)
			got := http.StatusCreated
			var he huma.StatusError
			// Talk answers the person as the endpoint does: through kit.Fail.
			if err != nil {
				err = kit.Fail(ctx, slog.New(slog.DiscardHandler), err)
			}
			if errors.As(err, &he) {
				got = he.GetStatus()
			} else if err != nil {
				t.Fatalf("Add: %v", err)
			}
			if got != status {
				t.Fatalf("Add answered %d, the endpoint %d", got, status)
			}
		})
	}
}

func TestSayingAddsForTheAskerAndSaysWho(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	s := todoSaying(t, w)
	ctx := auth.With(context.Background(), auth.Identity{
		Principal: auth.Principal{Kind: auth.KindPIN, PersonID: w.fi, Role: auth.RoleKid},
	})
	summary, err := s.Add(ctx, map[string]string{"title": " Feed the dog ", "due": "2026-12-30", "note": "Twice"})
	if err != nil {
		t.Fatal(err)
	}
	if summary != "Feed the dog for Fi" {
		t.Fatalf("summary %q", summary)
	}
	var made *wire.Task
	for _, task := range w.listed(t, w.kidFi) {
		if task.Title == "Feed the dog" {
			made = &task
		}
	}
	if made == nil || made.PersonID != w.fi || made.Note != "Twice" || made.Due == nil || *made.Due != "2026-12-30" {
		t.Fatalf("task %+v: want it for Fi, due 30 December, with the note", made)
	}
}

// A kid giving a to-do to someone else is told so in the house's own words, on the
// endpoint and when Talk says it: the same sentence, not the general "not allowed".
func TestAKidGivingAToDoToSomeoneElseIsToldWhy(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	s := todoSaying(t, w)
	kid := auth.Principal{Kind: auth.KindPIN, PersonID: w.fi, Role: auth.RoleKid}
	const want = "Only a parent can give a to-do to someone else."
	tests := []struct {
		name string
		got  func(t *testing.T) string
	}{
		{name: "on the endpoint", got: func(t *testing.T) string {
			resp := apitest.Do(t, w.kidFi, http.MethodPost, "/api/v1/tasks", wire.TaskInput{Title: "Find my shoes", PersonID: w.wren})
			return apitest.WantProblem(t, resp, http.StatusForbidden)
		}},
		{name: "when Talk says it", got: func(t *testing.T) string {
			ctx := auth.With(context.Background(), auth.Identity{Principal: kid})
			_, err := s.Add(ctx, map[string]string{"title": "Find my shoes", "personId": strconv.FormatInt(w.wren, 10)})
			var he huma.StatusError
			if err = kit.Fail(ctx, slog.New(slog.DiscardHandler), err); !errors.As(err, &he) || he.GetStatus() != http.StatusForbidden {
				t.Fatalf("Add answered %v, want a 403", err)
			}
			return he.Error()
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.got(t); got != want {
				t.Fatalf("the sentence is %q, want %q", got, want)
			}
		})
	}
}
