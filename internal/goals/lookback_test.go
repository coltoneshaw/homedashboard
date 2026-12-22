package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const lookbackPath = "/api/v1/goal-lookback"

// lineOf is the line of a goal under a title, or fails.
func lineOf(t *testing.T, lb wire.GoalLookback, title string) wire.GoalLookbackLine {
	t.Helper()
	for _, l := range lb.Lines {
		if l.Goal.Title == title {
			return l
		}
	}
	t.Fatalf("no line for %q in %d lines", title, len(lb.Lines))
	return wire.GoalLookbackLine{}
}

// sentences is every sentence the server wrote in a look-back's lines.
func sentences(lb wire.GoalLookback) []string {
	var out []string
	for _, l := range lb.Lines {
		out = append(out, l.Since, l.RunsTo, l.KeptIn)
		for _, tr := range l.Tracks {
			out = append(out, tr.Standing, tr.Inside)
		}
	}
	return out
}

func TestLookBackSaysWhatHappenedInsideTheRange(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2028, 1, 15))
	g := goals.ACount(t, w.db, titled("A thousand books"), goals.StartingOn(dates.New(2026, 3, 1)),
		goals.With(func(r *goals.GoalRow) { r.Frame, r.DueOn = "by_date", dates.New(2028, 6, 30) }), goals.Target(*goals.Whole(1000)))
	track := g.Tracks[0]
	goals.Logged(t, w.db, track, dates.New(2026, 6, 10), *goals.Whole(102))
	goals.Logged(t, w.db, track, dates.New(2027, 5, 10), *goals.Whole(310))

	for _, tc := range []struct {
		name, query, since, runsTo, inside, standing string
	}{
		{"2027", "from=2027-01-01&to=2027-12-31", "Since March 2026", "Runs to June 2028", "412 books of 1,000 so far, 310 of them in 2027", "412 books of 1,000"},
		{"2026", "from=2026-01-01&to=2026-12-31", "", "Runs to June 2028", "102 books of 1,000 so far, 102 of them in 2026", "102 books of 1,000"},
		{"both", "from=2026-01-01&to=2027-12-31", "", "Runs to June 2028", "412 books of 1,000 so far, 412 of them in 1 Jan 2026 to 31 Dec 2027", "412 books of 1,000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lb := read[wire.GoalLookback](t, w.wall(t), lookbackPath+"?"+tc.query)
			if len(lb.Lines) != 1 {
				t.Fatalf("%d lines, want 1", len(lb.Lines))
			}
			l := lb.Lines[0]
			if l.Since != tc.since || l.RunsTo != tc.runsTo || l.Result != "going" {
				t.Errorf("since %q, runs to %q, result %q; want %q, %q, going", l.Since, l.RunsTo, l.Result, tc.since, tc.runsTo)
			}
			if got := l.Tracks[0]; got.Inside != tc.inside || !strings.Contains(got.Standing, strings.Split(tc.standing, " ")[0]) {
				t.Errorf("inside %q, standing %q; want %q, %q", got.Inside, got.Standing, tc.inside, tc.standing)
			}
		})
	}
}

func TestLookBackCountsHitsAndNeverMisses(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 4, 5))
	h := goals.AHabit(t, w.db, goals.Target(*goals.Whole(1)))
	for week := range 9 {
		goals.Logged(t, w.db, h.Tracks[0], goals.FixtureDay.AddDays(7*week+1), *goals.Whole(1))
	}
	lb := read[wire.GoalLookback](t, w.wall(t), lookbackPath+"?from=2027-01-04&to=2027-03-28")
	got := lineOf(t, lb, "Get outside").Tracks[0].Inside
	if got != "Hit 9 of 12 weeks · best run 9 weeks" {
		t.Errorf("inside reads %q", got)
	}
	for _, s := range sentences(lb) {
		for _, bad := range []string{"missed", "failed", "behind"} {
			if strings.Contains(strings.ToLower(s), bad) {
				t.Errorf("%q says %q", s, bad)
			}
		}
	}
	for _, c := range lb.Containers {
		if strings.Contains(c.Rollup.Label, "behind") {
			t.Errorf("a roll-up reads %q", c.Rollup.Label)
		}
	}
}

