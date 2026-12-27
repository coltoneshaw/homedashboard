package modules_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// outputPick is one thing an output can be asked about: what was picked,
// for whom, and the choice it came from, if any.
type outputPick struct {
	field  string
	choice home.GoalChoice
	picked home.GoalPicked
	person int64
}

// readers are the four viewers the contract reads as.
type readers struct {
	wall, kidA, kidB, parent auth.Principal
}

// TestEveryOutputKeepsItsRule holds every registered output, and the
// example's, to the platform's rule for who may read it (kit.MayRead):
// a pick's Reveals is the chain of things its choice was filtered by, and
// read as the wall, a kid, another kid and a parent, each gets only what the
// rule on that chain allows.
func TestEveryOutputKeepsItsRule(t *testing.T) {
	t.Parallel()
	worlds := map[string][]apitest.Option{
		"the listed modules": nil,
		"the example": {apitest.WithModules(func(deps home.Deps) []modules.Module {
			return []modules.Module{example.Entry(deps)}
		})},
	}
	for name, opts := range worlds {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t, opts...)
			env.Seeded(t)
			who := readersOf(t, env.People(t))
			deps := env.Modules.Deps()
			if len(deps.Src.Outputs) == 0 {
				t.Fatal("no outputs are registered")
			}
			for i := range deps.Src.Outputs {
				o := &deps.Src.Outputs[i]
				t.Run(o.Key, func(t *testing.T) {
					checkOutput(t, env.DB, deps, who, env.People(t), o)
				})
			}
		})
	}
}

func readersOf(t *testing.T, people []store.Person) readers {
	t.Helper()
	who := readers{wall: auth.Principal{Kind: auth.KindDevice, DeviceID: 1}}
	for _, p := range people {
		as := auth.Principal{Kind: auth.KindPIN, DeviceID: 1, PersonID: p.ID, Role: p.Role}
		switch {
		case p.Role == auth.RoleParent && who.parent.PersonID == 0:
			who.parent = as
		case p.Role == auth.RoleKid && who.kidA.PersonID == 0:
			who.kidA = as
		case p.Role == auth.RoleKid && who.kidB.PersonID == 0:
			who.kidB = as
		}
	}
	if who.parent.PersonID == 0 || who.kidB.PersonID == 0 {
		t.Fatalf("the seed wants a parent and two kids: %+v", people)
	}
	return who
}

func as(ctx context.Context, p auth.Principal) context.Context {
	return auth.With(ctx, auth.Identity{Principal: p})
}

func checkOutput(t *testing.T, db *store.DB, deps home.Deps, who readers, people []store.Person, o *home.Output) {
	t.Helper()
	ctx := t.Context()
	if err := home.ValidOutput(o); err != nil {
		t.Fatal(err)
	}
	things, err := kit.ThingsOf(ctx, deps, o.Module)
	if err != nil {
		t.Fatal(err)
	}
	picks := picksOf(as(ctx, who.parent), t, o, people)
	if slices.Contains(o.For, home.GoalForPeople) {
		revealsSomeoneGone(t, o, picks, people)
	}
	checked := 0
	for _, p := range picks {
		chains, err := o.Reveals(ctx, p.picked, p.person)
		if err != nil {
			t.Fatalf("reveals %v: %v", p.picked, err)
		}
		if len(chains) == 0 {
			t.Fatalf("reveals %v: no chain", p.picked)
		}
		listed := !slices.ContainsFunc(chains, func(c []string) bool { return !kit.Listed(things, c) })
		if !listed && p.field == "" && p.person != 0 {
			// Someone the module keeps nothing of: no one but a parent reads it.
			unlisted(t, db, deps, who, o, p)
			continue
		}
		if !listed {
			t.Errorf("reveals %v: %v is not a chain of things %s lists", p.picked, chains, o.Module)
		}
		checked++
		if p.choice.Value != "" && !slices.ContainsFunc(chains, func(c []string) bool { return c[0] == p.choice.Thing }) {
			t.Errorf("reveals %v: %v, want the chain of %s, which its choice was filtered by", p.picked, chains, p.choice.Thing)
		}
		checkReaders(t, db, deps, who, o, p, chains)
		checkStatus(t, o, p)
		checkSameForAll(t, deps, who, o, p)
	}
	if checked == 0 {
		t.Fatal("nothing to pick")
	}
}

