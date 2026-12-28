package tasks_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func day(s string) *string { return &s }

// open is the person's open to-dos with this title, and the done ones.
func (w *world) series(t *testing.T, title string) (open, done []wire.Task) {
	t.Helper()
	for _, task := range w.listed(t, w.parent) {
		if task.Title != title {
			continue
		}
		if task.DoneOn == nil {
			open = append(open, task)
		} else {
			done = append(done, task)
		}
	}
	return open, done
}

// What a take back is refused with.
const (
	nextTicked  = "Take back the tick on the next one first."
	nextChanged = "The next one has been changed. Remove it first."
)

// has says whether the to-do is still there, whoever it is for.
func (w *world) has(t *testing.T, id int64) bool {
	t.Helper()
	for _, task := range w.listed(t, w.parent) {
		if task.ID == id {
			return true
		}
	}
	return false
}

// A to-do that repeats makes the next one when it is ticked, due on the
// rule's next day after the later of today and the day it was due, and none
// once the rule has ended. apitest.Today is Monday 14 December.
func TestATickedRepeatMakesTheNext(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		due    *string
		repeat wire.Repeat
		next   string // "" for none
	}{
		{"weekly any day, next week by its end", day("2026-12-14"), wire.Repeat{Every: "week", Interval: 1}, "2026-12-27"},
		{"no day is due today", nil, wire.Repeat{Every: "day", Interval: 1}, "2026-12-15"},
		{"ticked early counts from its day", day("2026-12-16"), wire.Repeat{Every: "week", Interval: 1, Weekdays: 4}, "2026-12-23"},
		{"late counts from today", day("2026-12-07"), wire.Repeat{Every: "week", Interval: 1, Weekdays: 1}, "2026-12-21"},
		{"on given weekdays", day("2026-12-14"), wire.Repeat{Every: "week", Interval: 1, Weekdays: 1 | 4}, "2026-12-16"},
		{"every two weeks", day("2026-12-14"), wire.Repeat{Every: "week", Interval: 2}, "2027-01-10"},
		{"the third Monday", day("2026-12-14"), wire.Repeat{Every: "month", Interval: 1, Nth: 3, Weekday: 1}, "2026-12-21"},
		{"the last time", day("2026-12-14"), wire.Repeat{Every: "day", Interval: 1, EndsOn: "2026-12-14"}, ""},
		{"monthly any day, next month by its end", day("2026-12-14"), wire.Repeat{Every: "month", Interval: 1}, "2027-01-31"},
		{"counted out", day("2026-12-13"), wire.Repeat{Every: "day", Interval: 1, Count: 2}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			title := "Repeat " + tt.name
			resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
				wire.TaskInput{Title: title, PersonID: w.fi, Due: tt.due, Repeat: &tt.repeat})
			apitest.WantStatus(t, resp, http.StatusCreated)
			made := apitest.Decode[wire.Task](t, resp)
			if made.Repeat == nil || made.StartsOn == nil || *made.StartsOn != *made.Due || made.RepeatLabel == "" {
				t.Fatalf("made: %+v", made)
			}
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(made.ID), nil), http.StatusOK)
			open, done := w.series(t, title)
			if len(done) != 1 || done[0].ID != made.ID {
				t.Fatalf("done: %+v", done)
			}
			if tt.next == "" {
				if len(open) != 0 {
					t.Fatalf("made another after the end: %+v", open)
				}
				return
			}
			if len(open) != 1 || open[0].Due == nil || *open[0].Due != tt.next {
				t.Fatalf("next: %+v, want due %s", open, tt.next)
			}
			n := open[0]
			if *n.Repeat != *made.Repeat || *n.StartsOn != *made.StartsOn || n.RepeatLabel != made.RepeatLabel {
				t.Fatalf("the next one's rule: %+v, made %+v", n, made)
			}
		})
	}
}

// Taking a tick back takes away the one it made, so a to-do that repeats is
// never open twice; it is refused once that one is ticked too.
func TestTakingBackARepeatsTick(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	weekly := wire.Repeat{Every: "week", Interval: 1}
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
		wire.TaskInput{Title: "Bins", PersonID: w.fi, Due: day("2026-12-14"), Repeat: &weekly})
	apitest.WantStatus(t, resp, http.StatusCreated)
	first := apitest.Decode[wire.Task](t, resp)

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(first.ID), nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, donePath(first.ID), nil), http.StatusOK)
	if open, done := w.series(t, "Bins"); len(open) != 1 || open[0].ID != first.ID || len(done) != 0 {
		t.Fatalf("after taking it back: open %+v, done %+v", open, done)
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(first.ID), nil), http.StatusOK)
	open, _ := w.series(t, "Bins")
	if len(open) != 1 {
		t.Fatalf("ticked again: %+v", open)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(open[0].ID), nil), http.StatusOK)
	if got := apitest.WantProblem(t, apitest.Do(t, w.parent, http.MethodDelete, donePath(first.ID), nil), http.StatusConflict); got != nextTicked {
		t.Fatalf("taking back an earlier tick: %q", got)
	}
}

