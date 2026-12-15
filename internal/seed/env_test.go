package seed

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func TestEnvHelpers(t *testing.T) {
	t.Parallel()
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	env := &Env{
		Loc: loc, Today: dates.MustParse("2026-12-16"), W: dates.MustParse("2026-12-14"),
		people: map[string]int64{"Colton": 1, "Haley": 2},
	}

	if env.P("Haley") != 2 {
		t.Fatalf("P(Haley) = %d", env.P("Haley"))
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("P of a name the family does not have should panic")
			}
		}()
		env.P("Nobody")
	}()

	for offset, want := range map[int]string{0: "2026-12-14", 5: "2026-12-19", -7: "2026-12-07", -14: "2026-11-30", 18: "2027-01-01"} {
		if got := env.Day(offset).String(); got != want {
			t.Errorf("Day(%d) = %s, want %s", offset, got, want)
		}
	}

	// A local time: 07:40 on W in Chicago is 13:40 UTC in winter.
	got := env.At(env.W, 7, 40)
	if want := time.Date(2026, time.December, 14, 13, 40, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("At(W, 7, 40) = %v, want %v", got, want)
	}
	// And 12:40 UTC in summer.
	got = env.At(dates.MustParse("2026-07-06"), 7, 40)
	if want := time.Date(2026, time.July, 6, 12, 40, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("a summer At = %v, want %v", got, want)
	}
}
