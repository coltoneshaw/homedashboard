package rewards_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// readers are who may read the shop, and so who is told the last choice.
func readers(t *testing.T, env *apitest.Env, wren int64) map[string]*apitest.Client {
	t.Helper()
	locked := env.AsDevice(t)
	pin, _, err := env.Auth.OpenPinSession(t.Context(), locked.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by := locked.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, pin)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return map[string]*apitest.Client{
		"a parent signed in": env.AsParent(t),
		"Fi":                 env.AsPerson(t, env.Person(t, "Fi").ID),
		"Wren, a sibling":    env.AsPerson(t, wren),
		"the bare wall":      env.AsDevice(t),
		"a locked wall":      locked,
		"a read token":       env.AsService(t, "read"),
		"a write token":      env.AsService(t, "write"),
	}
}

func logTitles(t *testing.T, c *apitest.Client, personID int64) (int, []string) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", personID), nil)
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}
	var out []string
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		out = append(out, e.Title)
	}
	return http.StatusOK, out
}

// A reader who is told who bought what in GET /rewards reads the same line in
// that person's log: a buy, a spin and a refund are the family's to see.
func TestTheLogLineIsSeenByWhoSeesTheLastChoice(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi, wren := env.Person(t, "Fi"), env.Person(t, "Wren")
	fund(t, parent, 60)
	movie := addReward(t, parent, "Movie night", 10, false)
	addReward(t, parent, "Wheel prize", 10, true)
	kid := env.AsPerson(t, fi.ID)
	bought := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(movie.ID)+"/buy", wire.RewardChoice{})).Redemption
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards/redemptions/"+itoa(bought.ID)+"/refund", nil), http.StatusOK)

	for name, c := range readers(t, env, wren.ID) {
		t.Run(name, func(t *testing.T) {
			shop := apitest.Do(t, c, http.MethodGet, "/api/v1/rewards", nil)
			status, titles := logTitles(t, c, fi.ID)
			if shop.StatusCode != http.StatusOK || status != http.StatusOK {
				t.Fatalf("shop %d, log %d, want both 200", shop.StatusCode, status)
			}
			if apitest.Decode[wire.RewardShop](t, shop).LastRedemption == nil {
				t.Fatal("the shop does not send the last choice")
			}
			for _, want := range []string{"Got: Movie night", "Spun the wheel and won Wheel prize", "Given back: Movie night"} {
				if !slices.ContainsFunc(titles, func(s string) bool { return strings.HasPrefix(s, want) }) {
					t.Errorf("%s reads %q in Fi's log, want a line starting %q", name, titles, want)
				}
			}
		})
	}
}

// A person who has been switched off is named nowhere a family screen reads:
// not as who got a reward, who won the wheel, who chose last, or who lit a
// star. The stars themselves do not move.
func TestAFormerPersonIsNotNamedOnFamilyReads(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	movie := addReward(t, parent, "Movie night", 10, true)
	kid := env.AsPerson(t, fi.ID)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(movie.ID)+"/buy", wire.RewardChoice{}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/spin", wire.RewardChoice{}), http.StatusOK)
	err := env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := env.DB.StarsApplyTx(t.Context(), tx, store.StarEntry{Kind: "earn", Amount: 3, PersonID: &fi.ID, Source: "chore", SourceRef: "x"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	before := balance(t, parent)

	err = env.DB.InTx(t.Context(), func(tx store.Tx) error {
		_, err := env.DB.PersonUpdateTx(t.Context(), tx, fi.ID, store.PersonParams{
			Name: fi.Name, Initial: fi.Initial, Color: fi.Color, Role: fi.Role, SortOrder: fi.SortOrder, Active: false,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]*apitest.Client{"a parent": parent, "the wall": env.AsDevice(t)} {
		shop := apitest.Decode[wire.RewardShop](t, apitest.Do(t, c, http.MethodGet, "/api/v1/rewards", nil))
		if shop.LastRedemption == nil || shop.LastRedemption.PersonID != nil || shop.LastRedemption.DoneByID != nil {
			t.Errorf("%s: lastRedemption %+v names a former person", name, shop.LastRedemption)
		}
		if shop.SpinLastGot != nil && shop.SpinLastGot.PersonID != nil {
			t.Errorf("%s: spinLastGot names a former person", name)
		}
		for _, r := range shop.Rewards {
			if r.LastGot != nil && r.LastGot.PersonID != nil {
				t.Errorf("%s: %q lastGot names a former person", name, r.Title)
			}
		}
		bank := apitest.Decode[wire.StarBank](t, apitest.Do(t, c, http.MethodGet, "/api/v1/stars", nil))
		for _, l := range bank.Lights {
			if l.PersonID != nil {
				t.Errorf("%s: a light names a former person", name)
			}
		}
		if len(bank.Lights) != min(bank.Balance, 20) || bank.Balance != before {
			t.Errorf("%s: %d lights, balance %d, want balance %d", name, len(bank.Lights), bank.Balance, before)
		}
	}
}
