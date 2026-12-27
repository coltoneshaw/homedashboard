// Package offertest checks that a module's goal offer holds the contract
// Goals relies on. A plug-in calls Contract from its own test, over rows the
// test wrote.
package offertest

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Contract fails t unless offer is well formed and its Read holds the read
// contract over ask. ask must cover at least two days and return at least
// two readings, so the checks have something to compare.
func Contract(t *testing.T, offer home.GoalOffer, ask home.GoalAsk) {
	t.Helper()
	contract(t, offer, ask)
}

// reporter is the part of testing.T the checks use, so this package's own
// test can watch them fail.
type reporter interface {
	Helper()
	Context() context.Context
	Errorf(format string, args ...any)
}

func contract(t reporter, offer home.GoalOffer, ask home.GoalAsk) {
	t.Helper()
	ctx := t.Context()
	if err := home.ValidGoalOffer(offer); err != nil {
		t.Errorf("the offer is not well formed: %v", err)
		return
	}
	if !ask.From.Before(ask.To) {
		t.Errorf("the ask must cover at least two days, not %s to %s", ask.From, ask.To)
		return
	}

	whole, err := offer.Read(ctx, ask)
	if err != nil {
		t.Errorf("Read %s to %s: %v", ask.From, ask.To, err)
		return
	}
	if len(whole.Readings) < 2 {
		t.Errorf("Read %s to %s answered %d readings; the checks need at least two", ask.From, ask.To, len(whole.Readings))
	}
	answer(t, offer, ask, whole)

	// The same range asked again is the same answer.
	again, err := offer.Read(ctx, ask)
	if err != nil {
		t.Errorf("Read %s to %s a second time: %v", ask.From, ask.To, err)
		return
	}
	if why := differ(whole.Readings, again.Readings); why != "" {
		t.Errorf("two reads of %s to %s are not equal: %s", ask.From, ask.To, why)
	}
	if whole.State != again.State {
		t.Errorf("two reads of %s to %s gave the states %q and %q", ask.From, ask.To, whole.State.State, again.State.State)
	}

	// The two halves of the range together are the whole: nothing is left
	// out, nothing is added up over a week or a month.
	first, second := ask, ask
	first.To = ask.From.AddDays(ask.To.Sub(ask.From) / 2)
	second.From = first.To.AddDays(1)
	var halves []home.GoalReading
	for _, half := range []home.GoalAsk{first, second} {
		part, err := offer.Read(ctx, half)
		if err != nil {
			t.Errorf("Read %s to %s: %v", half.From, half.To, err)
			return
		}
		answer(t, offer, half, part)
		halves = append(halves, part.Readings...)
	}
	if why := differ(whole.Readings, halves); why != "" {
		t.Errorf("reads of %s to %s and %s to %s are not together the read of the whole: %s",
			first.From, first.To, second.From, second.To, why)
	}

	if offer.Since != nil {
		since, err := offer.Since(ctx, ask.Picked)
		switch {
		case err != nil:
			t.Errorf("Since: %v", err)
		case since.After(ask.To):
			t.Errorf("Since is %s, after the last day asked for, %s", since, ask.To)
		}
	}
	if offer.Now != nil {
		now(t, offer, ask)
	}
	for i := range offer.Fields {
		choices(t, &offer.Fields[i])
	}
}

