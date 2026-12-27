package seed_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestOutputReadersOverTheSeed asks who may read an output of a seeded
// household, and holds each answer equal to what GET /outputs/read answers
// when asked as each person and as the wall.
func TestOutputReadersOverTheSeed(t *testing.T) {
	t.Parallel()
	share := func(ref string) wire.OutputAsk {
		return wire.OutputAsk{Key: "money.share", Picked: wire.GoalPicked{"category": {ref}}}
	}
	cases := []struct {
		name string
		ask  func(wren int64) wire.OutputAsk
		// hidden is a thing a parent hides first.
		hidden string
		// who says, by name, the kids who must be listed; parents are
		// always listed unless noParents.
		kids []string
		wall bool
		// check the named expectation only when set.
		exact bool
	}{
		{"a share given to Fi", func(int64) wire.OutputAsk { return share("s-pocket") }, "", []string{"Fi"}, false, true},
		{"a share for everyone", func(int64) wire.OutputAsk { return share("s-emergency") }, "", []string{"Fi", "Wren"}, true, true},
		{"money in and out is parents only", func(int64) wire.OutputAsk { return wire.OutputAsk{Key: "money.flow"} }, "", nil, false, true},
		{"jobs done by Wren", func(w int64) wire.OutputAsk {
			return wire.OutputAsk{Key: "chores.jobs_done", PersonID: w, Window: "week"}
		}, "", nil, false, false},
		{"a thing a parent hid", func(int64) wire.OutputAsk { return share("s-emergency") }, "money.category.s-emergency", nil, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			env.Seeded(t)
			parent := env.AsParent(t)
			wall := env.AsDevice(t)
			if tc.hidden != "" {
				in := wire.VisibilityInput{Audience: "parents"}
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+tc.hidden, in), http.StatusOK)
			}
			people, err := env.DB.PeopleList(t.Context(), true)
			if err != nil {
				t.Fatal(err)
			}
			ask := tc.ask(env.Person(t, "Wren").ID)
			ask1, err := json.Marshal(ask)
			if err != nil {
				t.Fatal(err)
			}
			got := apitest.Decode[wire.OutputReaders](t, apitest.Do(t, parent, http.MethodGet,
				"/api/v1/outputs/readers?"+url.Values{"ask": {string(ask1)}}.Encode(), nil))

			mayRead := func(c *apitest.Client) bool {
				b, err := json.Marshal([]wire.OutputAsk{ask})
				if err != nil {
					t.Fatal(err)
				}
				r := apitest.Decode[wire.OutputReadList](t, apitest.Do(t, c, http.MethodGet,
					"/api/v1/outputs/read?"+url.Values{"ask": {string(b)}}.Encode(), nil))
				return len(r.Answers) == 1 && r.Answers[0].Standing != "unavailable"
			}
			want := []int64{}
			for _, p := range people {
				c := parent
				if p.Role != "parent" {
					c = env.AsPerson(t, p.ID)
				}
				if mayRead(c) {
					want = append(want, p.ID)
				}
			}
			if !slices.Equal(got.PersonIDs, want) {
				t.Errorf("people %v, the read allows %v", got.PersonIDs, want)
			}
			if w := mayRead(wall); got.Wall != w {
				t.Errorf("wall %v, the read allows %v", got.Wall, w)
			}
			if !tc.exact {
				if len(got.PersonIDs) == 0 {
					t.Errorf("nobody may read it, parents at least should")
				}
				return
			}
			wantIDs := []int64{}
			for _, p := range people {
				if p.Role == "parent" || slices.Contains(tc.kids, p.Name) {
					wantIDs = append(wantIDs, p.ID)
				}
			}
			if !slices.Equal(got.PersonIDs, wantIDs) || got.Wall != tc.wall {
				t.Errorf("answered %+v, want people %v wall %v", got, wantIDs, tc.wall)
			}
		})
	}
}

// TestOutputReadersRefusals holds who may ask and what is refused.
func TestOutputReadersRefusals(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	parent := env.AsParent(t)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	wall := env.AsDevice(t)
	ask := func(s string) string { return "/api/v1/outputs/readers?" + url.Values{"ask": {s}}.Encode() }
	cases := []struct {
		name   string
		client *apitest.Client
		path   string
		status int
	}{
		{"a kid", kid, ask(`{"key":"money.flow"}`), http.StatusForbidden},
		{"the wall", wall, ask(`{"key":"money.flow"}`), http.StatusForbidden},
		{"an unknown field", parent, ask(`{"key":"money.flow","x":1}`), http.StatusUnprocessableEntity},
		{"an array", parent, ask(`[{"key":"money.flow"}]`), http.StatusUnprocessableEntity},
		{"two asks", parent, ask(`{"key":"money.flow"}{"key":"money.flow"}`), http.StatusUnprocessableEntity},
		{"too long", parent, ask(`{"key":"money.flow","picked":{"a":["` + string(make([]byte, 17000)) + `"]}}`), http.StatusUnprocessableEntity},
		{"an unknown key", parent, ask(`{"key":"nothing.here"}`), http.StatusConflict},
		{"a person gone", parent, ask(`{"key":"chores.jobs_done","personId":999999,"window":"week"}`), http.StatusConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, tc.client, http.MethodGet, tc.path, nil), tc.status)
		})
	}
}
