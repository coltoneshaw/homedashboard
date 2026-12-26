package movies_test

import (
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The seed maps no Seerr user to a person: a parent does that in Admin, as a
// household would. A seeded request names nobody, a mapping the household
// made is kept, and seeding twice changes nothing.
func TestTheSeedMapsNoSeerrUser(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// household is who the household had already said Seerr user 3 is,
		// "" for nobody.
		household string
		// want is who asked for each film, "" for nobody.
		want     map[int]string
		mappings int
	}{
		{"nobody mapped", "", map[int]string{1008: "", 1006: "", 1010: ""}, 0},
		{"the household mapped heron", "Alex", map[int]string{1008: "", 1006: "", 1010: "Alex"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			env.People(t)
			if tc.household != "" {
				err := store.Exec(t.Context(), env.DB, "map a seerr user",
					`INSERT INTO movie_seerr_people (seerr_user, person_id) VALUES (3, $1)`, env.Person(t, tc.household).ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				seedMovies(t, env)
			}
			for film, who := range tc.want {
				got := readFilm(t, env.AsParent(t), film)
				switch {
				case who == "" && got.AskedBy != nil:
					t.Errorf("film %d asked by %d, want nobody", film, *got.AskedBy)
				case who != "" && (got.AskedBy == nil || *got.AskedBy != env.Person(t, who).ID):
					t.Errorf("film %d asked by %v, want %s", film, got.AskedBy, who)
				}
			}
			n, err := store.QueryOne(t.Context(), env.DB, "count mappings", store.Value[int], `SELECT count(*) FROM movie_seerr_people`)
			if err != nil || n != tc.mappings {
				t.Errorf("%d mappings after seeding twice, want %d: %v", n, tc.mappings, err)
			}
		})
	}
}

// The first real sync clears what a seed wrote: the shelf is Seerr's alone,
// and a Friday pick that named a seeded film goes with it, so that Friday is
// open again.
func TestTheFirstSyncClearsSeededFilms(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	seedMovies(t, env)
	if f := getFriday(t, env.AsParent(t)); !f.IsPicked {
		t.Fatal("the seed picked no film for Friday")
	}
	syncSeerr(t, env)
	n, err := store.QueryOne(t.Context(), env.DB, "count seeded films", store.Value[int],
		`SELECT count(*) FROM movie_films WHERE is_sample`)
	if err != nil || n != 0 {
		t.Errorf("%d seeded films after a real sync, want 0: %v", n, err)
	}
	if got := shelfIDs(readShelf(t, env.AsParent(t), "&limit=40")); !slices.Equal(got, standShelf) {
		t.Errorf("shelf %v, want %v", got, standShelf)
	}
	if f := getFriday(t, env.AsParent(t)); f.IsPicked {
		t.Errorf("Friday still picked after the seeded film went: %+v", f)
	}
}

func seedMovies(t *testing.T, env *apitest.Env) {
	t.Helper()
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := new(movies.Service).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
}