func TestLookBackListsAPutAwayContainerAsItStood(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 6, 1))
	live := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	away := goals.AContainer(t, w.db, goals.Named("Summer 2026"), goals.PutAwayOn(dates.New(2027, 3, 1)))
	goals.ACount(t, w.db, titled("Camp nights"), goals.PlacedIn(away), goals.StartingOn(dates.New(2027, 1, 1)),
		goals.ClosedOn(dates.New(2027, 3, 1), "dropped"))
	kept := goals.ACount(t, w.db, titled("Walk loops"), goals.PlacedIn(live), goals.StartingOn(dates.New(2027, 1, 1)))
	moved := dates.New(2027, 3, 1)
	if _, err := goals.CreateRevision(t.Context(), w.db, goals.RevisionRow{
		GoalID: kept.Goal.ID, Field: "container_id", OldContainerID: &away.ID, NewContainerID: &live.ID,
		EffectiveOn: moved, Reason: "Kept going when Summer 2026 was put away",
	}, w.db.Now()); err != nil {
		t.Fatal(err)
	}
	goals.Logged(t, w.db, kept.Tracks[0], dates.New(2027, 2, 1), *goals.Whole(2))
	goals.Logged(t, w.db, kept.Tracks[0], dates.New(2027, 4, 1), *goals.Whole(3))

	lb := read[wire.GoalLookback](t, w.wall(t), lookbackPath+"?from=2027-01-01&to=2027-05-31")
	if len(lb.Containers) != 2 || lb.Containers[0].Name != "Outdoors" || lb.Containers[1].Name != "Summer 2026" ||
		lb.Containers[1].PutAwayOn == nil || *lb.Containers[1].PutAwayOn != "2027-03-01" {
		t.Fatalf("containers are %+v", lb.Containers)
	}
	var walks []wire.GoalLookbackLine
	for _, l := range lb.Lines {
		if l.Goal.Title == "Walk loops" {
			walks = append(walks, l)
		}
	}
	if len(walks) != 2 {
		t.Fatalf("the kept goal has %d lines, want 2", len(walks))
	}
	now, old := walks[0], walks[1] // listed by container: the live one first
	if old.ContainerID == nil || *old.ContainerID != away.ID || old.KeptIn != "Still going in Outdoors" ||
		old.Tracks[0].Standing != "2 of 12 books" {
		t.Errorf("the old line: container %v, keptIn %q, standing %q", old.ContainerID, old.KeptIn, old.Tracks[0].Standing)
	}
	if now.ContainerID == nil || *now.ContainerID != live.ID || now.KeptIn != "" || now.Tracks[0].Standing != "5 of 12 books" {
		t.Errorf("the new line: container %v, keptIn %q, standing %q", now.ContainerID, now.KeptIn, now.Tracks[0].Standing)
	}
	if camp := lineOf(t, lb, "Camp nights"); camp.Result != "dropped" || !strings.HasPrefix(camp.Tracks[0].Inside, "Ended in March") {
		t.Errorf("the closed goal reads %q (%s)", camp.Tracks[0].Inside, camp.Result)
	}
}

func TestLookBackIsTheSameReadLater(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 6, 1))
	c := goals.ACount(t, w.db, goals.StartingOn(dates.New(2027, 1, 1)), goals.ClosedOn(dates.New(2027, 4, 1), "reached"))
	goals.Logged(t, w.db, c.Tracks[0], dates.New(2027, 2, 1), *goals.Whole(4))
	path := lookbackPath + "?from=2027-01-01&to=2027-05-31"
	before := read[wire.GoalLookback](t, w.wall(t), path)
	w.env.Clock.Advance(31 * 24 * time.Hour)
	after := read[wire.GoalLookback](t, w.wall(t), path)
	a, _ := json.Marshal([]any{before.Containers, before.Lines})
	b, _ := json.Marshal([]any{after.Containers, after.Lines})
	if string(a) != string(b) {
		t.Errorf("the same range reads differently a month later:\n%s\n%s", a, b)
	}
}

func TestLookBackHasNoDayLimit(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2029, 6, 1))
	read[wire.GoalLookback](t, w.wall(t), lookbackPath+"?from=2026-01-01&to=2029-01-01")
}

