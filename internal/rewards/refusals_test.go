package rewards_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A spin that names nobody there, or comes from a write token, is refused
// before it takes a star.
func TestSpinningRefuses(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		as       func(env *apitest.Env, t *testing.T) *apitest.Client
		person   *int64
		status   int
		sentence string
	}{
		{"naming nobody there", func(env *apitest.Env, t *testing.T) *apitest.Client { return env.AsParent(t) }, ptr(9999), http.StatusUnprocessableEntity, "That person is not here any more."},
		{"a write token", func(env *apitest.Env, t *testing.T) *apitest.Client { return env.AsService(t, "write") }, nil, http.StatusForbidden, "You cannot see or change this."},
		{"nobody signed in", func(env *apitest.Env, _ *testing.T) *apitest.Client { return env.Anonymous() }, nil, http.StatusUnauthorized, "This screen is not set up."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			parent := env.AsParent(t)
			fund(t, parent, 40)
			addReward(t, parent, "Ice cream", 25, true)
			resp := apitest.Do(t, tc.as(env, t), http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{PersonID: tc.person})
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.sentence {
				t.Errorf("said %q, want %q", got, tc.sentence)
			}
			if got := balance(t, parent); got != 40 {
				t.Errorf("a refused spin took stars: balance %d, want 40", got)
			}
		})
	}
}
