package chores

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// pastWeeks is how many weeks before this one a person card shows.
const pastWeeks = 4

// race is the stars of the weeks around one, for the people the reader may
// see. A person the reader may not see is in none of it: not in a place, a
// total or a winner, so what is sent says nothing of their stars.
type race struct {
	monday  dates.Date
	visible map[int64]bool
	// stars[i][person] is the stars earned in the week i weeks before
	// monday's, for i from 0 (this week) to pastWeeks.
	stars []map[int64]int
	kept  bool
	// places says whether the reader may be told who is ahead: a parent,
	// signed in anywhere, may. A kid, the screen with nobody signed in and a
	// token without the admin scope are sent stars and no place, no change on
	// last week, no one just ahead and no winner (the owner's word, 24 Dec).
	showPlaces bool
}

// race reads the stars of this week and the four before it.
func (s *Service) race(ctx context.Context, monday dates.Date, family []store.Person) (*race, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	r := &race{monday: monday, visible: map[int64]bool{}, stars: make([]map[int64]int, pastWeeks+1)}
	for i := range r.stars {
		r.stars[i] = map[int64]int{}
	}
	for i := range family {
		id := family[i].ID
		r.visible[id] = sight.Can(true, personRaceThing(id), raceThing)
	}
	r.kept = sight.Kept()
	r.showPlaces = sight.Parent()
	done, err := listDone(ctx, s.deps.DB, monday.AddDays(-7*pastWeeks), monday.AddDays(6))
	if err != nil {
		return nil, fmt.Errorf("chores: %w", err)
	}
	for i := range done {
		d := &done[i]
		if !r.visible[d.PersonID] {
			continue
		}
		if w := monday.Sub(d.TickedOn.Monday()) / 7; w >= 0 && w <= pastWeeks {
			r.stars[w][d.PersonID] += d.Stars
		}
	}
	return r, nil
}

// places ranks people by one week's stars: 1 for the most, and equal stars
// share a place. Nobody has a place in a week with no stars.
func (r *race) places(week int, ids []int64) map[int64]int {
	out := map[int64]int{}
	best := 0
	for _, id := range ids {
		best = max(best, r.stars[week][id])
	}
	if best == 0 {
		return out
	}
	for _, id := range ids {
		place := 1
		for _, other := range ids {
			if r.stars[week][other] > r.stars[week][id] {
				place++
			}
		}
		out[id] = place
	}
	return out
}

// behindNext is the nearest person above id this week: the least stars that
// are still more than id's own, and the first of them in family order when
// several have that many. Nil for first place, for a tie at the top and when
// nobody has earned a star. ids holds only people the reader may see, so a
// hidden person is never named.
func (r *race) behindNext(id int64, ids []int64) *wire.ChoreAhead {
	mine := r.stars[0][id]
	var above *wire.ChoreAhead
	for _, other := range ids {
		n := r.stars[0][other]
		if n > mine && (above == nil || n < mine+above.Stars) {
			above = &wire.ChoreAhead{PersonID: other, Stars: n - mine}
		}
	}
	return above
}

func (r *race) total(week int) int {
	n := 0
	for _, v := range r.stars[week] {
		n += v
	}
	return n
}

// apply puts the race into a board: each person who may be seen gets their
// stars and places, and the family its totals and last week's winner.
func (r *race) apply(b *wire.ChoresBoard) {
	b.Family.StarsThisWeek, b.Family.StarsLastWeek = r.total(0), r.total(1)
	var ids []int64
	for i := range b.People {
		if r.visible[b.People[i].PersonID] {
			ids = append(ids, b.People[i].PersonID)
		}
	}
	placesOf := make([]map[int64]int, pastWeeks+1)
	for w := range placesOf {
		placesOf[w] = r.places(w, ids)
	}
	for i := range b.People {
		p := &b.People[i]
		if !r.visible[p.PersonID] {
			continue
		}
		this, last := r.stars[0][p.PersonID], r.stars[1][p.PersonID]
		p.StarsThisWeek, p.StarsLastWeek = &this, &last
		if r.showPlaces {
			change := this - last
			p.StarsChange = &change
			p.BehindNext = r.behindNext(p.PersonID, ids)
			if place, ok := placesOf[0][p.PersonID]; ok {
				p.Place = &place
			}
			if place, ok := placesOf[1][p.PersonID]; ok {
				p.PlaceLastWeek = &place
			}
		}
		for w := pastWeeks; w >= 1; w-- {
			week := wire.ChoreWeek{WeekStart: r.monday.AddDays(-7 * w).String(), Stars: r.stars[w][p.PersonID]}
			if r.showPlaces {
				place := placesOf[w][p.PersonID]
				week.Place = &place
			}
			p.Weeks = append(p.Weeks, week)
		}
	}
	if !r.showPlaces {
		return
	}
	// A winner is one person alone in first place.
	var winner []int64
	for id, place := range placesOf[1] {
		if place == 1 {
			winner = append(winner, id)
		}
	}
	if len(winner) == 1 {
		b.Family.LastWeekWinner = &wire.ChoreWinner{PersonID: winner[0], Stars: r.stars[1][winner[0]]}
	}
}
