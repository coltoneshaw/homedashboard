package goals

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// readCounts is what one read of one source did to the goal's entries. It is
// what the job logs, as counts and nothing else.
type readCounts struct {
	// Written is fed entries inserted.
	Written int
	// Changed is fed entries updated in place.
	Changed int
	// Voided is fed entries voided because the module stopped reporting them.
	Voided int
	// Superseded is hand entries a new fed entry took the place of.
	Superseded int
	// Restored is hand entries given back because their fed entry vanished.
	Restored int
	// Skipped is readings with no live track to land on.
	Skipped int
}

// readSource asks one offer for one source's readings and copies the answer
// into the goal's entries, in one transaction. Run twice, it writes nothing
// the second time.
func (s *Service) readSource(ctx context.Context, sourceID int64, offer home.GoalOffer) (readCounts, error) {
	var counts readCounts
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		// A request and the job may read one source at once: the lock makes
		// them take turns, and the second finds nothing left to write.
		src, err := sourceLock(ctx, tx, sourceID)
		if err != nil {
			return fmt.Errorf("goals: read source %d: %w", sourceID, err)
		}
		counts, err = s.copyReadings(ctx, tx, src, offer)
		if err != nil {
			return fmt.Errorf("goals: read source %d: %w", sourceID, err)
		}
		return nil
	})
	if err != nil {
		return readCounts{}, err
	}
	return counts, nil
}

// feedKey is what names one fed entry on one goal: the track it sits on and
// the module's own name for the fact.
type feedKey struct {
	track int64
	ref   string
}

// feed is what one read of a source works on.
type feed struct {
	src    sourceRow
	goal   goalRow
	offer  home.GoalOffer
	tracks map[int64]trackRow // by person id, zero for the shared or household track
	now    time.Time
}

func (s *Service) copyReadings(ctx context.Context, tx store.Tx, src sourceRow, offer home.GoalOffer) (readCounts, error) {
	if offer.Read == nil {
		return readCounts{}, errors.New("the offer cannot be read")
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return readCounts{}, err
	}
	goal, err := getGoal(ctx, tx, src.GoalID)
	if err != nil {
		return readCounts{}, err
	}
	rows, err := listTracks(ctx, tx, []int64{goal.ID})
	if err != nil {
		return readCounts{}, err
	}
	f := &feed{src: src, goal: goal, offer: offer, tracks: map[int64]trackRow{}, now: s.deps.Clock.Now()}
	var people []int64
	for i := range rows {
		if !rows[i].EndedOn.IsZero() {
			continue
		}
		person := personKey(rows[i].PersonID)
		f.tracks[person] = rows[i]
		people = append(people, person)
	}
	slices.Sort(people)

	picked := home.GoalPicked{}
	if len(src.Picked) > 0 {
		if err := json.Unmarshal(src.Picked, &picked); err != nil {
			return readCounts{}, fmt.Errorf("what was picked cannot be read: %w", err)
		}
	}
	from, to, err := s.readWindow(ctx, local.Today, src, offer, picked)
	if err != nil {
		return readCounts{}, err
	}

	answer, err := askInParts(ctx, offer, home.GoalAsk{Picked: picked, People: people}, from, to)
	if err != nil {
		return readCounts{}, err
	}

	var counts readCounts
	if err := f.write(ctx, tx, answer.Readings, from, to, &counts); err != nil {
		return readCounts{}, err
	}
	state, detail := src.State, src.StateDetail
	if answer.Parts > 0 {
		state, detail = answer.State.State, truncate(answer.State.Detail, 200)
	}
	if err := sourceSetState(ctx, tx, src.ID, state, detail, f.now, f.now); err != nil {
		return readCounts{}, err
	}
	return counts, nil
}

// readWindow is the days a read asks for: from the later of where the source
// starts and the earliest the offer can answer, to the earlier of today and
// the day the source ended. from is after to when there is nothing to ask.
func (s *Service) readWindow(ctx context.Context, today dates.Date, src sourceRow, offer home.GoalOffer, picked home.GoalPicked) (from, to dates.Date, err error) {
	from, to = src.ReadsFrom, today
	if offer.Since != nil {
		since, err := offer.Since(ctx, picked)
		if err != nil {
			return from, to, fmt.Errorf("since: %w", err)
		}
		if since.After(from) {
			from = since
		}
	}
	if !src.EndedOn.IsZero() && src.EndedOn.Before(to) {
		to = src.EndedOn
	}
	return from, to, nil
}

func truncate(s string, runes int) string {
	if utf8.RuneCountInString(s) <= runes {
		return s
	}
	return string([]rune(s)[:runes])
}

// answered is everything a source said over a whole window.
type answered struct {
	Readings []home.GoalReading
	// State is the worst state of the parts, with that part's detail.
	State home.GoalSourceState
	// Parts is how many asks were made.
	Parts int
}