// revealsSomeoneGone holds that an output for people answers Reveals for
// a person who is not in the family, removed or never there, without an
// error: a board's showWhen asks Reveals before it checks the person, and a
// failure there would answer differently from the person check's no.
func revealsSomeoneGone(t *testing.T, o *home.Output, picks []outputPick, people []store.Person) {
	t.Helper()
	gone := int64(1)
	for _, p := range people {
		gone = max(gone, p.ID+1000)
	}
	for _, p := range picks {
		if _, err := o.Reveals(t.Context(), p.picked, gone); err != nil {
			t.Errorf("reveals %v for person %d, who is gone: %v", p.picked, gone, err)
		}
	}
}

// unlisted holds that a pick about something its module does not list is
// read by a parent alone.
func unlisted(t *testing.T, db *store.DB, deps home.Deps, who readers, o *home.Output, p outputPick) {
	t.Helper()
	for _, viewer := range []auth.Principal{who.wall, who.kidA, who.kidB, who.parent} {
		sight, err := kit.SeesAs(t.Context(), db, viewer)
		if err != nil {
			t.Fatal(err)
		}
		may, err := kit.MayRead(t.Context(), deps, sight, o, p.picked, p.person)
		if err != nil {
			t.Fatal(err)
		}
		if may != (viewer == who.parent) {
			t.Errorf("person %d, read as %+v: may %v", p.person, viewer, may)
		}
	}
}

// picksOf is one pick for each choice of each field, read as a parent, or
// with no fields one for each person an output for people may be about, or
// the household.
func picksOf(ctx context.Context, t *testing.T, o *home.Output, people []store.Person) []outputPick {
	t.Helper()
	var picks []outputPick
	for _, f := range o.Fields {
		if f.Choices == nil {
			continue
		}
		choices, err := f.Choices(ctx)
		if err != nil {
			t.Fatalf("%s choices: %v", f.Key, err)
		}
		for _, c := range choices {
			if c.Thing == "" {
				t.Errorf("%s: the choice %q names no thing, so nothing can be said of who sees it", f.Key, c.Value)
				continue
			}
			picks = append(picks, outputPick{field: f.Key, choice: c, picked: home.GoalPicked{f.Key: {c.Value}}})
		}
	}
	if len(picks) > 0 {
		return picks
	}
	if slices.Contains(o.For, home.GoalForPeople) {
		for _, person := range people {
			picks = append(picks, outputPick{picked: home.GoalPicked{}, person: person.ID})
		}
		return picks
	}
	return []outputPick{{picked: home.GoalPicked{}}}
}

// checkReaders puts each rule a parent can give on the head of every chain
// and reads as each viewer. An output for parents only is read by a parent
// alone, whatever the rules say, and its rules are left as the module made
// them (it may have locked them).
func checkReaders(t *testing.T, db *store.DB, deps home.Deps, who readers, o *home.Output, p outputPick, chains [][]string) {
	t.Helper()
	ctx := t.Context()
	read := func(viewer auth.Principal) bool {
		t.Helper()
		sight, err := kit.SeesAs(ctx, db, viewer)
		if err != nil {
			t.Fatal(err)
		}
		may, err := kit.MayRead(ctx, deps, sight, o, p.picked, p.person)
		if err != nil {
			t.Fatal(err)
		}
		return may
	}
	if o.ParentsOnly {
		for name, viewer := range map[string]auth.Principal{"the wall": who.wall, "a kid": who.kidA, "another kid": who.kidB} {
			if read(viewer) {
				t.Errorf("%v: %s may read an output for parents only", p.picked, name)
			}
		}
		if !read(who.parent) {
			t.Errorf("%v: a parent may not read it", p.picked)
		}
		return
	}
	rules := []struct {
		name             string
		audience         string
		people           []int64
		wall, kidA, kidB bool
	}{
		{name: "for one kid", audience: store.AudiencePeople, people: []int64{who.kidA.PersonID}, kidA: true},
		{name: "for everyone", audience: store.AudienceEveryone, wall: true, kidA: true, kidB: true},
		{name: "for parents", audience: store.AudienceParents},
	}
	for _, r := range rules {
		for _, chain := range chains {
			rule := store.VisibilityRule{Thing: chain[0], Audience: r.audience, PersonIDs: r.people}
			if err := db.VisibilityPut(ctx, rule, chain[1:]...); err != nil {
				t.Fatalf("put %s on %s: %v", r.name, chain[0], err)
			}
		}
		got := map[string]bool{"the wall": read(who.wall), "a kid": read(who.kidA), "another kid": read(who.kidB), "a parent": read(who.parent)}
		want := map[string]bool{"the wall": r.wall, "a kid": r.kidA, "another kid": r.kidB, "a parent": true}
		for viewer := range want {
			if got[viewer] != want[viewer] {
				t.Errorf("%v %s: %s may read %v, want %v", p.picked, r.name, viewer, got[viewer], want[viewer])
			}
		}
		if p.field != "" {
			checkChoices(t, o, p, who, r.kidA, r.kidB)
		}
	}
}

