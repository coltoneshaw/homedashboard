package chores_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const jobsPath = "/api/v1/chores/jobs"

func TestAddingAJobChecksTheRequest(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi").ID
	parent := env.AsParent(t)
	published := env.Published(t)

	weekday, badWeekday := 4, 8
	day, notADay := "2026-12-18", "soon"
	missing := int64(9999)
	base := func(change func(*wire.ChoreJobInput)) wire.ChoreJobInput {
		in := wire.ChoreJobInput{Title: "Feed the dogs", Cadence: "daily", PersonID: &fi, Stars: 1, DayPart: "morning"}
		change(&in)
		return in
	}
	tests := []struct {
		name   string
		in     wire.ChoreJobInput
		status int
	}{
		{"a daily job", base(func(*wire.ChoreJobInput) {}), http.StatusCreated},
		{"a weekly job due on a day", base(func(in *wire.ChoreJobInput) { in.Cadence = "weekly"; in.DueWeekday = &weekday }), http.StatusCreated},
		{"a grab that repeats", base(func(in *wire.ChoreJobInput) { in.Cadence = "monthly"; in.PersonID = nil }), http.StatusCreated},
		{"a one-off grab with a day", base(func(in *wire.ChoreJobInput) { in.Cadence = "once"; in.PersonID = nil; in.DueOn = &day }), http.StatusCreated},
		{"a one-off grab with no day", base(func(in *wire.ChoreJobInput) { in.Cadence = "once"; in.PersonID = nil }), http.StatusCreated},
		{"a one-off with an owner", base(func(in *wire.ChoreJobInput) { in.Cadence = "once" }), http.StatusUnprocessableEntity},
		{"a day on a repeating job", base(func(in *wire.ChoreJobInput) { in.DueOn = &day }), http.StatusUnprocessableEntity},
		{"a bad day", base(func(in *wire.ChoreJobInput) { in.Cadence = "once"; in.PersonID = nil; in.DueOn = &notADay }), http.StatusUnprocessableEntity},
		{"a weekday on a daily job", base(func(in *wire.ChoreJobInput) { in.DueWeekday = &weekday }), http.StatusUnprocessableEntity},
		{"a weekday past Sunday", base(func(in *wire.ChoreJobInput) { in.Cadence = "weekly"; in.DueWeekday = &badWeekday }), http.StatusUnprocessableEntity},
		{"no title", base(func(in *wire.ChoreJobInput) { in.Title = "" }), http.StatusUnprocessableEntity},
		{"too many stars", base(func(in *wire.ChoreJobInput) { in.Stars = 11 }), http.StatusUnprocessableEntity},
		{"no stars", base(func(in *wire.ChoreJobInput) { in.Stars = 0 }), http.StatusUnprocessableEntity},
		{"an unknown cadence", base(func(in *wire.ChoreJobInput) { in.Cadence = "yearly" }), http.StatusUnprocessableEntity},
		{"an unknown day part", base(func(in *wire.ChoreJobInput) { in.DayPart = "noon" }), http.StatusUnprocessableEntity},
		{"someone who is not in the family", base(func(in *wire.ChoreJobInput) { in.PersonID = &missing }), http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPost, jobsPath, tt.in)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status == http.StatusCreated {
				got := apitest.Decode[wire.ChoreJob](t, resp)
				if got.ID == 0 || got.Title != tt.in.Title || got.Cadence != tt.in.Cadence || got.DayPart != tt.in.DayPart {
					t.Fatalf("job = %+v", got)
				}
			}
		})
	}
	events := published()
	if n := countOf(events, "chores.changed: chores,todos,people"); n != 5 {
		t.Fatalf("published %d chores.changed, want 5: %v", n, events)
	}
}

func countOf(list []string, want string) int {
	n := 0
	for _, s := range list {
		if s == want {
			n++
		}
	}
	return n
}

