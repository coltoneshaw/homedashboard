package goals_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const containersPath = "/api/v1/goal-containers"

func str(s string) *string { return &s }

func TestMakingAContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Top"), goals.SortedAt(3))
	l2 := goals.AContainer(t, w.db, goals.Named("Two"), goals.Inside(top))
	l3 := goals.AContainer(t, w.db, goals.Named("Three"), goals.Inside(l2))
	l4 := goals.AContainer(t, w.db, goals.Named("Four"), goals.Inside(l3))
	away := goals.AContainer(t, w.db, goals.Named("Away"), goals.PutAwayOn(march10))
	cases := []struct {
		name   string
		client *apitest.Client
		body   wire.GoalContainerInput
		status int
		check  func(t *testing.T, got wire.GoalContainer)
	}{
		{
			"a top one goes last", w.parent(t),
			wire.GoalContainerInput{Name: "Next"},
			http.StatusCreated,
			func(t *testing.T, got wire.GoalContainer) {
				if got.Depth != 1 || got.SortOrder != 4 || got.ParentID != nil {
					t.Errorf("got depth %d, order %d, parent %v", got.Depth, got.SortOrder, got.ParentID)
				}
			},
		},
		{
			"one inside another, with a question and days", w.parent(t),
			wire.GoalContainerInput{ParentID: &top.ID, Name: "Health", Question: "What matters?", StartOn: str("2027-01-01"), EndOn: str("2027-12-31")},
			http.StatusCreated, func(t *testing.T, got wire.GoalContainer) {
				if got.Depth != 2 || got.Question != "What matters?" || got.StartOn == nil || *got.StartOn != "2027-01-01" || *got.ParentID != top.ID {
					t.Errorf("got %+v", got)
				}
			},
		},
		{
			"a note records who wrote it and when", w.parent(t),
			wire.GoalContainerInput{Name: "Noted", Note: "Be kind."},
			http.StatusCreated,
			func(t *testing.T, got wire.GoalContainer) {
				if got.NoteByID == nil || *got.NoteByID != w.alex.ID || got.NoteOn == nil || *got.NoteOn != "2027-03-10" {
					t.Errorf("byline is %v on %v", got.NoteByID, got.NoteOn)
				}
			},
		},
		{"a fifth level", w.parent(t), wire.GoalContainerInput{ParentID: &l4.ID, Name: "Five"}, http.StatusUnprocessableEntity, nil},
		{"inside one put away", w.parent(t), wire.GoalContainerInput{ParentID: &away.ID, Name: "In"}, http.StatusConflict, nil},
		{"inside one that is not there", w.parent(t), wire.GoalContainerInput{ParentID: new(int64), Name: "Lost"}, http.StatusUnprocessableEntity, nil},
		{"an end before the start", w.parent(t), wire.GoalContainerInput{Name: "Backwards", StartOn: str("2027-02-01"), EndOn: str("2027-01-01")}, http.StatusUnprocessableEntity, nil},
		{"no name", w.parent(t), wire.GoalContainerInput{}, http.StatusUnprocessableEntity, nil},
		{"a question too long", w.parent(t), wire.GoalContainerInput{Name: "Long", Question: string(make([]byte, 201))}, http.StatusUnprocessableEntity, nil},
		{"a kid", w.env.AsPerson(t, w.fi.ID), wire.GoalContainerInput{Name: "Mine"}, http.StatusForbidden, nil},
		{"the wall", w.wall(t), wire.GoalContainerInput{Name: "Wall"}, http.StatusForbidden, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodPost, containersPath, tc.body)
			apitest.WantStatus(t, resp, tc.status)
			if tc.check != nil {
				tc.check(t, apitest.Decode[wire.GoalContainer](t, resp))
			}
		})
	}
}

func TestChangingAContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	c := goals.AContainer(t, w.db, goals.Named("Year"))
	away := goals.AContainer(t, w.db, goals.Named("Old"), goals.PutAwayOn(march10))
	cases := []struct {
		name   string
		client *apitest.Client
		id     int64
		body   wire.GoalContainerChange
		status int
		check  func(t *testing.T, got wire.GoalContainer)
	}{
		{
			"words and place", w.parent(t), c.ID,
			wire.GoalContainerChange{Name: "Our year", Question: "What next?"},
			http.StatusOK,
			func(t *testing.T, got wire.GoalContainer) {
				if got.Name != "Our year" || got.Question != "What next?" || got.NoteByID != nil {
					t.Errorf("got %+v", got)
				}
			},
		},
		{
			"a note names its writer", w.env.AsPerson(t, w.jo.ID), c.ID,
			wire.GoalContainerChange{Name: "Year", Note: "More time outside."},
			http.StatusOK,
			func(t *testing.T, got wire.GoalContainer) {
				if got.Note != "More time outside." || got.NoteByID == nil || *got.NoteByID != w.jo.ID || *got.NoteOn != "2027-03-10" {
					t.Errorf("got %+v", got)
				}
			},
		},
		{
			"the same note keeps its writer", w.parent(t), c.ID,
			wire.GoalContainerChange{Name: "Year", Note: "More time outside."},
			http.StatusOK,
			func(t *testing.T, got wire.GoalContainer) {
				if *got.NoteByID != w.jo.ID {
					t.Errorf("writer changed to %d", *got.NoteByID)
				}
			},
		},
		{
			"clearing the note", w.parent(t), c.ID,
			wire.GoalContainerChange{Name: "Year"},
			http.StatusOK,
			func(t *testing.T, got wire.GoalContainer) {
				if got.Note != "" || got.NoteByID != nil || got.NoteOn != nil {
					t.Errorf("got %+v", got)
				}
			},
		},
		{"an end before the start", w.parent(t), c.ID, wire.GoalContainerChange{Name: "Year", StartOn: str("2027-02-01"), EndOn: str("2027-01-01")}, http.StatusUnprocessableEntity, nil},
		{"one put away", w.parent(t), away.ID, wire.GoalContainerChange{Name: "New"}, http.StatusConflict, nil},
		{"one that is not there", w.parent(t), 9999, wire.GoalContainerChange{Name: "New"}, http.StatusNotFound, nil},
		{"a kid", w.env.AsPerson(t, w.fi.ID), c.ID, wire.GoalContainerChange{Name: "Mine"}, http.StatusForbidden, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client, http.MethodPut, containersPath+"/"+strconv.FormatInt(tc.id, 10), tc.body)
			apitest.WantStatus(t, resp, tc.status)
			if tc.check != nil {
				tc.check(t, apitest.Decode[wire.GoalContainer](t, resp))
			}
		})
	}
}