// checkChoices holds that a kid is offered the choice exactly when the kid
// may read it: the choice is filtered by the chain Reveals names.
func checkChoices(t *testing.T, o *home.Output, p outputPick, who readers, kidA, kidB bool) {
	t.Helper()
	i := slices.IndexFunc(o.Fields, func(f home.GoalField) bool { return f.Key == p.field })
	for _, k := range []struct {
		viewer auth.Principal
		want   bool
	}{{who.kidA, kidA}, {who.kidB, kidB}} {
		viewer, want := k.viewer, k.want
		choices, err := o.Fields[i].Choices(as(t.Context(), viewer))
		if err != nil {
			t.Fatal(err)
		}
		got := slices.ContainsFunc(choices, func(c home.GoalChoice) bool { return c.Value == p.choice.Value })
		if got != want {
			t.Errorf("%v: person %d is offered it %v, want %v", p.picked, viewer.PersonID, got, want)
		}
	}
}

// checkSameForAll holds that a number is the same whoever reads it: Now
// (or, for a total the platform adds up, its week) answers the wall, a kid,
// another kid, a parent and nobody at all the same. A board's showWhen
// reads it with nobody signed in and keeps the answer for every reader who
// may read it, so an answer that changed by reader would leak.
func checkSameForAll(t *testing.T, deps home.Deps, who readers, o *home.Output, p outputPick) {
	t.Helper()
	read := func(ctx context.Context) (home.NowAnswer, error) {
		ask := home.NowAsk{Picked: p.picked, Person: p.person}
		if o.Now != nil {
			return o.Now(ctx, ask)
		}
		window := ""
		if o.Shape == home.GoalShapeTotal {
			window = home.WindowWeek
		}
		return home.NowOver(ctx, deps, o, ask, window)
	}
	want, wantErr := read(t.Context())
	for _, viewer := range []auth.Principal{who.wall, who.kidA, who.kidB, who.parent} {
		got, err := read(as(t.Context(), viewer))
		if (err == nil) != (wantErr == nil) || !reflect.DeepEqual(got, want) {
			t.Errorf("now %v as %+v: %+v (%v), but with nobody signed in %+v (%v)", p.picked, viewer, got, err, want, wantErr)
		}
	}
}

// checkStatus holds an output that says it gives a status to giving one:
// when GivesStatus is true, Now answers with a status for every pick, with a
// known tone and words. An output that does not say so need not.
func checkStatus(t *testing.T, o *home.Output, p outputPick) {
	t.Helper()
	if !o.GivesStatus {
		return
	}
	if o.Now == nil {
		t.Errorf("%s gives a status but has no Now", o.Key)
		return
	}
	got, err := o.Now(t.Context(), home.NowAsk{Picked: p.picked, Person: p.person})
	if err != nil {
		t.Fatalf("now %v: %v", p.picked, err)
	}
	if got.Status == nil {
		t.Fatalf("now %v: %s gives a status, but the answer has none", p.picked, o.Key)
	}
	if !slices.Contains([]string{home.NowToneQuiet, home.NowToneAttention, home.NowToneAlert, home.NowToneGood}, got.Status.Tone) || got.Status.Words == "" {
		t.Errorf("now %v: status %+v wants a known tone and words", p.picked, *got.Status)
	}
}
