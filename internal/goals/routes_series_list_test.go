package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// seriesWorld is the seed with a private goal, a parents' container and one
// for everyone, as the phase 3 test sets them, and every series the seed has.
type seriesWorld struct {
	*world
	series  []int64 // every series id, live, closed and archived
	piano   wire.Goal
	stretch wire.Goal
	readers []reader
}

func newSeriesWorld(t *testing.T) *seriesWorld {
	t.Helper()
	w := seededWorld(t)
	seeded, places := w.seededGoals(t), w.seededContainers(t)
	piano, stretch := seeded["Practice piano"], seeded["Stretch three times a week"]
	w.putRule(t, goals.GoalThing(piano.SeriesID), wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.fi.ID}})
	w.putRule(t, goals.ContainerThing(places["Getting outside"].ID), wire.VisibilityInput{Audience: "parents"})

	ids := map[int64]bool{}
	for _, state := range []string{"", "?state=closed", "?state=archived"} {
		for _, g := range read[wire.GoalList](t, w.parent(t), "/api/v1/goals"+state).Goals {
			ids[g.SeriesID] = true
		}
	}
	series := make([]int64, 0, len(ids))
	for id := range ids {
		series = append(series, id)
	}
	slices.Sort(series)
	return &seriesWorld{
		world: w, series: series, piano: piano, stretch: stretch,
		readers: []reader{
			{"a parent", w.parent(t)},
			{"Fi", w.env.AsPerson(t, w.fi.ID)},
			{"Wren", w.env.AsPerson(t, w.wren.ID)},
			{"the wall", w.wall(t)},
			{"a read token", w.env.AsService(t, "read")},
			{"an admin token", w.env.AsService(t, "admin")},
		},
	}
}

// idsQuery is ?ids=1,2,3 for the series given.
func idsQuery(ids ...int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return "/api/v1/goal-series?ids=" + strings.Join(parts, ",")
}

func TestTheSeriesListIsTheSingleReadForEachSeries(t *testing.T) {
	t.Parallel()
	w := newSeriesWorld(t)
	if len(w.series) < 10 {
		t.Fatalf("the seed has %d series; this test wants a real spread", len(w.series))
	}
	for _, r := range w.readers {
		for _, span := range []string{"", "period", "year", "all"} {
			t.Run(r.name+" span "+span, func(t *testing.T) {
				suffix := ""
				if span != "" {
					suffix = "&span=" + span
				}
				asked := append([]int64{99999999}, w.series...)
				slices.Reverse(asked)
				got := read[wire.GoalSeriesList](t, r.client, idsQuery(asked...)+suffix)

				var want []wire.GoalDetail
				for _, id := range asked {
					q := ""
					if span != "" {
						q = "?" + suffix[1:]
					}
					status, body := get(t, r.client, fmt.Sprintf("/api/v1/goal-series/%d%s", id, q))
					if status == http.StatusNotFound {
						continue
					}
					if status != http.StatusOK {
						t.Fatalf("series %d answers %d", id, status)
					}
					var d wire.GoalDetail
					if err := json.Unmarshal([]byte(body), &d); err != nil {
						t.Fatal(err)
					}
					want = append(want, d)
				}
				if len(want) == 0 {
					t.Fatal("the reader sees no series at all")
				}
				gotJSON, _ := json.Marshal(got.Goals)
				wantJSON, _ := json.Marshal(want)
				if string(gotJSON) != string(wantJSON) {
					t.Errorf("the list differs from the single reads:\n%s\nwant\n%s", gotJSON, wantJSON)
				}
			})
		}
	}
}

