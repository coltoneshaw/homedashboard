package today_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Through the real Calendar: a health entry reads "Appointment", and a
// calendar a parent hides never reaches Today, whatever its time.
func TestTodayAnswersWhatTheRealCalendarShowsTheWall(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	people := env.People(t)
	st, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	today := dates.Of(env.Clock.Now().In(st.Location()))
	at := func(offset, hour int) time.Time { return today.AddDays(offset).At(st.Location(), hour, 0) }

	add := func(name, shows string, health bool, person int64, title string, start time.Time) {
		t.Helper()
		err := env.DB.InTx(t.Context(), func(tx store.Tx) error {
			id, err := store.QueryOne(t.Context(), tx, "feed", store.Value[int64], `
				INSERT INTO calendar_feeds (outside_ref, name, shows, can_write, is_health, person_id, created_at, updated_at)
				VALUES ($1, $1, $2, FALSE, $3, $4, $5, $5) RETURNING id`, name, shows, health, person, start)
			if err != nil {
				return err
			}
			_, err = store.QueryOne(t.Context(), tx, "event", store.Value[int64], `
				INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at, location)
				VALUES ($1, 'e', 'e', $2, $3::timestamptz, $3::timestamptz + interval '1 hour', FALSE, $3::timestamptz, $3::timestamptz, 'Somewhere')
				RETURNING id`, id, title, start)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	add("Clinic", "everything", true, people[1].ID, "Haley's oncology check-up", at(0, 8))
	add("Secret", "hidden", false, people[0].ID, "Interview elsewhere", at(0, 7))
	add("Work", "everything", false, people[0].ID, "Stand-up", at(0, 9))
	add("Kids", "everything", false, people[2].ID, "Dentist", at(1, 9))
	add("Kids hidden", "hidden", false, people[2].ID, "Secret plan", at(1, 11))

	wall := env.AsDevice(t)
	leave := apitest.Decode[wire.LeaveTimes](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/today/leave-times", nil)).LeaveTimes
	if len(leave) != 2 || leave[0].PersonID != people[1].ID || leave[0].Title != "Appointment" ||
		leave[1].PersonID != people[0].ID || leave[1].Title != "Stand-up" {
		t.Fatalf("leave times: %+v", leave)
	}
	plan := apitest.Decode[wire.TomorrowPlan](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/today/tomorrow", nil))
	if len(plan.Items) != 1 || plan.Items[0].Title != "Dentist" || len(plan.Items[0].PersonIDs) != 1 {
		t.Fatalf("plan: %+v", plan)
	}
}
