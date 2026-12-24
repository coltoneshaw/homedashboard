package today_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A calendar given to someone who has left is nobody's: its events are on
// no person's day and give nobody a leave time, and tomorrow's plan names
// nobody for them. A family calendar is still everyone's.
func TestADepartedPersonsCalendarIsOnNobodysDay(t *testing.T) {
	t.Parallel()
	for _, reader := range []string{"a parent", "a kid", "the other parent", "the bare wall", "a read token"} {
		t.Run(reader, func(t *testing.T) {
			t.Parallel()
			w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 7)
			byName := map[string]store.Person{}
			for _, p := range w.people {
				byName[p.Name] = p
			}
			wren, fi, alex := byName["Wren"], byName["Fi"], byName["Alex"]
			at := func(day, h int) time.Time { return w.today.AddDays(day).At(w.loc, h, 0) }
			w.event(t, "Family", "everything", nil, "Family breakfast", at(0, 8), at(0, 9), false)
			w.event(t, "Wren's", "everything", &wren.ID, "Swim squad", at(0, 9), at(0, 10), false)
			w.event(t, "Wren's tomorrow", "everything", &wren.ID, "Swim meet", at(1, 9), at(1, 10), false)
			if err := store.Exec(t.Context(), w.env.DB, "leave", `UPDATE people SET active = FALSE WHERE id = $1`, wren.ID); err != nil {
				t.Fatal(err)
			}
			c := map[string]*apitest.Client{
				"a parent": w.env.AsParent(t), "a kid": w.env.AsPerson(t, fi.ID), "the other parent": w.env.AsPerson(t, byName["Jo"].ID),
				"the bare wall": w.env.AsDevice(t), "a read token": w.env.AsService(t, "read"),
			}[reader]

			for _, p := range []store.Person{alex, fi} {
				day := w.get(t, c, p.ID)
				if got := titles(day.Items); !same(got, []string{"Family breakfast"}) {
					t.Fatalf("%s's day: %v", p.Name, got)
				}
				if !day.Items[0].IsFamily {
					t.Fatalf("the family's event: %+v", day.Items[0])
				}
			}

			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/today/leave-times", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			for _, l := range apitest.Decode[wire.LeaveTimes](t, resp).LeaveTimes {
				if l.Title != "Family breakfast" {
					t.Fatalf("a leave time from a departed person's calendar: %+v", l)
				}
			}

			resp = apitest.Do(t, c, http.MethodGet, "/api/v1/today/tomorrow", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			items := apitest.Decode[wire.TomorrowPlan](t, resp).Items
			i := slices.IndexFunc(items, func(it wire.PlanItem) bool { return it.Title == "Swim meet" })
			if i < 0 || len(items[i].PersonIDs) != 0 {
				t.Fatalf("tomorrow's plan: %+v", items)
			}
		})
	}
}
