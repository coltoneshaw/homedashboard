package seed_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestOutputsByDayOverTheSeed reads each total the platform adds up day by
// day over a seeded household: the days run from the window's first day to
// today, add up to the total (a sum) or count it (days), and the total is
// the same as without byDay. Money's days reach a parent alone.
func TestOutputsByDayOverTheSeed(t *testing.T) {
	t.Parallel()
	o := &outward{t: t}
	env := moduletest.New(t, o.connected()...)
	env.Seeded(t)
	for _, job := range env.Modules.Jobs() {
		if err := job.Run(t.Context()); err != nil {
			t.Logf("%s: %v", job.Name, err)
		}
	}
	runner, err := store.QueryOne(t.Context(), env.DB, "the person who runs most", store.Value[int64],
		`SELECT person_id FROM fitness_workouts WHERE kind = 'run' GROUP BY person_id ORDER BY count(*) DESC, person_id LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	category, err := store.QueryOne(t.Context(), env.DB, "the category spent from most this month", store.Value[string],
		`SELECT category_ref FROM money_transactions
		WHERE happened_on BETWEEN date_trunc('month', $1::date)::date AND $1::date AND category_ref <> '' AND amount_milli < 0
		GROUP BY category_ref ORDER BY count(*) DESC, category_ref LIMIT 1`, apitest.Today)
	if err != nil {
		t.Fatal(err)
	}
	today := dates.MustParse(apitest.Today)
	parent := env.AsParent(t)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	wall := env.AsDevice(t)

	read := func(t *testing.T, c *apitest.Client, ask wire.OutputAsk) wire.OutputAnswer {
		t.Helper()
		b, err := json.Marshal([]wire.OutputAsk{ask})
		if err != nil {
			t.Fatal(err)
		}
		got := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, c, http.MethodGet,
			"/api/v1/outputs/read?"+url.Values{"ask": {string(b)}}.Encode(), nil))
		if len(got.Answers) != 1 {
			t.Fatalf("%d answers to one ask", len(got.Answers))
		}
		return got.Answers[0]
	}

	cases := []struct {
		name        string
		ask         wire.OutputAsk
		countDays   bool
		parentsOnly bool
	}{
		{"Fitness workouts over the month", wire.OutputAsk{Key: "fitness.workouts", PersonID: runner, Window: "month"}, true, false},
		{"Fitness workouts over the week", wire.OutputAsk{Key: "fitness.workouts", PersonID: runner, Window: "week"}, true, false},
		{"Fitness miles over the month", wire.OutputAsk{Key: "fitness.miles", PersonID: runner, Window: "month"}, false, false},
		{"Money spending over the month", wire.OutputAsk{Key: "money.spending", Picked: wire.GoalPicked{"categories": {category}}, Window: "month"}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plain := read(t, parent, tc.ask)
			byDay := tc.ask
			byDay.ByDay = true
			got := read(t, parent, byDay)
			if got.Standing != "ok" || got.ValueMilli == nil {
				t.Fatalf("as a parent: %+v", got)
			}
			if plain.ValueMilli == nil || *plain.ValueMilli != *got.ValueMilli || plain.Days != nil {
				t.Errorf("without byDay %+v, with %d", plain, *got.ValueMilli)
			}
			from := today.MonthStart()
			if tc.ask.Window == "week" {
				from = today.Monday()
			}
			if want := today.Sub(from) + 1; len(got.Days) != want {
				t.Fatalf("%d days, want %d from %s to %s", len(got.Days), want, from, today)
			}
			var sum, active int64
			for i, d := range got.Days {
				if d.On != from.AddDays(i).String() {
					t.Errorf("day %d is %s, want %s", i, d.On, from.AddDays(i))
				}
				if tc.countDays && d.ValueMilli != 0 && d.ValueMilli != 1000 {
					t.Errorf("a day counted %d, want 0 or 1000", d.ValueMilli)
				}
				sum += d.ValueMilli
				if d.ValueMilli != 0 {
					active++
				}
			}
			if sum != *got.ValueMilli || active == 0 {
				t.Errorf("the days add up to %d over %d days, the total is %d", sum, active, *got.ValueMilli)
			}
			for _, r := range []struct {
				name string
				c    *apitest.Client
			}{{"a kid", kid}, {"the wall", wall}} {
				// What a kid or the wall may read follows the household's
				// rules; days come only with the number they add up to.
				a := read(t, r.c, byDay)
				switch {
				case tc.parentsOnly && a.Standing != "unavailable":
					t.Errorf("%s was told %+v", r.name, a)
				case a.Standing == "unavailable" && (a.Days != nil || a.ValueMilli != nil):
					t.Errorf("%s is unavailable and was told %+v", r.name, a)
				case a.Standing == "ok" && (len(a.Days) != len(got.Days) || *a.ValueMilli != *got.ValueMilli):
					t.Errorf("%s: %d days and %d, want %d and %d", r.name, len(a.Days), *a.ValueMilli, len(got.Days), *got.ValueMilli)
				}
			}
		})
	}
}
