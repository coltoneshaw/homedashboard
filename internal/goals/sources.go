package goals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// originSource is the origin of an entry copied from the module a goal
// follows.
const originSource = "source"

// sourceUnread is the state a reader is sent of a live source whose reads
// have failed for longer than unreadAfter. It is never stored.
const sourceUnread = "unread"

// sourcePaused is the state a reader is sent of a source whose offer is not
// live. It is never stored: the module may come back at any moment.
const sourcePaused = "paused"

// sourceRetired is the state a reader is sent of a source whose offer no
// module's code has any more. It is never stored: a module put back in
// the code offers it again.
const sourceRetired = "retired"

// The bounds of what Goals keeps from a reading.
const (
	// detailMax is the most bytes a reading's detail may have as JSON: half
	// what the column holds (1024, as the database measures a jsonb). A
	// detail is a map of strings, whose stored form is no bigger than its
	// JSON by more than a few bytes, so one that passes this always fits;
	// TestADetailAtTheEdgeIsKeptAndOneMoreByteIsRefused holds that against
	// the real column.
	detailMax = 512
	// stateDetailMax is the most characters of a module's sentence kept.
	stateDetailMax = 200
)

// readCounts is what one read of a source did.
type readCounts struct {
	Written, Changed, Voided, Superseded, Restored, Skipped int
}

// add counts another read's work in.
func (c *readCounts) add(o readCounts) {
	c.Written += o.Written
	c.Changed += o.Changed
	c.Voided += o.Voided
	c.Superseded += o.Superseded
	c.Restored += o.Restored
	c.Skipped += o.Skipped
}

// changed reports whether a read changed any entry.
func (c readCounts) changed() bool {
	return c.Written+c.Changed+c.Voided+c.Superseded+c.Restored > 0
}

// errBadAnswer is an answer from a module that is refused whole.
var errBadAnswer = errors.New("the answer is refused")

// recentDays is how far back a read marked by a module's event looks. What
// a module changes is nearly always recent; the hourly pass reads the whole
// range, so an older change is copied within the hour.
const recentDays = 35

// readSource asks one offer for one source's readings and copies the answer
// into the goal's entries, in one transaction. With recent set it reads
// only the last recentDays; otherwise every day from the first it supplies.
// Run twice, it writes nothing the second time. A request and the job may
// read one source at once: the row lock makes them take turns.
func (s *Service) readSource(ctx context.Context, sourceID int64, offer home.GoalOffer, recent bool) (readCounts, error) {
	var counts readCounts
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return counts, fmt.Errorf("goals: read source %d: %w", sourceID, err)
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		src, err := lockSource(ctx, tx, sourceID)
		if err != nil {
			return err
		}
		goal, err := getGoal(ctx, tx, src.GoalID)
		if err != nil {
			return err
		}
		tracks, err := listTracks(ctx, tx, []int64{goal.ID})
		if err != nil {
			return err
		}
		tracks = slices.DeleteFunc(tracks, func(t trackRow) bool { return !t.EndedOn.IsZero() })
		picked := pickedOf(src.Picked)
		if from, to, ok := pausedGap(src, local); ok {
			if err := insertPausedGap(ctx, tx, goal.ID, from, to, s.deps.Clock.Now()); err != nil {
				return err
			}
		}

		from, to := src.ReadsFrom, local.Today
		if !src.EndedOn.IsZero() && src.EndedOn.Before(to) {
			to = src.EndedOn
		}
		if recent {
			from = later(from, to.AddDays(1-recentDays))
		}
		if offer.Since != nil {
			since, err := offer.Since(ctx, picked)
			if err != nil {
				return fmt.Errorf("since: %w", err)
			}
			if since.After(from) {
				from = since
			}
		}
		if from.After(to) {
			// Nothing to ask, but the source was live now: the next read
			// counts its days off from here.
			return setSourceRead(ctx, tx, src.ID, src.State, src.StateDetail, src.AsOf, src.AsOfFrom, s.deps.Clock.Now())
		}
		answer, err := ask(ctx, offer, picked, peopleOf(tracks), from, to, goal.Shape == "level")
		if err != nil {
			return err
		}
		c := copier{tx: tx, src: src, goal: goal, tracks: tracks, offer: offer, at: s.deps.Clock.Now()}
		if counts, err = c.copy(ctx, answer.Readings, from, to); err != nil {
			return err
		}
		if answer.AsOf.IsZero() {
			if from, to, ok := staleGap(src, local); ok {
				if err := insertPausedGap(ctx, tx, goal.ID, from, to, c.at); err != nil {
					return err
				}
			}
			return setSourceRead(ctx, tx, src.ID, answer.State.State, cut(answer.State.Detail, stateDetailMax), nil, "", c.at)
		}
		asOf := answer.AsOf.UTC()
		return setSourceRead(ctx, tx, src.ID, answer.State.State, cut(answer.State.Detail, stateDetailMax),
			&asOf, cut(answer.AsOfFrom, asOfFromMax), c.at)
	})
	if err != nil {
		return readCounts{}, fmt.Errorf("goals: read source %d: %w", sourceID, err)
	}
	return counts, nil
}

