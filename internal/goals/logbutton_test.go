package goals_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestLogButtonWords(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	s := func(v string) *string { return &v }
	on := true
	for _, tc := range []struct {
		name      string
		client    func() *apitest.Client
		change    wire.GoalChange
		status    int
		wantLabel string
		wantPlus  bool
	}{
		{"set", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{LogLabel: s("We went"), IsUnderPlus: &on}, http.StatusOK, "We went", true},
		{"trimmed", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{LogLabel: s("  We went  ")}, http.StatusOK, "We went", false},
		{"clear", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{LogLabel: s("")}, http.StatusOK, "", false},
		{"blank is cleared", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{LogLabel: s("   ")}, http.StatusOK, "", false},
		{"too long", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{LogLabel: s(strings.Repeat("a", 25))}, http.StatusUnprocessableEntity, "", false},
		{"a kid on their own goal", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, wire.GoalChange{LogLabel: s("Done")}, http.StatusForbidden, "", false},
		{"a kid on a sibling's", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, wire.GoalChange{IsUnderPlus: &on}, http.StatusForbidden, "", false},
		{"the bare wall", func() *apitest.Client { return w.wall(t) }, wire.GoalChange{LogLabel: s("Done")}, http.StatusForbidden, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			habit := goals.AHabit(t, w.db, goals.ForEach(w.fi))
			path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
			resp := send(t, tc.client(), http.MethodPatch, path, tc.change)
			apitest.WantStatus(t, resp, tc.status)
			got := read[wire.GoalDetail](t, w.parent(t), path)
			if got.LogLabel != tc.wantLabel || got.IsUnderPlus != tc.wantPlus {
				t.Errorf("goal reads %q, %v; want %q, %v", got.LogLabel, got.IsUnderPlus, tc.wantLabel, tc.wantPlus)
			}
		})
	}

	t.Run("made with them", func(t *testing.T) {
		body := aNewHabit(w, goals.AContainer(t, w.db).ID)
		body.LogLabel, body.IsUnderPlus = " We went ", true
		resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goals", body)
		apitest.WantStatus(t, resp, http.StatusOK)
		if g := apitest.Decode[wire.GoalDetail](t, resp); g.LogLabel != "We went" || !g.IsUnderPlus {
			t.Errorf("made %q, %v", g.LogLabel, g.IsUnderPlus)
		}
	})
}