// answer checks what one answer must hold by itself.
func answer(t reporter, offer home.GoalOffer, ask home.GoalAsk, got home.GoalAnswer) {
	t.Helper()
	if len(got.Readings) > home.GoalAnswerMax {
		t.Errorf("Read %s to %s answered %d readings, more than %d", ask.From, ask.To, len(got.Readings), home.GoalAnswerMax)
	}
	switch got.State.State {
	case home.GoalSourceOK:
		if got.State.Detail != "" {
			t.Errorf("the state is ok and still has a detail, %q", got.State.Detail)
		}
	case home.GoalSourcePartial, home.GoalSourceMissing:
	default:
		t.Errorf("the state %q is not ok, partial or missing", got.State.State)
	}

	type dayOf struct {
		on     dates.Date
		person int64
	}
	refs := map[string]bool{}
	days := map[dayOf]bool{}
	for i := range got.Readings {
		r := &got.Readings[i]
		if !r.On.Between(ask.From, ask.To) {
			t.Errorf("the reading %q is on %s, outside %s to %s", r.Ref, r.On, ask.From, ask.To)
		}
		if !slices.Contains(ask.People, r.PersonID) {
			t.Errorf("the reading %q is for person %d, who was not asked for", r.Ref, r.PersonID)
		}
		switch {
		case r.Ref == "":
			t.Errorf("a reading on %s has no ref", r.On)
		case utf8.RuneCountInString(r.Ref) > home.GoalRefMax:
			t.Errorf("a ref on %s is longer than %d characters", r.On, home.GoalRefMax)
		case refs[r.Ref]:
			t.Errorf("the ref %q is in one answer twice", r.Ref)
		}
		refs[r.Ref] = true

		day := dayOf{r.On, r.PersonID}
		if offer.Shape == home.GoalShapeLevel && days[day] {
			t.Errorf("a level has two readings on %s for person %d", r.On, r.PersonID)
		}
		days[day] = true
		if offer.Shape == home.GoalShapeTotal && offer.Counting == home.GoalCountDays && r.Value != quantity.Whole(1) {
			t.Errorf("the reading %q counts a day and its value is not exactly one", r.Ref)
		}
	}
}

// differ says how two lists of readings differ, whatever their order; ""
// when they do not. It names refs and days and never a value.
func differ(a, b []home.GoalReading) string {
	a, b = sorted(a), sorted(b)
	for i := range min(len(a), len(b)) {
		x, y := &a[i], &b[i]
		switch {
		case x.Ref != y.Ref:
			// Sorted, the ref that comes first is the one the other list lacks.
			return "one has the ref " + min(x.Ref, y.Ref) + " and the other does not"
		case x.On != y.On:
			return "the reading " + x.Ref + " is on " + x.On.String() + " in one and " + y.On.String() + " in the other"
		case x.PersonID != y.PersonID:
			return "the reading " + x.Ref + " is not the same person's in both"
		case x.Value != y.Value:
			return "the reading " + x.Ref + " has two values"
		case !maps.Equal(x.Detail, y.Detail):
			return "the reading " + x.Ref + " has two details"
		}
	}
	switch {
	case len(a) > len(b):
		return "one has the ref " + a[len(b)].Ref + " and the other does not"
	case len(b) > len(a):
		return "one has the ref " + b[len(a)].Ref + " and the other does not"
	}
	return ""
}

func sorted(readings []home.GoalReading) []home.GoalReading {
	out := slices.Clone(readings)
	slices.SortStableFunc(out, func(a, b home.GoalReading) int {
		return cmp.Or(
			cmp.Compare(a.Ref, b.Ref),
			a.On.Compare(b.On),
			cmp.Compare(a.PersonID, b.PersonID),
			cmp.Compare(a.Value, b.Value),
		)
	})
	return out
}

// choices checks that a field can list what may be picked.
func choices(t reporter, f *home.GoalField) {
	t.Helper()
	if f.Choices == nil {
		return
	}
	list, err := f.Choices(t.Context())
	if err != nil {
		t.Errorf("the choices of the field %q: %v", f.Key, err)
		return
	}
	for _, c := range list {
		if c.Value == "" || c.Label == "" {
			t.Errorf("a choice of the field %q has no value or no label", f.Key)
		}
	}
}

// now checks Number.Now: a name, a known standing, and a time it was right.
func now(t reporter, offer home.GoalOffer, ask home.GoalAsk) {
	t.Helper()
	var person int64
	if len(ask.People) > 0 {
		person = ask.People[0]
	}
	got, err := offer.Now(t.Context(), home.NowAsk{Picked: ask.Picked, Person: person})
	if err != nil {
		t.Errorf("Now: %v", err)
		return
	}
	if got.Name == "" {
		t.Errorf("Now answered no name")
	}
	if got.AsOf.IsZero() {
		t.Errorf("Now answered no time it was right as of")
	}
	if got.Standing != home.NowOK && got.Standing != home.NowStale {
		t.Errorf("Now answered the standing %q, not ok or stale", got.Standing)
	}
}