func TestChangingAContainerReplacesItWhole(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	c := goals.AContainer(t, w.db, goals.Named("Year"))
	path := containersPath + "/" + strconv.FormatInt(c.ID, 10)
	parent := w.parent(t)

	resp := apitest.Do(t, parent, http.MethodPut, path,
		wire.GoalContainerChange{Name: "Year", StartOn: str("2027-01-01"), EndOn: str("2027-12-31"), SortOrder: 3})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalContainer](t, resp)
	if got.StartOn == nil || *got.StartOn != "2027-01-01" || got.EndOn == nil || *got.EndOn != "2027-12-31" || got.SortOrder != 3 {
		t.Fatalf("set reads %+v", got)
	}

	resp = apitest.Do(t, parent, http.MethodPut, path, wire.GoalContainerChange{Name: "Year", StartOn: str("2027-01-01")})
	apitest.WantStatus(t, resp, http.StatusOK)
	got = apitest.Decode[wire.GoalContainer](t, resp)
	if got.StartOn == nil || got.EndOn != nil || got.SortOrder != 0 {
		t.Errorf("a date left out stays: %+v", got)
	}

	resp = apitest.Do(t, parent, http.MethodPut, path, wire.GoalContainerChange{Name: "Year"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got = apitest.Decode[wire.GoalContainer](t, resp); got.StartOn != nil || got.EndOn != nil {
		t.Errorf("dates not cleared: %+v", got)
	}
}

func TestPuttingAContainerAwayAndBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	live := goals.AContainer(t, w.db, goals.Named("Live"))
	busy := goals.AContainer(t, w.db, goals.Named("Busy"))
	goals.ACount(t, w.db, goals.PlacedIn(busy))
	outer := goals.AContainer(t, w.db, goals.Named("Outer"), goals.PutAwayOn(march10))
	inner := goals.AContainer(t, w.db, goals.Named("Inner"), goals.Inside(outer), goals.PutAwayOn(march10))
	parent := w.parent(t)
	put := func(id int64, method string) *http.Response {
		return apitest.Do(t, parent, method, containersPath+"/"+strconv.FormatInt(id, 10)+"/put-away", nil)
	}

	apitest.WantStatus(t, put(busy.ID, http.MethodPut), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, put(outer.ID, http.MethodPut), http.StatusConflict)
	apitest.WantStatus(t, put(inner.ID, http.MethodPut), http.StatusConflict)
	apitest.WantStatus(t, put(live.ID, http.MethodDelete), http.StatusConflict)
	apitest.WantStatus(t, put(inner.ID, http.MethodDelete), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, w.env.AsPerson(t, w.fi.ID), http.MethodPut, containersPath+"/"+strconv.FormatInt(live.ID, 10)+"/put-away", nil), http.StatusForbidden)

	resp := put(live.ID, http.MethodPut)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.GoalContainer](t, resp); !got.IsPutAway || got.PutAwayOn == nil || *got.PutAwayOn != "2027-03-10" {
		t.Errorf("put away reads %+v", got)
	}
	resp = put(live.ID, http.MethodDelete)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.GoalContainer](t, resp); got.IsPutAway || got.PutAwayOn != nil {
		t.Errorf("brought back reads %+v", got)
	}
	apitest.WantStatus(t, put(outer.ID, http.MethodDelete), http.StatusOK)
	apitest.WantStatus(t, put(inner.ID, http.MethodDelete), http.StatusOK)
}

func TestPutAwayWithOnlyClosedGoalsAndMakingInOnePutAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	done := goals.AContainer(t, w.db, goals.Named("Done"))
	goals.ACount(t, w.db, goals.PlacedIn(done), goals.ClosedOn(march10, "reached"))
	away := goals.AContainer(t, w.db, goals.Named("Away"), goals.PutAwayOn(march10))
	below := goals.AContainer(t, w.db, goals.Named("Below"), goals.Inside(away))
	parent := w.parent(t)

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, containersPath+"/"+strconv.FormatInt(done.ID, 10)+"/put-away", nil), http.StatusOK)

	for _, tc := range []struct {
		name      string
		container int64
		status    int
	}{
		{"a container put away", done.ID, http.StatusConflict},
		{"one put away itself", away.ID, http.StatusConflict},
		{"one below another put away", below.ID, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := aNewHabit(w, tc.container)
			apitest.WantStatus(t, send(t, parent, http.MethodPost, "/api/v1/goals", body), tc.status)
		})
	}
	t.Run("one brought back", func(t *testing.T) {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, containersPath+"/"+strconv.FormatInt(done.ID, 10)+"/put-away", nil), http.StatusOK)
		apitest.WantStatus(t, send(t, parent, http.MethodPost, "/api/v1/goals", aNewHabit(w, done.ID)), http.StatusOK)
	})
}