func TestLookBackShowsOnlyWhatTheReaderMaySee(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 6, 1))
	open := goals.AContainer(t, w.db, goals.Named("Open"))
	hidden := goals.AContainer(t, w.db, goals.Named("Grown-up money"))
	alone := goals.ACount(t, w.db, titled("Finn's books"), goals.PlacedIn(open))
	goals.ACount(t, w.db, titled("Everyone's books"), goals.PlacedIn(open))
	inHidden := goals.ACount(t, w.db, titled("Saved in secret"), goals.PlacedIn(hidden))
	w.putRule(t, goals.GoalThing(alone.Goal.ID), wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.finn.ID}})
	w.putRule(t, goals.ContainerThing(hidden.ID), wire.VisibilityInput{Audience: "parents"})
	w.putRule(t, goals.GoalThing(inHidden.Goal.ID), wire.VisibilityInput{Audience: "everyone"})

	path := lookbackPath + "?from=2027-01-01&to=2027-05-31"
	for _, tc := range []struct {
		name      string
		titles    []string
		hiddenBox bool
		more      bool
	}{
		{"Alex", []string{"Everyone's books", "Finn's books", "Saved in secret"}, true, false},
		{"Finn", []string{"Everyone's books", "Finn's books", "Saved in secret"}, false, true},
		{"Wren", []string{"Everyone's books", "Saved in secret"}, false, true},
		{"the wall", []string{"Everyone's books", "Saved in secret"}, false, true},
		{"a read token", []string{"Everyone's books", "Saved in secret"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := w.wall(t)
			switch tc.name {
			case "Alex":
				client = w.parent(t)
			case "Finn":
				client = w.env.AsPerson(t, w.finn.ID)
			case "Wren":
				client = w.env.AsPerson(t, w.wren.ID)
			case "a read token":
				client = w.env.AsService(t, "read")
			}
			lb := read[wire.GoalLookback](t, client, path)
			got := make([]string, 0, len(lb.Lines))
			for _, l := range lb.Lines {
				got = append(got, l.Goal.Title)
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.titles) {
				t.Errorf("lines %v, want %v", got, tc.titles)
			}
			inTree := slices.ContainsFunc(lb.Containers, func(c wire.GoalContainer) bool { return c.Name == "Grown-up money" })
			if inTree != tc.hiddenBox {
				t.Errorf("the parents-only container in the tree: %v, want %v", inTree, tc.hiddenBox)
			}
			if secret := lineOf(t, lb, "Saved in secret"); !tc.hiddenBox && secret.ContainerID != nil {
				t.Errorf("a goal in a hidden container is listed under %d", *secret.ContainerID)
			}
			if lb.IsMoreForParents != tc.more {
				t.Errorf("isMoreForParents is %v, want %v", lb.IsMoreForParents, tc.more)
			}
			if raw, _ := json.Marshal(lb); strings.Contains(string(raw), "Grown-up money") && !tc.hiddenBox {
				t.Error("the hidden container's name was sent")
			}
		})
	}
}

func TestLookBackRanges(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 6, 1))
	alex := w.parent(t)
	plain := goals.AContainer(t, w.db, goals.Named("Plain"))
	datedTop := goals.AContainer(t, w.db, goals.Named("School year"), goals.ContainerOpt(func(c *goals.NewContainer) {
		c.StartOn, c.EndOn = dates.New(2026, 9, 1), dates.New(2027, 6, 30)
	}))
	away := goals.AContainer(t, w.db, goals.Named("Old"), goals.PutAwayOn(dates.New(2027, 2, 1)))
	goals.ACount(t, w.db, titled("Old goal"), goals.PlacedIn(away), goals.With(func(r *goals.GoalRow) { r.Frame, r.StartOn = "by_date", dates.New(2026, 11, 3) }),
		goals.ClosedOn(dates.New(2027, 2, 1), "reached"))

	for _, tc := range []struct {
		name, query, from, to string
	}{
		{"nothing, with a dated top container", "", "2026-09-01", "2027-06-01"},
		{"a dated live container", fmt.Sprintf("?containerId=%d", datedTop.ID), "2026-09-01", "2027-06-01"},
		{"a live container with no dates", fmt.Sprintf("?containerId=%d", plain.ID), "2026-09-01", "2027-06-01"},
		{"a put-away container with no dates", fmt.Sprintf("?containerId=%d", away.ID), "2026-11-03", "2027-02-01"},
		{"both dates, the end after today", "?from=2027-01-01&to=2030-01-01", "2027-01-01", "2027-06-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lb := read[wire.GoalLookback](t, alex, lookbackPath+tc.query)
			if lb.From != tc.from || lb.To != tc.to {
				t.Errorf("read %s to %s, want %s to %s", lb.From, lb.To, tc.from, tc.to)
			}
		})
	}
	for _, tc := range []struct {
		name, query string
		status      int
	}{
		{"from after to", "?from=2027-02-01&to=2027-01-01", http.StatusUnprocessableEntity},
		{"a lone from", "?from=2027-01-01", http.StatusUnprocessableEntity},
		{"a lone to", "?to=2027-01-01", http.StatusUnprocessableEntity},
		{"no such container", "?containerId=99999999", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := refused(t, alex, lookbackPath+tc.query, tc.status); got == "" {
				t.Error("no sentence")
			}
		})
	}

	// With no dated top container, this year so far.
	bare := newWorld(t, dates.New(2027, 6, 1))
	if lb := read[wire.GoalLookback](t, bare.parent(t), lookbackPath); lb.From != "2027-01-01" || lb.To != "2027-06-01" {
		t.Errorf("the default read %s to %s", lb.From, lb.To)
	}

	// The quick picks.
	lb := read[wire.GoalLookback](t, alex, lookbackPath)
	labels := make([]string, 0, len(lb.Ranges))
	for _, r := range lb.Ranges {
		labels = append(labels, r.Label)
	}
	for _, want := range []string{"This year", "2026", "Since we last put something away", "School year"} {
		if !slices.Contains(labels, want) {
			t.Errorf("no quick pick %q in %v", want, labels)
		}
	}
}