// pausedGap is the days a source was not read, whole days in the
// household's zone: from the day after its last read to the day before this
// one, inside the days it reads. Its module was off or could not answer, so
// those days are a paused gap and not misses. ok is false for a source never
// read, or one read yesterday or today. The days are gapDays', so they are
// the days an unread source was scored without until this read.
func pausedGap(src sourceRow, local home.Local) (from, to dates.Date, ok bool) {
	return gapBefore(src, local.Loc, local.Today)
}

// gapBefore is the days a source was not read from the day after its last
// read to the day before until, inside the days it reads. ok is false for a
// source never read, or when no whole day lies between.
func gapBefore(src sourceRow, loc *time.Location, until dates.Date) (from, to dates.Date, ok bool) {
	if src.LastReadAt == nil {
		return dates.Date{}, dates.Date{}, false
	}
	return gapDays(src, loc, until.AddDays(-1))
}

// staleAfterDays is how many whole days a source's numbers may lag behind
// before its goal is paused: the owner's answer to q1005. Until then the
// goal is scored as usual and says when it was last read.
const staleAfterDays = 3

// asOfFromMax is the most of an outside system's name a source keeps.
const asOfFromMax = 80

// lagDays is how many days ago a source's numbers were current, in the
// household's zone: 0 while they are current or were current today.
func lagDays(src *sourceRow, loc *time.Location, today dates.Date) int {
	if src == nil || src.AsOf == nil {
		return 0
	}
	return max(today.Sub(dates.Of(src.AsOf.In(loc))), 0)
}

// isStale says whether a source's numbers lag behind by more than
// staleAfterDays whole days: its goal is paused, scored as of the day they
// were last current.
func isStale(src *sourceRow, loc *time.Location, today dates.Date) bool {
	return lagDays(src, loc, today) > staleAfterDays
}

// staleGap is the days a stale source's goal was paused, written as a paused
// gap when its numbers are current again: from the day after they were last
// current to yesterday, inside the days it reads. ok is false for a source
// that was not stale.
func staleGap(src sourceRow, local home.Local) (from, to dates.Date, ok bool) {
	if !isStale(&src, local.Loc, local.Today) {
		return dates.Date{}, dates.Date{}, false
	}
	from = later(dates.Of(src.AsOf.In(local.Loc)).AddDays(1), src.ReadsFrom)
	to = local.Today.AddDays(-1)
	if !src.EndedOn.IsZero() && src.EndedOn.Before(to) {
		to = src.EndedOn
	}
	return from, to, !from.After(to)
}

// unreadAfter is how long a live source may go without a good read before
// it is unread. The job reads every source at least once an hour, in its
// full pass, so a source not read for two hours is failing.
const unreadAfter = 2 * time.Hour

// unreadGap says whether a source is unread: not read well for longer than
// unreadAfter. Its gap is gapDays up to yesterday, as pausedGap stores on the
// next good read, from the first day it reads for a source never read; today
// is scored as any day still going. ok is false when the gap has no day yet.
// A paused goal's or a stopped goal's source is not read on purpose and is
// never unread.
func unreadGap(g *scoredGoal, now time.Time, loc *time.Location, today dates.Date) (unread bool, from, to dates.Date, ok bool) {
	src := g.source
	if src == nil || g.halted() || !g.stoppedOn.IsZero() || now.IsZero() {
		return false, dates.Date{}, dates.Date{}, false
	}
	last := src.CreatedAt
	if src.LastReadAt != nil {
		last = *src.LastReadAt
	}
	if now.Sub(last) <= unreadAfter {
		return false, dates.Date{}, dates.Date{}, false
	}
	from, to, ok = gapDays(*src, loc, today.AddDays(-1))
	return true, from, to, ok
}

