package rewards_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A parent signed in who names a person chooses for them at that person's
// page: it is theirs, the parent is who did it, and the one family bank pays.
// Everyone else keeps the rules they had.
func TestAParentChoosesForAKid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// by is who asks; for is who is named ("" for nobody).
		by, named string
		spin      bool
		status    int
		// person and doneBy are who the choice is for and who did it.
		person, doneBy string
	}{
		{"a parent for a kid, a buy", "alex", "fi", false, http.StatusOK, "fi", "alex"},
		{"a parent for a kid, a spin", "alex", "fi", true, http.StatusOK, "fi", "alex"},
		{"a parent naming themselves", "alex", "alex", false, http.StatusOK, "alex", ""},
		{"a parent with no one named, a buy", "alex", "", false, http.StatusOK, "alex", ""},
		{"a parent with no one named, a spin", "alex", "", true, http.StatusOK, "alex", ""},
		{"a kid for themselves", "fi", "fi", false, http.StatusOK, "fi", ""},
		{"a kid with no one named", "fi", "", false, http.StatusOK, "fi", ""},
		{"a kid naming a sibling, a buy", "fi", "wren", false, http.StatusForbidden, "", ""},
		{"a kid naming a sibling, a spin", "fi", "wren", true, http.StatusForbidden, "", ""},
		{"a kid naming a parent", "fi", "alex", false, http.StatusForbidden, "", ""},
		{"the bare wall naming a kid", "wall", "fi", false, http.StatusOK, "fi", ""},
		{"the bare wall naming nobody", "wall", "", false, http.StatusOK, "", ""},
		{"a parent naming nobody there", "alex", "nobody", false, http.StatusUnprocessableEntity, "", ""},
		{"a write token naming a kid", "token", "fi", false, http.StatusForbidden, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			alex, fi, wren := env.Person(t, "Alex"), env.Person(t, "Fi"), env.Person(t, "Wren")
			parent := env.AsParent(t)
			fund(t, parent, 40)
			r := addReward(t, parent, "Ice cream", 25, true)
			ids := map[string]int64{"alex": alex.ID, "fi": fi.ID, "wren": wren.ID, "nobody": 9999}
			clients := map[string]*apitest.Client{
				"alex": parent, "fi": env.AsPerson(t, fi.ID), "wall": env.AsDevice(t), "token": env.AsService(t, "write"),
			}
			body := wire.RewardChoice{}
			if id, ok := ids[tt.named]; ok {
				body.PersonID = ptr(id)
			}
			path := "/api/v1/rewards/" + itoa(r.ID) + "/buy"
			if tt.spin {
				path = "/api/v1/rewards/spin"
			}
			cost := r.Cost
			if tt.spin {
				cost = apitest.Decode[wire.StarRules](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/rules", nil)).SpinCost
			}
			resp := apitest.Do(t, clients[tt.by], http.MethodPost, path, body)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status != http.StatusOK {
				if got := balance(t, parent); got != 40 {
					t.Fatalf("a refused choice took stars: balance %d, want 40", got)
				}
				return
			}
			got := apitest.Decode[wire.RedemptionResult](t, resp)
			same := func(have *int64, want string) bool {
				if want == "" {
					return have == nil
				}
				return have != nil && *have == ids[want]
			}
			if d := got.Redemption; !same(d.PersonID, tt.person) {
				t.Fatalf("for = %v, want %q", d.PersonID, tt.person)
			}
			if d := got.Redemption; !same(d.DoneByID, tt.doneBy) {
				t.Fatalf("done by = %v, want %q", d.DoneByID, tt.doneBy)
			}
			// One family bank: the cost leaves it whoever the choice is for.
			if got.StarBalance != 40-cost || balance(t, parent) != 40-cost {
				t.Fatalf("balance = %d, want %d", got.StarBalance, 40-cost)
			}
			// The ledger line is the person it is for, and names the redemption.
			line := apitest.Decode[wire.StarLedger](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/stars/ledger?limit=1", nil)).Entries[0]
			if line.Amount != -cost || line.Source != "reward" || !same(line.PersonID, tt.person) {
				t.Fatalf("ledger line = %+v, want for %q", line, tt.person)
			}
		})
	}
}

// What a parent bought for a kid is the kid's to take back for five minutes,
// and a parent's at any time; Wren, who it is not for, may not.
func TestUndoingWhatAParentChoseForAKid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		by     string
		wait   time.Duration
		status int
	}{
		{"the kid in time", "fi", time.Minute, http.StatusOK},
		{"the kid too late", "fi", 6 * time.Minute, http.StatusConflict},
		{"the parent who chose, in time", "alex", time.Minute, http.StatusOK},
		{"the parent who chose, much later", "alex", time.Hour, http.StatusOK},
		{"a sibling", "wren", time.Minute, http.StatusConflict},
		{"the bare wall", "wall", time.Minute, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			fi, wren := env.Person(t, "Fi"), env.Person(t, "Wren")
			parent := env.AsParent(t)
			fund(t, parent, 40)
			r := addReward(t, parent, "Ice cream", 25, true)
			made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, parent, http.MethodPost,
				"/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{PersonID: ptr(fi.ID)})).Redemption
			env.Clock.Advance(tt.wait)
			clients := map[string]*apitest.Client{
				"fi": env.AsPerson(t, fi.ID), "wren": env.AsPerson(t, wren.ID), "alex": env.AsParent(t), "wall": env.AsDevice(t),
			}
			// What the reader is told is what the route then does.
			shop := apitest.Decode[wire.RewardShop](t, apitest.Do(t, clients[tt.by], http.MethodGet, "/api/v1/rewards", nil))
			if shop.LastRedemption.CanUndo != (tt.status == http.StatusOK) {
				t.Fatalf("canUndo = %v, want %v", shop.LastRedemption.CanUndo, tt.status == http.StatusOK)
			}
			apitest.WantStatus(t, apitest.Do(t, clients[tt.by], http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(made.ID), nil), tt.status)
			want := 15
			if tt.status == http.StatusOK {
				want = 40
			}
			if got := balance(t, parent); got != want {
				t.Fatalf("balance = %d, want %d", got, want)
			}
		})
	}
}
