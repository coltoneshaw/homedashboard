package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A reason a parent typed on a skip or on time away is free text, so only a
// parent (or a token with the admin scope) reads it.
func TestAReasonGoesOnlyToAParent(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	alex := w.parent(t)
	const why = "At Grandma's"
	skip := send[wire.GoalSkip](t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-01-14", "reason": why}, http.StatusCreated)
	if skip.Reason != why {
		t.Errorf("the answer to the skip create carries %q, want %q", skip.Reason, why)
	}
	away := send[wire.GoalAway](t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": w.finn.ID, "fromOn": "2027-01-20", "toOn": "2027-01-22", "reason": why}, http.StatusCreated)
	if away.Reason != why {
		t.Errorf("the answer to the away create carries %q, want %q", away.Reason, why)
	}

	readers := []struct {
		name   string
		client *apitest.Client
		sees   bool
	}{
		{"the bare wall", w.wall(t), false},
		{"a kid", w.asKid(t, w.finn), false},
		{"a token that only reads", w.env.AsService(t, auth.ScopeRead), false},
		{"a parent", alex, true},
		{"a token with the admin scope", w.env.AsService(t, auth.ScopeAdmin), true},
	}
	for _, r := range readers {
		want := ""
		if r.sees {
			want = why
		}
		list := send[wire.GoalSkipList](t, r.client, http.MethodGet, fmt.Sprintf("/api/v1/goal-skips?goalId=%d", h.Goal.ID), nil, http.StatusOK)
		if len(list.Skips) != 1 || list.Skips[0].Reason != want || list.Skips[0].CreatedByID == nil {
			t.Errorf("%s: list-goal-skips gives %+v, want reason %q and who made it", r.name, list.Skips, want)
		}
		detail := send[wire.GoalDetail](t, r.client, http.MethodGet, goalPath(h.Goal.ID), nil, http.StatusOK)
		if len(detail.Skips) != 1 || detail.Skips[0].Reason != want {
			t.Errorf("%s: the goal's skips give %+v, want reason %q", r.name, detail.Skips, want)
		}
		aways := send[wire.GoalAwayList](t, r.client, http.MethodGet, "/api/v1/goal-away", nil, http.StatusOK)
		if len(aways.Away) != 1 || aways.Away[0].Reason != want || aways.Away[0].FromOn != "2027-01-20" || aways.Away[0].CreatedByID == nil {
			t.Errorf("%s: list-goal-away gives %+v, want reason %q and the days", r.name, aways.Away, want)
		}
	}
}