func TestTheSeriesListLeavesOutWhatTheReaderMayNotSee(t *testing.T) {
	t.Parallel()
	w := newSeriesWorld(t)
	for _, tc := range []struct {
		reader       string
		seesPiano    bool
		seesStretch  bool
		wantMoreBit  bool
		readerClient func() *apitest.Client
	}{
		{"a parent", true, true, false, func() *apitest.Client { return w.parent(t) }},
		{"Fi", true, false, true, func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }},
		{"Wren", false, false, true, func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }},
		{"the wall", false, false, true, func() *apitest.Client { return w.wall(t) }},
	} {
		t.Run(tc.reader, func(t *testing.T) {
			c := tc.readerClient()
			cases := []struct {
				name string
				ids  []int64
				want []int64
			}{
				{"private and hidden", []int64{w.piano.SeriesID, w.stretch.SeriesID}, nil},
				{"unknown only", []int64{99999998, 99999999}, nil},
				{"a mix keeps the order asked", []int64{99999999, w.stretch.SeriesID, w.piano.SeriesID, w.series[0]}, nil},
			}
			for _, k := range cases {
				got := read[wire.GoalSeriesList](t, c, idsQuery(k.ids...))
				var seen []int64
				for _, g := range got.Goals {
					seen = append(seen, g.SeriesID)
				}
				for _, id := range seen {
					switch {
					case id == w.piano.SeriesID && !tc.seesPiano, id == w.stretch.SeriesID && !tc.seesStretch:
						t.Errorf("%s: sent series %d the reader may not see", k.name, id)
					}
				}
				// What was asked, in order, filtered to what is seen.
				var order []int64
				for _, id := range k.ids {
					if slices.Contains(seen, id) {
						order = append(order, id)
					}
				}
				if !slices.Equal(seen, order) {
					t.Errorf("%s: answered %v, want the order asked: %v", k.name, seen, order)
				}
				if got.IsMoreForParents != tc.wantMoreBit {
					t.Errorf("%s: isMoreForParents is %v, want %v", k.name, got.IsMoreForParents, tc.wantMoreBit)
				}
			}
			// A hidden id and an unknown one answer alike, byte for byte.
			_, hidden := get(t, c, idsQuery(w.stretch.SeriesID))
			_, unknown := get(t, c, idsQuery(99999999))
			if !tc.seesStretch && hidden != unknown {
				t.Errorf("a hidden series answers %s, an unknown one %s", hidden, unknown)
			}
		})
	}
}

func TestTheSeriesListTakesOneToFiftyDistinctPositiveIds(t *testing.T) {
	t.Parallel()
	w := newSeriesWorld(t)
	many := func(n int) []int64 {
		out := make([]int64, n)
		for i := range out {
			out[i] = int64(1000 + i)
		}
		return out
	}
	for _, tc := range []struct {
		name   string
		path   string
		status int
	}{
		{"one", idsQuery(w.series[0]), http.StatusOK},
		{"fifty", idsQuery(many(50)...), http.StatusOK},
		{"fifty-one", idsQuery(many(51)...), http.StatusUnprocessableEntity},
		{"none", "/api/v1/goal-series", http.StatusUnprocessableEntity},
		{"an empty list", "/api/v1/goal-series?ids=", http.StatusUnprocessableEntity},
		{"a duplicate", idsQuery(w.series[0], w.series[1], w.series[0]), http.StatusUnprocessableEntity},
		{"zero", idsQuery(w.series[0], 0), http.StatusUnprocessableEntity},
		{"negative", idsQuery(-3), http.StatusUnprocessableEntity},
		{"not a number", "/api/v1/goal-series?ids=1,two", http.StatusUnprocessableEntity},
		{"a bad span", idsQuery(w.series[0]) + "&span=decade", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if status, body := get(t, w.parent(t), tc.path); status != tc.status {
				t.Errorf("%s answers %d (%s), want %d", url.QueryEscape(tc.path), status, body, tc.status)
			}
		})
	}
}

func TestTheSeriesListIsRefusedToTheUnenrolled(t *testing.T) {
	t.Parallel()
	w := newSeriesWorld(t)
	status, _ := get(t, w.env.Anonymous(), idsQuery(w.series[0]))
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		t.Errorf("an unenrolled client gets %d", status)
	}
}

func TestTheSeriesListCostsTheSameStatementsForTwoIdsAsForAll(t *testing.T) {
	t.Parallel()
	w := newSeriesWorld(t)
	parent := w.parent(t)
	// Series that repeat another, so span=all has earlier goals to read.
	var repeats []int64
	for _, id := range w.series {
		if d := read[wire.GoalSeriesList](t, parent, idsQuery(id)).Goals; len(d) == 1 && d[0].Before != nil {
			repeats = append(repeats, id)
		}
	}
	if len(repeats) == 0 {
		t.Fatal("the seed holds no series with a repeat; span=all would not be held")
	}
	few := []int64{w.series[0], repeats[0]}
	if len(w.series) < 18 {
		t.Fatalf("the seed has %d series, want at least 18", len(w.series))
	}
	spent := func(path string) int64 {
		read[json.RawMessage](t, parent, path) // warm anything the first call opens
		before := w.db.Statements()
		read[json.RawMessage](t, parent, path)
		return w.db.Statements() - before
	}
	for _, span := range []string{"", "&span=period", "&span=year", "&span=all"} {
		two, all := spent(idsQuery(few...)+span), spent(idsQuery(w.series...)+span)
		if two != all {
			t.Errorf("span %q: 2 ids cost %d statements, %d ids cost %d", span, two, len(w.series), all)
		}
	}
}
