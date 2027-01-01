package projects_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// goalDo links a goal to a project (POST) or drops the link (DELETE).
func goalDo(t *testing.T, c *apitest.Client, method string, id, seriesID int64) *http.Response {
	t.Helper()
	if method == http.MethodPost {
		return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/goals", id), wire.ProjectGoal{SeriesID: seriesID})
	}
	return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/goals/%d", id, seriesID), nil)
}

// goal makes a goal as a parent, owned by the kid, and returns its series.
func (w *world) goal(t *testing.T, title string) (goalID, seriesID int64) {
	t.Helper()
	container := apitest.Decode[wire.GoalContainer](t,
		apitest.Do(t, w.parent, http.MethodPost, "/api/v1/goal-containers", wire.GoalContainerInput{Name: title + " box"}))
	target := int64(3000)
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/goals", wire.GoalNew{
		ContainerID: container.ID, Title: title, TypeKey: "habit", Frame: "repeating", Period: "week",
		Rhythm: "week", TargetMilli: &target, StartOn: "2026-12-14", Audience: "people", Tracking: "each",
		OwnerIDs: []int64{w.kidID},
	})
	apitest.WantStatus(t, resp, http.StatusOK)
	made := apitest.Decode[wire.GoalDetail](t, resp)
	return made.ID, made.SeriesID
}

func linked(p wire.Project) []int64 {
	out := make([]int64, 0, len(p.Goals))
	for _, g := range p.Goals {
		out = append(out, g.SeriesID)
	}
	return out
}