// stateRank orders the three states, worst last.
var stateRank = map[string]int{home.GoalSourceOK: 0, home.GoalSourcePartial: 1, home.GoalSourceMissing: 2}

// askInParts asks for from to to in asks of at most home.GoalAskMaxDays,
// oldest first, and checks every answer. Anything wrong refuses the lot.
func askInParts(ctx context.Context, offer home.GoalOffer, ask home.GoalAsk, from, to dates.Date) (answered, error) {
	out := answered{State: home.GoalSourceState{State: home.GoalSourceOK}}
	seen := map[feedKey]bool{}
	for start := from; !start.After(to); start = start.AddDays(home.GoalAskMaxDays) {
		part := ask
		part.From, part.To = start, start.AddDays(home.GoalAskMaxDays-1)
		if part.To.After(to) {
			part.To = to
		}
		got, err := offer.Read(ctx, part)
		if err != nil {
			return answered{}, fmt.Errorf("read %s to %s: %w", part.From, part.To, err)
		}
		if err := checkAnswer(offer, part, got, seen); err != nil {
			return answered{}, err
		}
		out.Parts++
		out.Readings = append(out.Readings, got.Readings...)
		if stateRank[got.State.State] > stateRank[out.State.State] {
			out.State = got.State
		}
	}
	return out, nil
}

// checkAnswer refuses an answer that breaks the read contract. It names the
// day and never a value.
func checkAnswer(offer home.GoalOffer, ask home.GoalAsk, got home.GoalAnswer, seen map[feedKey]bool) error {
	if len(got.Readings) > home.GoalAnswerMax {
		return fmt.Errorf("the answer for %s to %s holds %d readings, more than %d", ask.From, ask.To, len(got.Readings), home.GoalAnswerMax)
	}
	if _, known := stateRank[got.State.State]; !known {
		return fmt.Errorf("the answer for %s to %s has a state that is not ok, partial or missing", ask.From, ask.To)
	}
	type dayOf struct {
		on     dates.Date
		person int64
	}
	days := map[dayOf]bool{}
	for i := range got.Readings {
		r := &got.Readings[i]
		switch {
		case !r.On.Between(ask.From, ask.To):
			return fmt.Errorf("a reading is on %s, outside %s to %s", r.On, ask.From, ask.To)
		case !slices.Contains(ask.People, r.PersonID):
			return fmt.Errorf("a reading on %s is for a person who was not asked for", r.On)
		case r.Ref == "":
			return fmt.Errorf("a reading on %s has no ref", r.On)
		case utf8.RuneCountInString(r.Ref) > home.GoalRefMax:
			return fmt.Errorf("a ref on %s is longer than %d characters", r.On, home.GoalRefMax)
		case seen[feedKey{r.PersonID, r.Ref}]:
			return fmt.Errorf("a ref on %s is in the answer twice", r.On)
		}
		seen[feedKey{r.PersonID, r.Ref}] = true
		if offer.Shape == home.GoalShapeLevel {
			day := dayOf{r.On, r.PersonID}
			if days[day] {
				return fmt.Errorf("a level has two readings on %s for one person", r.On)
			}
			days[day] = true
		}
	}
	return nil
}

// write copies the readings into the entries: new ones inserted, changed
// ones updated, and those the module stopped reporting voided.
func (f *feed) write(ctx context.Context, tx store.Tx, readings []home.GoalReading, from, to dates.Date, counts *readCounts) error {
	live, err := entriesLiveOfSource(ctx, tx, f.src.ID, dates.New(1, 1, 1), dates.New(9999, 12, 31))
	if err != nil {
		return err
	}
	have := map[feedKey]entryRow{}
	for i := range live {
		have[feedKey{live[i].TrackID, live[i].SourceRef}] = live[i]
	}

	slices.SortStableFunc(readings, func(a, b home.GoalReading) int {
		return cmp.Or(a.On.Compare(b.On), cmp.Compare(a.Ref, b.Ref), cmp.Compare(a.PersonID, b.PersonID))
	})
	reported := map[feedKey]bool{}
	for i := range readings {
		r := &readings[i]
		track, ok := f.tracks[r.PersonID]
		if !ok {
			counts.Skipped++
			continue
		}
		key := feedKey{track.ID, r.Ref}
		reported[key] = true
		want := entryRow{
			GoalID: f.goal.ID, TrackID: track.ID, OnDate: r.On, ValueMilli: f.valueOf(r),
			PersonID: track.PersonID, SourceID: &f.src.ID, SourceRef: r.Ref,
		}
		detail, err := json.Marshal(cmpDetail(r.Detail))
		if err != nil {
			return err
		}
		want.Detail = detail

		cur, exists := have[key]
		switch {
		case !exists:
			if err := f.insert(ctx, tx, want, counts); err != nil {
				return err
			}
		case cur.OnDate == want.OnDate && cur.ValueMilli == want.ValueMilli && sameDetail(cur.Detail, r.Detail):
		default:
			want.ID = cur.ID
			if _, err := entryUpdateFed(ctx, tx, want, f.now); err != nil {
				return err
			}
			counts.Changed++
		}
	}

	// What the module no longer reports, from `from` on. Older entries are
	// the goal's own, and an entry on a track that was put away is history.
	liveTracks := map[int64]bool{}
	for person := range f.tracks {
		liveTracks[f.tracks[person].ID] = true
	}
	for i := range live {
		e := &live[i]
		key := feedKey{e.TrackID, e.SourceRef}
		if reported[key] || !liveTracks[e.TrackID] || !e.OnDate.Between(from, to) {
			continue
		}
		if err := entryVoidFed(ctx, tx, e.ID, f.now); err != nil {
			return err
		}
		counts.Voided++
		hand, err := entryRestoreSuperseded(ctx, tx, e.ID, f.now)
		switch {
		case errors.Is(err, store.ErrNotFound):
		case err != nil:
			return err
		default:
			if _, err := createEntryEdit(ctx, tx, entryEditRow{EntryID: hand.ID, Action: "restore"}, f.now); err != nil {
				return err
			}
			counts.Restored++
		}
	}
	return nil
}

