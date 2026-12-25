package movies_test

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A seeded request is asked by a family member, so a tile shows a face and a
// name and never the outside system's user name: the sample Seerr users are
// mapped to the sample kids, as a parent would in Admin. Seeding twice changes
// nothing, and a mapping the household made is kept.
func TestSeededRequestsAreAskedByPeople(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// household is who the household had already said Seerr user 3 is,
		// "" for nobody.
		household string
		want      map[int]string
	}{
		{"nobody mapped", "", map[int]string{1008: "Fi", 1006: "Fi", 1010: "Wren"}},
		{"the household mapped heron", "Alex", map[int]string{1008: "Fi", 1006: "Fi", 1010: "Alex"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			env.People(t)
			today := dates.Of(apitest.Now.In(time.UTC))
			senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
			if tc.household != "" {
				err := store.Exec(t.Context(), env.DB, "map a seerr user",
					`INSERT INTO movie_seerr_people (seerr_user, person_id) VALUES (3, $1)`, env.Person(t, tc.household).ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				if err := new(movies.Service).Seed(t.Context(), senv); err != nil {
					t.Fatal(err)
				}
			}
			for film, who := range tc.want {
				got := readFilm(t, env.AsParent(t), film)
				if got.AskedBy == nil || *got.AskedBy != env.Person(t, who).ID {
					t.Errorf("film %d asked by %v, want %s", film, got.AskedBy, who)
				}
			}
			n, err := store.QueryOne(t.Context(), env.DB, "count mappings", store.Value[int], `SELECT count(*) FROM movie_seerr_people`)
			if err != nil || n != 2 {
				t.Errorf("%d mappings after seeding twice, want 2: %v", n, err)
			}
		})
	}
}
