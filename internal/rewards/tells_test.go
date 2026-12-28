package rewards_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// GET /rewards carries the balance under the chores root and GET /stars under
// stars, so every route that moves stars must tell both.
func TestEveryRouteThatMovesStarsTellsEveryBalanceRoot(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	kid := env.AsPerson(t, fi.ID)
	fund(t, parent, 100)
	prize := addReward(t, parent, "Movie", 10, true)
	bought := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost,
		"/api/v1/rewards/"+itoa(prize.ID)+"/buy", wire.RewardChoice{})).Redemption
	job := apitest.Decode[wire.ChoreJob](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/chores/jobs",
		wire.ChoreJobInput{Title: "Dishes", Repeat: &wire.Repeat{Every: "day", Interval: 1}, DayPart: "anytime", PersonID: &fi.ID, Stars: 1}))
	published := env.Published(t)

	tests := []struct {
		name   string
		client *apitest.Client
		method string
		path   string
		body   any
	}{
		{"adjust", parent, http.MethodPost, "/api/v1/stars/adjust", wire.StarAdjust{Amount: 5, Note: "x"}},
		{"change the rules", parent, http.MethodPut, "/api/v1/stars/rules", wire.StarRules{StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 3, SpinCost: 20}},
		{"buy", kid, http.MethodPost, "/api/v1/rewards/" + itoa(prize.ID) + "/buy", wire.RewardChoice{}},
		{"spin", kid, http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{}},
		{"refund", parent, http.MethodPost, "/api/v1/rewards/redemptions/" + itoa(bought.ID) + "/refund", nil},
		{"tick", kid, http.MethodPut, "/api/v1/chores/jobs/" + itoa(job.ID) + "/done", nil},
		{"un-tick", kid, http.MethodDelete, "/api/v1/chores/jobs/" + itoa(job.ID) + "/done", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			published()
			resp := apitest.Do(t, tt.client, tt.method, tt.path, tt.body)
			if resp.StatusCode >= 300 {
				t.Fatalf("status = %d", resp.StatusCode)
			}
			events := published()
			for _, root := range []string{"chores", "stars"} {
				if !slices.ContainsFunc(events, func(e string) bool {
					_, topics, _ := strings.Cut(e, ": ")
					return slices.Contains(strings.Split(topics, ","), root)
				}) {
					t.Fatalf("events %v do not tell %q", events, root)
				}
			}
		})
	}
}
