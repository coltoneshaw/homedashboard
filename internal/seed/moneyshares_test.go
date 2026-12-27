package seed_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestMoneySharesOverTheSeed reads Money's shares as each reader of a
// seeded household: a kid given a category reads its share and never an
// amount, a kid not given it is told nothing, and the wall reads only what
// is for everyone. A tile's old link answers exactly as the same ask sent
// the new way, for every reader.
func TestMoneySharesOverTheSeed(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	parent := env.AsParent(t)
	fi := env.AsPerson(t, env.Person(t, "Fi").ID)
	wren := env.AsPerson(t, env.Person(t, "Wren").ID)
	wall := env.AsDevice(t)

	// read answers one ask, and its body as sent.
	read := func(t *testing.T, c *apitest.Client, ask wire.OutputAsk) (wire.OutputAnswer, string) {
		t.Helper()
		b, err := json.Marshal([]wire.OutputAsk{ask})
		if err != nil {
			t.Fatal(err)
		}
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/outputs/read?"+url.Values{"ask": {string(b)}}.Encode(), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var got wire.OutputReadList
		if err := json.Unmarshal(body, &got); err != nil || len(got.Answers) != 1 {
			t.Fatalf("answered %s (%v)", body, err)
		}
		return got.Answers[0], string(body)
	}
	share := func(ref string) wire.OutputAsk {
		return wire.OutputAsk{Key: "money.share", Picked: wire.GoalPicked{"category": {ref}}}
	}
	cases := []struct {
		name     string
		client   *apitest.Client
		ask      wire.OutputAsk
		standing string
		named    string
	}{
		{"Fi reads her Pocket money share, words and percent only", fi, share("s-pocket"), "ok", "Pocket money budget"},
		{"Fi reads her Summer camp pot", fi, share("s-camp"), "ok", "Summer camp"},
		{"Wren is not given Pocket money", wren, share("s-pocket"), "unavailable", ""},
		{"the wall is not given Pocket money", wall, share("s-pocket"), "unavailable", ""},
		{"the wall reads what is for everyone", wall, share("s-emergency"), "ok", "Emergency fund"},
		{"a parent reads every category", parent, share("s-fun"), "ok", "Fun budget"},
		{"a parent reads a category not in the budget as empty", parent, share("not-in-the-budget"), "empty", ""},
		{"Fi is not told of a category not in the budget", fi, share("not-in-the-budget"), "unavailable", ""},
		{"a parent reads money in and out", parent, wire.OutputAsk{Key: "money.flow"}, "ok", "Money out against money in"},
		{"Fi is not given money in and out", fi, wire.OutputAsk{Key: "money.flow"}, "unavailable", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, body := read(t, tc.client, tc.ask)
			if got.Standing != tc.standing {
				t.Fatalf("standing %q, want %q: %s", got.Standing, tc.standing, body)
			}
			if tc.standing == "unavailable" {
				if got.Reason != "" || got.ValueMilli != nil || got.Name != "" || got.Months != nil {
					t.Errorf("told a reader too much: %s", body)
				}
				return
			}
			if tc.standing == "empty" {
				return
			}
			if got.Name != tc.named || got.Unit == nil || got.Unit.Kind != "percent" || got.ValueMilli == nil ||
				got.Words == "" || got.Status == nil || len(got.Months) == 0 {
				t.Errorf("answered %s", body)
			}
			// No amount: no number but percents, and no figure in any words.
			if got.OfMilli != nil || *got.ValueMilli > 100_000 && got.Name != "Emergency fund" {
				t.Errorf("more than a percent: %s", body)
			}
			for _, words := range []string{got.Name, got.Words, got.Status.Words, got.Detail} {
				if strings.ContainsAny(words, "0123456789$") {
					t.Errorf("a figure in %q", words)
				}
			}
		})
	}

	// Every old link a saved tile holds answers as its new ask, whoever
	// reads it; a malformed one is gone.
	old := []struct {
		link string
		ask  wire.OutputAsk
	}{
		{"money.category.s-pocket", share("s-pocket")},
		{"money.category.s-camp", share("s-camp")},
		{"money.category.s-fun", share("s-fun")},
		{"money.category.not-in-the-budget", share("not-in-the-budget")},
		{"money.flow", wire.OutputAsk{Key: "money.flow"}},
	}
	readers := map[string]*apitest.Client{"parent": parent, "Fi": fi, "Wren": wren, "wall": wall}
	for _, tc := range old {
		for who, c := range readers {
			t.Run(tc.link+" as "+who, func(t *testing.T) {
				t.Parallel()
				gotOld, _ := read(t, c, wire.OutputAsk{Key: tc.link})
				gotNew, _ := read(t, c, tc.ask)
				if gotOld.Key != tc.link {
					t.Errorf("answered for %q, want the link as sent", gotOld.Key)
				}
				gotOld.Key, gotOld.AsOf, gotNew.AsOf = gotNew.Key, nil, nil
				if !reflect.DeepEqual(gotOld, gotNew) {
					t.Errorf("old link %+v, new ask %+v", gotOld, gotNew)
				}
			})
		}
	}
	for _, link := range []string{"money.category.", "money.category.a.b", "money.flows"} {
		t.Run("malformed "+link, func(t *testing.T) {
			t.Parallel()
			got, _ := read(t, parent, wire.OutputAsk{Key: link})
			if got.Standing != "unavailable" || got.Reason != "gone" {
				t.Errorf("answered %+v", got)
			}
		})
	}
	t.Run("an old link sent with a pick is not one", func(t *testing.T) {
		t.Parallel()
		got, _ := read(t, parent, wire.OutputAsk{Key: "money.category.s-fun", Picked: wire.GoalPicked{"category": {"s-fun"}}})
		if got.Standing != "unavailable" || got.Reason != "gone" {
			t.Errorf("answered %+v", got)
		}
	})
	t.Run("goals keep offer keys and no old link", func(t *testing.T) {
		t.Parallel()
		n, err := store.QueryOne(t.Context(), env.DB, "goal sources with an old link", store.Value[int64],
			`SELECT count(*) FROM goal_sources WHERE offer_key LIKE 'money.category.%' OR offer_key = 'money.flow' OR picked::text LIKE '%money.category.%'`)
		if err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%d goal sources hold an old link", n)
		}
	})
}