// gapDays is the days from the day after a source's last read, or the first
// day it reads when it was never read, to the day to, inside the days it
// reads. ok is false when there is no such day.
func gapDays(src sourceRow, loc *time.Location, to dates.Date) (from, until dates.Date, ok bool) {
	from = src.ReadsFrom
	if src.LastReadAt != nil {
		from = later(dates.Of(src.LastReadAt.In(loc)).AddDays(1), src.ReadsFrom)
	}
	if !src.EndedOn.IsZero() && src.EndedOn.Before(to) {
		to = src.EndedOn
	}
	return from, to, !from.After(to)
}

// reopenSource settles the source of a goal opened again, inside the change
// that opens it. A closed goal is not read, so the days it was closed are not
// a gap (02-model.md, "A closed goal"): the days its source was not read
// before it was closed are written as a paused gap now, and its last read is
// moved to this moment, so the next read finds no gap for the closed days.
// A source never read is left as it is.
func reopenSource(ctx context.Context, tx store.Tx, sourceID int64, closedOn dates.Date, loc *time.Location, now time.Time) error {
	src, err := lockSource(ctx, tx, sourceID)
	if err != nil {
		return err
	}
	if src.LastReadAt == nil || !src.EndedOn.IsZero() {
		return nil
	}
	if from, to, ok := gapBefore(src, loc, closedOn); ok {
		if err := insertPausedGap(ctx, tx, src.GoalID, from, to, now); err != nil {
			return err
		}
	}
	return setSourceRead(ctx, tx, src.ID, src.State, src.StateDetail, src.AsOf, src.AsOfFrom, now)
}

// readOpenedAgain reads the source of a goal opened again at once, as a new
// pick is read, so its last read is a real read a moment after the stamp
// reopenSource left. Nothing is read while its offer is not live; when the
// read fails the job tries again.
func (s *Service) readOpenedAgain(ctx context.Context, goalID int64, src sourceRow) {
	live, err := home.LiveGoalOffers(ctx, s.deps)
	if err != nil {
		kit.Log(ctx, s.deps.Log).Warn("goals: read a goal opened again", "goal", goalID, "err", err)
		s.dirty.mark(src.Module)
		return
	}
	at := slices.IndexFunc(live, func(o home.GoalOffer) bool { return o.Key == src.OfferKey })
	if at < 0 {
		return
	}
	if _, err := s.readSource(ctx, src.ID, live[at], false); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("goals: read a goal opened again", "goal", goalID, "err", err)
		s.dirty.mark(src.Module)
	}
}

// peopleOf is whose numbers a goal's live tracks are: a person's id, or zero
// for the shared or household number.
func peopleOf(tracks []trackRow) []int64 {
	out := make([]int64, 0, len(tracks))
	for i := range tracks {
		if tracks[i].PersonID == nil {
			out = append(out, 0)
		} else {
			out = append(out, *tracks[i].PersonID)
		}
	}
	return out
}

// ask reads from to to, in consecutive asks of at most home.GoalAskMaxDays
// days, oldest first, and checks the whole answer. An answer that breaks the
// read contract is refused whole: nothing of it is written.
func ask(ctx context.Context, offer home.GoalOffer, picked home.GoalPicked, people []int64, from, to dates.Date, level bool) (home.GoalAnswer, error) {
	var out home.GoalAnswer
	refs := map[string]bool{}
	days := map[string]bool{}
	for start := from; !start.After(to); start = start.AddDays(home.GoalAskMaxDays) {
		end := start.AddDays(home.GoalAskMaxDays - 1)
		if end.After(to) {
			end = to
		}
		part, err := offer.Read(ctx, home.GoalAsk{Picked: picked, People: people, From: start, To: end})
		if err != nil {
			return out, fmt.Errorf("read %s to %s: %w", start, end, err)
		}
		if len(part.Readings) > home.GoalAnswerMax {
			return out, fmt.Errorf("%w: %d readings", errBadAnswer, len(part.Readings))
		}
		for i := range part.Readings {
			r := &part.Readings[i]
			person := fmt.Sprint(r.PersonID)
			switch {
			case !r.On.Between(start, end):
				return out, fmt.Errorf("%w: a reading on %s, outside %s to %s", errBadAnswer, r.On, start, end)
			case !slices.Contains(people, r.PersonID):
				return out, fmt.Errorf("%w: a reading for someone not asked for", errBadAnswer)
			case r.Ref == "" || utf8.RuneCountInString(r.Ref) > home.GoalRefMax:
				return out, fmt.Errorf("%w: a reading's ref is empty or too long", errBadAnswer)
			case refs[person+" "+r.Ref]:
				return out, fmt.Errorf("%w: a ref is given twice", errBadAnswer)
			case level && days[person+" "+r.On.String()]:
				return out, fmt.Errorf("%w: two readings of a level on one day", errBadAnswer)
			}
			refs[person+" "+r.Ref], days[person+" "+r.On.String()] = true, true
		}
		if rank(part.State.State) < 0 {
			return out, fmt.Errorf("%w: the state %q", errBadAnswer, part.State.State)
		}
		out.Readings = append(out.Readings, part.Readings...)
		if rank(part.State.State) >= rank(out.State.State) {
			out.State = part.State
		}
		if !part.AsOf.IsZero() && (out.AsOf.IsZero() || part.AsOf.Before(out.AsOf)) {
			out.AsOf, out.AsOfFrom = part.AsOf, part.AsOfFrom
		}
	}
	return out, nil
}

