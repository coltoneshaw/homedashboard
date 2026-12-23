package movies_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
)

// A connected Seerr that a sync read through and that gave no film says so,
// once asking is set up. A check alone never does, a Seerr with films never
// does, and the asking sentence wins when both apply.
func TestTheHintForASeerrThatShowsNoFilms(t *testing.T) {
	t.Parallel()
	const (
		asked  = "Asking is not set up. Pick who files asks."
		nofilm = "Connected. Seerr shows this key no films."
	)
	empty := func(s *stand) {
		s.listEdit = editRows(func(map[string]any) bool { return false })
		s.mirrorEdit = func(_ string, m map[string]any) { m["results"] = []any{} }
	}
	cases := []struct {
		name   string
		films  bool
		synced bool
		asking bool
		want   string
	}{
		{"checked only, asking set up", false, false, true, ""},
		{"synced with films, asking set up", true, true, true, ""},
		{"synced with no film, asking set up", false, true, true, nofilm},
		{"synced with no film, asking not set up", false, true, false, asked},
		{"checked only, asking not set up", false, false, false, asked},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			if !tc.films {
				seer.set(empty)
			}
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			if tc.asking {
				pick(t, env, seer.URL, grownUpsUser, "")
			}
			if tc.synced {
				syncSeerr(t, env)
			} else {
				check(t, env, http.StatusOK)
			}
			if st := seerrState(t, env); st.State != "connected" || st.SetupHint != tc.want {
				t.Fatalf("state %q hint %q, want %q", st.State, st.SetupHint, tc.want)
			}
		})
	}
}