// one is the project with id as the reader gets it in the list.
func one(t *testing.T, c *apitest.Client, id int64) wire.Project {
	t.Helper()
	for _, p := range get[wire.Projects](t, c, "/api/v1/projects").Projects {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("project %d is not listed", id)
	return wire.Project{}
}

// rawProjects is the list as the reader gets it, byte for byte.
func rawProjects(t *testing.T, c *apitest.Client) []byte {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/projects", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestAProjectLinksGoals is a parent linking and unlinking goals: the links
// are listed in the order made, a link twice is one, a goal that is not there
// is a 404, a seventh is refused, and the kid cannot link.
func TestAProjectLinksGoals(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	_, a := w.goal(t, "Read")
	_, b := w.goal(t, "Run")

	steps := []struct {
		name   string
		c      *apitest.Client
		method string
		series int64
		status int
		want   []int64
	}{
		{"link one", w.parent, http.MethodPost, a, http.StatusNoContent, []int64{a}},
		{"link another", w.parent, http.MethodPost, b, http.StatusNoContent, []int64{a, b}},
		{"link again is one", w.parent, http.MethodPost, a, http.StatusNoContent, []int64{a, b}},
		{"a goal that is not there", w.parent, http.MethodPost, b + 1000, http.StatusNotFound, []int64{a, b}},
		{"a kid cannot link", w.kid, http.MethodPost, b, http.StatusForbidden, []int64{a, b}},
		{"a kid cannot unlink", w.kid, http.MethodDelete, a, http.StatusForbidden, []int64{a, b}},
		{"unlink", w.parent, http.MethodDelete, a, http.StatusNoContent, []int64{b}},
		{"unlink one not linked", w.parent, http.MethodDelete, a, http.StatusNotFound, []int64{b}},
	}
	for _, s := range steps {
		apitest.WantStatus(t, goalDo(t, s.c, s.method, p.ID, s.series), s.status)
		if got := linked(one(t, w.parent, p.ID)); !slices.Equal(got, s.want) {
			t.Fatalf("%s: links %v, want %v", s.name, got, s.want)
		}
	}

	for i := range 5 {
		_, s := w.goal(t, fmt.Sprintf("More %d", i))
		apitest.WantStatus(t, goalDo(t, w.parent, http.MethodPost, p.ID, s), http.StatusNoContent)
	}
	_, seventh := w.goal(t, "Seventh")
	apitest.WantStatus(t, goalDo(t, w.parent, http.MethodPost, p.ID, seventh), http.StatusConflict)
}

// TestAHiddenGoalLinkIsNoLink is a reader who may not see a linked goal: the
// list is the same bytes as one with no link, and linking it as a
// parent who may not see it either is the 404 of a goal that is not there.
func TestAHiddenGoalLinkIsNoLink(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	_, series := w.goal(t, "Read")
	before := rawProjects(t, w.kid)
	if bytes.Contains(before, []byte(`"goals"`)) {
		t.Fatalf("a project with no link sends goals: %s", before)
	}
	apitest.WantStatus(t, goalDo(t, w.parent, http.MethodPost, p.ID, series), http.StatusNoContent)
	if got := linked(one(t, w.kid, p.ID)); !slices.Equal(got, []int64{series}) {
		t.Fatalf("the kid sees links %v before the goal is hidden", got)
	}

	admin := w.ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, fmt.Sprintf("/api/v1/visibility/goals.goal.%d", series),
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	if after := rawProjects(t, w.kid); !bytes.Equal(after, before) {
		t.Errorf("a hidden link is not the same bytes as no link:\n%s\n%s", after, before)
	}
	if got := linked(one(t, w.parent, p.ID)); !slices.Equal(got, []int64{series}) {
		t.Errorf("the parent sees links %v, want the hidden goal", got)
	}
}

// TestGoalLinksOverAndGone is the links of a project that is over, which
// stay and are listed but take no change, and of a goal deleted, which goes
// with it. A template saved from the project carries no link.
func TestGoalLinksOverAndGone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	goalA, a := w.goal(t, "Read")
	_, b := w.goal(t, "Run")
	for _, s := range []int64{a, b} {
		apitest.WantStatus(t, goalDo(t, w.parent, http.MethodPost, p.ID, s), http.StatusNoContent)
	}

	resp := apitest.Do(t, w.parent, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/template", p.ID),
		wire.ProjectTemplateSave{Name: "Our game night"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	tp := apitest.Decode[wire.ProjectTemplate](t, resp)
	resp = apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{TemplateID: tp.ID, Name: "Next one", IsForEveryone: true})
	apitest.WantStatus(t, resp, http.StatusCreated)
	if got := apitest.Decode[wire.Project](t, resp); len(got.Goals) != 0 {
		t.Errorf("a project from the template has links %v", linked(got))
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, fmt.Sprintf("/api/v1/goals/%d", goalA), nil), http.StatusNoContent)
	if got := linked(one(t, w.parent, p.ID)); !slices.Equal(got, []int64{b}) {
		t.Fatalf("after the goal is deleted: links %v, want %v", got, []int64{b})
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(p.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	_, c := w.goal(t, "Swim")
	for _, m := range []struct {
		method string
		series int64
	}{{http.MethodPost, c}, {http.MethodDelete, b}} {
		apitest.WantStatus(t, goalDo(t, w.parent, m.method, p.ID, m.series), http.StatusConflict)
	}
	if got := linked(one(t, w.parent, p.ID)); !slices.Equal(got, []int64{b}) {
		t.Errorf("an over project lists links %v, want %v", got, []int64{b})
	}
}

// TestSeenGoalsCannotTellHiddenFromMissing is the seam itself, asked as the
// kid: a goal hidden from them and one that was never made come back the
// same, and cost the same number of statements.
func TestSeenGoalsCannotTellHiddenFromMissing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	_, shown := w.goal(t, "Read")
	_, hidden := w.goal(t, "Run")
	admin := w.ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, fmt.Sprintf("/api/v1/visibility/goals.goal.%d", hidden),
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	seer := w.ts.Src.GoalSeer
	if seer == nil {
		t.Fatal("no goal seer")
	}
	ctx := auth.With(t.Context(), auth.Identity{Principal: auth.Principal{
		Kind: auth.KindPIN, DeviceID: 1, PersonID: w.kidID, Role: auth.RoleKid,
	}})
	ask := func(id int64) ([]int64, int64) {
		t.Helper()
		at := w.ts.DB.Statements()
		got, err := seer.SeenGoals(ctx, []int64{shown, id})
		if err != nil {
			t.Fatal(err)
		}
		return got, w.ts.DB.Statements() - at
	}
	hiddenGot, hiddenCost := ask(hidden)
	missingGot, missingCost := ask(hidden + 1000)
	if !slices.Equal(hiddenGot, []int64{shown}) || !slices.Equal(missingGot, hiddenGot) {
		t.Errorf("hidden gives %v, missing gives %v, want both %v", hiddenGot, missingGot, []int64{shown})
	}
	if hiddenCost != missingCost {
		t.Errorf("hidden costs %d statements, missing %d", hiddenCost, missingCost)
	}
}

// Linking a goal and dropping one tell exactly what a change to the project
// tells, so a reader who may not see the goal hears nothing that says a
// link moved: the same type and topics as PATCH, and nothing else.
func TestALinkTellsWhatAChangeTells(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	_, series := w.goal(t, "Read")
	heard := w.ts.Published(t)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, projectPath(p.ID), wire.ProjectChange{Name: new("Games")}), http.StatusOK)
	change := heard()
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apitest.WantStatus(t, goalDo(t, w.parent, method, p.ID, series), http.StatusNoContent)
		if got := heard(); len(change) != 1 || !slices.Equal(got, change) {
			t.Fatalf("%s told %q, a change tells %q", method, got, change)
		}
	}
}