// rank orders a source's states from best to worst; -1 for a word that is
// not one, 0 for the empty state before any answer.
func rank(state string) int {
	switch state {
	case "":
		return 0
	case home.GoalSourceOK:
		return 1
	case home.GoalSourcePartial:
		return 2
	case home.GoalSourceMissing:
		return 3
	default:
		return -1
	}
}

// copier writes one checked answer into a goal's entries.
type copier struct {
	tx     store.Tx
	src    sourceRow
	goal   goalRow
	tracks []trackRow
	offer  home.GoalOffer
	at     time.Time
}

// fedKey names a fed entry: its track and the module's name for its fact.
type fedKey struct {
	track int64
	ref   string
}

// copy makes the goal's live fed entries match the readings: one entry for
// each reading on a track, changed in place when its day, value or detail
// moved, and voided when its reading is gone. Entries dated before from are
// the goal's own and are never voided.
func (c *copier) copy(ctx context.Context, readings []home.GoalReading, from, to dates.Date) (readCounts, error) {
	var counts readCounts
	live, err := listFedEntries(ctx, c.tx, c.src.ID)
	if err != nil {
		return counts, err
	}
	have := make(map[fedKey]entryRow, len(live))
	for i := range live {
		have[fedKey{live[i].TrackID, live[i].SourceRef}] = live[i]
	}
	answered := map[fedKey]bool{}
	for i := range readings {
		r := &readings[i]
		track, ok := c.trackFor(r.PersonID)
		if !ok {
			counts.Skipped++
			continue
		}
		e, err := c.entryOf(r, track)
		if err != nil {
			return counts, err
		}
		key := fedKey{track.ID, r.Ref}
		answered[key] = true
		old, ok := have[key]
		switch {
		case !ok:
			made, err := insertFedEntry(ctx, c.tx, e, c.at)
			if err != nil {
				return counts, err
			}
			counts.Written++
			superseded, err := c.supersede(ctx, made)
			if err != nil {
				return counts, err
			}
			counts.Superseded += superseded
		case old.OnDate != e.OnDate || old.ValueMilli != e.ValueMilli || !sameDetail(old.Detail, e.Detail):
			e.ID = old.ID
			if err := updateFedEntry(ctx, c.tx, e, c.at); err != nil {
				return counts, err
			}
			counts.Changed++
		}
	}
	for key := range have {
		old := have[key]
		if answered[key] || !old.OnDate.Between(from, to) {
			continue
		}
		if _, err := voidEntry(ctx, c.tx, old.ID, c.at, nil); err != nil {
			return counts, err
		}
		counts.Voided++
		restored, err := restoreSuperseded(ctx, c.tx, old.ID, c.at)
		if err != nil {
			return counts, err
		}
		counts.Restored += restored
	}
	return counts, nil
}

// trackFor is the live track a reading for a person goes on: the person's
// own, or the goal's one shared or household number for the zero id.
func (c *copier) trackFor(personID int64) (trackRow, bool) {
	for i := range c.tracks {
		t := &c.tracks[i]
		if (t.PersonID == nil && personID == 0) || (t.PersonID != nil && *t.PersonID == personID) {
			return *t, true
		}
	}
	return trackRow{}, false
}