// A take back removes the next one only while it is open and as it was made:
// moved to someone else, edited or ticked, it is kept and the take back is
// refused. Who may take the tick back is the same for a kid and a parent.
func TestTakingBackKeepsAChangedNextOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	note, sooner := "Bring the green one", day("2026-12-20")
	tests := []struct {
		name   string
		change *wire.TaskChange
		tick   bool
		status int
		want   string
	}{
		{"untouched", nil, false, http.StatusOK, ""},
		{"moved to a sibling", &wire.TaskChange{PersonID: &w.wren}, false, http.StatusConflict, nextChanged},
		{"edited note", &wire.TaskChange{Note: &note}, false, http.StatusConflict, nextChanged},
		{"edited day", &wire.TaskChange{Due: sooner}, false, http.StatusConflict, nextChanged},
		{"already ticked", nil, true, http.StatusConflict, nextTicked},
	}
	for _, as := range []struct {
		name string
		c    *apitest.Client
	}{{"kid", w.kidFi}, {"parent", w.parent}} {
		for _, tt := range tests {
			t.Run(as.name+" "+tt.name, func(t *testing.T) {
				t.Parallel()
				title := "Back " + as.name + " " + tt.name
				weekly := wire.Repeat{Every: "week", Interval: 1}
				resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
					wire.TaskInput{Title: title, PersonID: w.fi, Due: day("2026-12-14"), Repeat: &weekly})
				apitest.WantStatus(t, resp, http.StatusCreated)
				first := apitest.Decode[wire.Task](t, resp)
				apitest.WantStatus(t, apitest.Do(t, as.c, http.MethodPut, donePath(first.ID), nil), http.StatusOK)
				open, _ := w.series(t, title)
				if len(open) != 1 {
					t.Fatalf("the next one: %+v", open)
				}
				next := open[0].ID
				if tt.change != nil {
					apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, path(next), *tt.change), http.StatusOK)
				}
				if tt.tick {
					apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(next), nil), http.StatusOK)
				}

				resp = apitest.Do(t, as.c, http.MethodDelete, donePath(first.ID), nil)
				if tt.want != "" {
					if got := apitest.WantProblem(t, resp, tt.status); got != tt.want {
						t.Fatalf("refused with %q, want %q", got, tt.want)
					}
					if !w.has(t, next) {
						t.Fatal("the next one was removed")
					}
					if _, done := w.series(t, title); len(done) == 0 || done[0].ID != first.ID {
						t.Fatalf("the first one lost its tick: %+v", done)
					}
					return
				}
				apitest.WantStatus(t, resp, tt.status)
				if w.has(t, next) {
					t.Fatal("the next one is still there")
				}
			})
		}
	}
}

// A change sets or takes away the rule; a to-do that repeats keeps a day.
func TestChangingARepeat(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tests := []struct {
		name   string
		change wire.TaskChange
		status int
		label  bool
	}{
		{"set a rule", wire.TaskChange{Repeat: &wire.Repeat{Every: "month", Interval: 1}}, http.StatusOK, true},
		{"a rule it cannot keep", wire.TaskChange{Repeat: &wire.Repeat{Every: "day", Interval: 1, Weekdays: 1}}, http.StatusUnprocessableEntity, true},
		{"take the day from one that repeats", wire.TaskChange{ClearDue: true}, http.StatusUnprocessableEntity, true},
		{"a day after it stops", wire.TaskChange{Due: day("2027-02-01")}, http.StatusUnprocessableEntity, true},
		{"take both away", wire.TaskChange{ClearDue: true, ClearRepeat: true}, http.StatusOK, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			title := "Change " + tt.name
			ends := wire.Repeat{Every: "week", Interval: 1, EndsOn: "2027-01-31"}
			resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks",
				wire.TaskInput{Title: title, PersonID: w.fi, Due: day("2026-12-14"), Repeat: &ends})
			apitest.WantStatus(t, resp, http.StatusCreated)
			id := apitest.Decode[wire.Task](t, resp).ID
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, path(id), tt.change), tt.status)
			open, _ := w.series(t, title)
			if len(open) != 1 || (open[0].RepeatLabel != "") != tt.label {
				t.Fatalf("after: %+v", open)
			}
		})
	}
}

// A to-do that happens once leaves out repeat and startsOn and sends an
// empty repeatLabel, as chores and the calendar do.
func TestAOneOffSendsAnEmptyLabel(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	resp := apitest.Do(t, w.parent, http.MethodPost, "/api/v1/tasks", wire.TaskInput{Title: "Once", PersonID: w.fi})
	apitest.WantStatus(t, resp, http.StatusCreated)
	var got map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if label, ok := got["repeatLabel"]; !ok || label != "" {
		t.Errorf("repeatLabel = %v (sent %v), want empty", label, ok)
	}
	for _, key := range []string{"repeat", "startsOn"} {
		if _, ok := got[key]; ok {
			t.Errorf("%s is sent for a one-off", key)
		}
	}
}