func TestOnlyAParentManagesJobs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi").ID
	in := wire.ChoreJobInput{Title: "Sweep", Cadence: "daily", PersonID: &fi, Stars: 1, DayPart: "anytime"}
	tests := []struct {
		name   string
		client *apitest.Client
		want   int
	}{
		{"the bare wall", env.AsDevice(t), http.StatusForbidden},
		{"a kid", env.AsPerson(t, fi), http.StatusForbidden},
		{"a parent", env.AsParent(t), http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodGet, jobsPath, nil), tt.want)
			if tt.want != http.StatusOK {
				apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodPost, jobsPath, in), tt.want)
				apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodDelete, jobsPath+"/1", nil), tt.want)
			}
		})
	}
}

func TestChangeRemoveAndOrderJobs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	parent := env.AsParent(t)

	add := func(title string, who int64) wire.ChoreJob {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodPost, jobsPath,
			wire.ChoreJobInput{Title: title, Cadence: "weekly", PersonID: &who, Stars: 2, DayPart: "anytime"})
		apitest.WantStatus(t, resp, http.StatusCreated)
		return apitest.Decode[wire.ChoreJob](t, resp)
	}
	list := func() []wire.ChoreJob {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodGet, jobsPath, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.ChoreJobs](t, resp).Jobs
	}
	ids := func(jobs []wire.ChoreJob) []int64 {
		out := make([]int64, 0, len(jobs))
		for _, j := range jobs {
			out = append(out, j.ID)
		}
		return out
	}

	a, b, c := add("A", fi), add("B", wren), add("C", fi)
	if got := ids(list()); !slices.Equal(got, []int64{a.ID, b.ID, c.ID}) {
		t.Fatalf("new jobs go last, in order: %v", got)
	}

	t.Run("change", func(t *testing.T) {
		in := b.ChoreJobInput
		in.Title, in.Stars = "B two", 5
		resp := apitest.Do(t, parent, http.MethodPut, jobsPath+"/"+strconv.FormatInt(b.ID, 10), in)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.ChoreJob](t, resp); got.Title != "B two" || got.Stars != 5 || got.SortOrder != b.SortOrder {
			t.Fatalf("changed = %+v", got)
		}
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, jobsPath+"/99999", in), http.StatusNotFound)
	})

	t.Run("order", func(t *testing.T) {
		tests := []struct {
			name   string
			ids    []int64
			status int
		}{
			{"every job once", []int64{c.ID, a.ID, b.ID}, http.StatusOK},
			{"one left out", []int64{c.ID, a.ID}, http.StatusUnprocessableEntity},
			{"one twice", []int64{c.ID, a.ID, a.ID}, http.StatusUnprocessableEntity},
			{"one that is not a job", []int64{c.ID, a.ID, 99999}, http.StatusUnprocessableEntity},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				resp := apitest.Do(t, parent, http.MethodPut, jobsPath+"/order", wire.ChoreJobOrder{IDs: tt.ids})
				apitest.WantStatus(t, resp, tt.status)
			})
		}
		if got := ids(list()); !slices.Equal(got, []int64{c.ID, a.ID, b.ID}) {
			t.Fatalf("order = %v", got)
		}
	})

	t.Run("remove archives", func(t *testing.T) {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, jobsPath+"/"+strconv.FormatInt(a.ID, 10), nil), http.StatusNoContent)
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, jobsPath+"/"+strconv.FormatInt(a.ID, 10), nil), http.StatusNotFound)
		if got := ids(list()); !slices.Equal(got, []int64{c.ID, b.ID}) {
			t.Fatalf("after remove = %v", got)
		}
		// A gone job cannot be put in the order again.
		resp := apitest.Do(t, parent, http.MethodPut, jobsPath+"/order", wire.ChoreJobOrder{IDs: []int64{a.ID, b.ID, c.ID}})
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	})
}

func TestTheSeedWritesEveryoneJobs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, jobsPath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	jobs := apitest.Decode[wire.ChoreJobs](t, resp).Jobs
	owners, grabs, once := map[int64]int{}, 0, 0
	for _, j := range jobs {
		if j.PersonID == nil {
			grabs++
		} else {
			owners[*j.PersonID]++
		}
		if j.Cadence == "once" {
			once++
		}
	}
	if len(owners) != 4 || grabs < 3 || once != 1 {
		t.Fatalf("owners %v, grabs %d, one-offs %d", owners, grabs, once)
	}
}