// entryOf is the entry a reading becomes. A goal that counts days stores a
// tick whatever the value; a household goal credits nobody.
func (c *copier) entryOf(r *home.GoalReading, track trackRow) (entryRow, error) {
	detail := []byte(`{}`)
	if len(r.Detail) > 0 {
		b, err := json.Marshal(r.Detail)
		if err != nil {
			return entryRow{}, fmt.Errorf("detail: %w", err)
		}
		if len(b) > detailMax {
			return entryRow{}, fmt.Errorf("%w: a reading's detail is too long", errBadAnswer)
		}
		detail = b
	}
	e := entryRow{
		GoalID: c.goal.ID, TrackID: track.ID, OnDate: r.On, ValueMilli: r.Value, Detail: detail,
		SourceID: &c.src.ID, SourceRef: r.Ref, PersonID: track.PersonID,
	}
	if c.goal.Counting == string(score.CountDays) {
		e.ValueMilli = tickMilli
	}
	// On a shared number the entry names whose reading it is. ask has
	// refused any person not asked for, and only the goal's own people
	// (peopleOf its live tracks) are asked: never anyone else, so never a
	// person who is not active.
	if track.PersonID == nil && r.PersonID != 0 && c.goal.Audience != audienceHousehold {
		e.PersonID = &r.PersonID
	}
	return e, nil
}

// sameDetail reports whether two details hold the same fields: the stored
// form may order them differently.
func sameDetail(a, b json.RawMessage) bool {
	var x, y map[string]string
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return maps.Equal(x, y)
}

// supersede lets a new fed entry take the place of the hand entry it
// matches on its track and day, when the offer lets hand entries sit beside
// its own: the earliest tick on a goal that counts days, otherwise the
// closest value within the match. It answers how many it voided: one or none.
func (c *copier) supersede(ctx context.Context, fed entryRow) (int, error) {
	if c.offer.Hand != home.GoalHandBeside && c.src.Hand != home.GoalHandBeside {
		return 0, nil
	}
	candidates, err := listSupersedeCandidates(ctx, c.tx, fed.TrackID, fed.OnDate)
	if err != nil {
		return 0, err
	}
	pick := -1
	if c.goal.Counting == string(score.CountDays) {
		if len(candidates) > 0 {
			pick = 0
		}
	} else {
		within := c.within(fed.ValueMilli)
		best := quantity.Quantity(-1)
		for i := range candidates {
			d := distance(candidates[i].ValueMilli, fed.ValueMilli)
			if d <= within && (best < 0 || d < best) {
				pick, best = i, d
			}
		}
	}
	if pick < 0 {
		return 0, nil
	}
	if err := supersedeEntry(ctx, c.tx, candidates[pick].ID, fed.ID, c.at); err != nil {
		return 0, err
	}
	return 1, nil
}

// within is how far a hand entry may be from a fed value and still match:
// the larger of the offer's Within and its Percent of the value, or, when
// the offer sets neither, the larger of one step and ten percent.
func (c *copier) within(fed quantity.Quantity) quantity.Quantity {
	m := c.offer.Match
	if m.Within == 0 && m.Percent == 0 {
		return max(c.goal.StepMilli, quantity.MulDiv(abs(fed), 10, 100))
	}
	return max(m.Within, quantity.MulDiv(abs(fed), int64(m.Percent), 100))
}

// distance is how far apart two values are.
func distance(a, b quantity.Quantity) quantity.Quantity { return abs(a - b) }

// abs is a value without its sign.
func abs(q quantity.Quantity) quantity.Quantity {
	if q < 0 {
		return -q
	}
	return q
}

// pickedOf reads what was picked for a source. A stored pick is an object
// the server wrote, so one that does not read is taken as nothing picked.
func pickedOf(raw json.RawMessage) home.GoalPicked {
	var out home.GoalPicked
	if json.Unmarshal(raw, &out) != nil {
		return home.GoalPicked{}
	}
	return out
}

// possibleDuplicates is the live hand entries on a track and day that a live
// fed entry also counts for. It is worked out when entries are read, never
// stored.
func possibleDuplicates(entries []entryRow) map[int64]bool {
	type day struct {
		track int64
		on    dates.Date
	}
	fed := map[day]bool{}
	for i := range entries {
		if e := &entries[i]; e.Origin == originSource && e.VoidedAt == nil {
			fed[day{e.TrackID, e.OnDate}] = true
		}
	}
	out := map[int64]bool{}
	for i := range entries {
		if e := &entries[i]; e.Origin != originSource && e.VoidedAt == nil && e.StepID == nil && fed[day{e.TrackID, e.OnDate}] {
			out[e.ID] = true
		}
	}
	return out
}

// cut is s with no more than n characters.
func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
