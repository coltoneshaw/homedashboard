package fitness_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const base = "/api/v1/fitness"

// monday is the Monday of the stopped clock's week.
var monday = dates.MustParse("2026-12-14")

// world is a server whose clock is on the day `weekday` (1 is Monday) of
// the week of 14 December 2026.
func world(t *testing.T, weekday int) *apitest.Env {
	t.Helper()
	env := moduletest.New(t)
	env.Clock.Advance(time.Duration(weekday-1) * 24 * time.Hour)
	return env
}

// day is the date `offset` days from the Monday of the clock's week.
func day(offset int) string { return monday.AddDays(offset).String() }

func runOf(person int64, on string, hundredthMiles, seconds int) wire.FitnessWorkoutInput {
	return wire.FitnessWorkoutInput{PersonID: person, Day: on, Kind: "run", HundredthMiles: hundredthMiles, Seconds: seconds}
}

func liftOf(person int64, on string, name string, tenthPounds int) wire.FitnessWorkoutInput {
	return wire.FitnessWorkoutInput{
		PersonID: person, Day: on, Kind: "lift",
		Lifts: []wire.FitnessLift{{Name: name, Sets: []wire.FitnessSet{{Reps: 5, TenthPound: tenthPounds}, {Reps: 5, TenthPound: tenthPounds}}}},
	}
}

// logAs logs a workout as the client and wants it kept.
func logAs(t *testing.T, c *apitest.Client, in wire.FitnessWorkoutInput) wire.FitnessWorkoutDetail {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, base+"/workouts", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
}

func planAs(t *testing.T, c *apitest.Client, person int64, days ...wire.FitnessPlanDay) {
	t.Helper()
	if days == nil {
		days = []wire.FitnessPlanDay{}
	}
	resp := apitest.Do(t, c, http.MethodPut, base+"/plan/"+itoa(person), wire.FitnessPlanInput{Days: days})
	apitest.WantStatus(t, resp, http.StatusOK)
}

func planDay(weekday int, kind string) wire.FitnessPlanDay {
	return wire.FitnessPlanDay{Weekday: weekday, Kind: kind}
}

func getWeek(t *testing.T, c *apitest.Client) wire.FitnessWeek {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, base+"/week", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessWeek](t, resp)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// weekOf reads the week that holds a day and returns its Monday.
func weekOf(t *testing.T, c *apitest.Client, on string) string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, base+"/week?day="+on, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessWeek](t, resp).WeekOf
}