// valueOf is what a reading is stored as: a tick for a goal that counts
// days, whatever the reading said.
func (f *feed) valueOf(r *home.GoalReading) quantity.Quantity {
	if f.goal.Counting == home.GoalCountDays {
		return quantity.Whole(1)
	}
	return r.Value
}

// cmpDetail is a reading's detail as a map that always marshals to an object.
func cmpDetail(d map[string]string) map[string]string {
	if d == nil {
		return map[string]string{}
	}
	return d
}

// sameDetail says whether a stored detail holds what the reading's does.
func sameDetail(stored json.RawMessage, d map[string]string) bool {
	var have map[string]string
	if len(stored) > 0 {
		if err := json.Unmarshal(stored, &have); err != nil {
			return false
		}
	}
	return maps.Equal(have, d)
}

// insert writes a new fed entry and, where hand entries count beside the
// module's, lets it take the place of one.
func (f *feed) insert(ctx context.Context, tx store.Tx, want entryRow, counts *readCounts) error {
	fed, err := entryInsertFed(ctx, tx, want, f.now)
	if err != nil {
		return err
	}
	counts.Written++
	if f.offer.Hand != home.GoalHandBeside {
		return nil
	}
	hands, err := entriesLiveHandOn(ctx, tx, fed.TrackID, fed.OnDate)
	if err != nil {
		return err
	}
	pick := f.closest(hands, fed.ValueMilli)
	if pick == nil {
		return nil
	}
	if _, err := entrySupersede(ctx, tx, pick.ID, fed.ID, f.now); err != nil {
		return err
	}
	if _, err := createEntryEdit(ctx, tx, entryEditRow{EntryID: pick.ID, Action: "supersede"}, f.now); err != nil {
		return err
	}
	counts.Superseded++
	return nil
}

// closest is the hand entry a fed value takes the place of, or nil. hands
// are earliest written first, and a tie keeps the earlier.
func (f *feed) closest(hands []entryRow, fed quantity.Quantity) *entryRow {
	if len(hands) == 0 {
		return nil
	}
	if f.goal.Counting == home.GoalCountDays {
		return &hands[0]
	}
	within := f.within(fed)
	var best *entryRow
	var bestGap quantity.Quantity
	for i := range hands {
		gap := hands[i].ValueMilli - fed
		if gap < 0 {
			gap = -gap
		}
		if gap > within || (best != nil && gap >= bestGap) {
			continue
		}
		best, bestGap = &hands[i], gap
	}
	return best
}

// within is how far a hand value may be from a fed one and still be the same
// thing: the larger of the offer's Within and its Percent of the fed value;
// with neither, the larger of one step and ten percent.
func (f *feed) within(fed quantity.Quantity) quantity.Quantity {
	if fed < 0 {
		fed = -fed
	}
	m := f.offer.Match
	if m.Within == 0 && m.Percent == 0 {
		return max(f.goal.StepMilli, quantity.MulDiv(fed, 10, 100))
	}
	return max(m.Within, quantity.MulDiv(fed, int64(m.Percent), 100))
}

// possibleDuplicates flags each live hand entry that has a live fed entry on
// the same track and day. It is worked out when entries are read and never
// stored.
func possibleDuplicates(entries []entryRow) map[int64]bool {
	type slot struct {
		track int64
		day   dates.Date
	}
	fed := map[slot]bool{}
	for i := range entries {
		if e := &entries[i]; e.Origin == "source" && e.VoidedAt == nil {
			fed[slot{e.TrackID, e.OnDate}] = true
		}
	}
	out := map[int64]bool{}
	for i := range entries {
		if e := &entries[i]; e.Origin != "source" && e.VoidedAt == nil && fed[slot{e.TrackID, e.OnDate}] {
			out[e.ID] = true
		}
	}
	return out
}
