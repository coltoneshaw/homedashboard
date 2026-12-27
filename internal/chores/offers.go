package chores

import (
	"context"
	"errors"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

const (
	offerJobsDone = ID + ".jobs_done"
)

// pageThing is the Chores page: whoever may open it sees every person's
// jobs and the bank, so it is what both outputs reveal.
const pageThing = ID + ".page"

// GoalOffers are the numbers of Chores' that can become goals: the jobs a
// person ticked, counted day by day. A parent chooses who sees a goal made
// from it.
func (s *Service) GoalOffers() []home.GoalOffer {
	return []home.GoalOffer{{
		Output: home.Output{
			Key:     offerJobsDone,
			Label:   "Jobs done",
			Blurb:   "Counts the jobs a person ticks.",
			Kind:    home.OutputNumber,
			For:     []string{home.GoalForPeople},
			Reveals: revealsPage,
			Goal:    home.OutputGoalYes,
			Number: home.Number{
				Shape:    home.GoalShapeTotal,
				Counting: home.GoalCountSum,
				Unit:     home.GoalUnit{Kind: "count", Label: "jobs", Step: quantity.Whole(1)},
				Read:     s.readJobsDone,
			},
		},
		Direction: home.GoalAtLeast,
		Hand:      home.GoalHandNone,
	}}
}

// revealsPage is the Chores page, for anyone's number: the page lists every
// person's jobs and the bank to whoever may open it.
func revealsPage(context.Context, home.GoalPicked, int64) ([][]string, error) {
	return [][]string{{pageThing}}, nil
}

// readJobsDone answers one reading for each person and day with a job
// ticked, valued in jobs and named by the person and the day, which stay the
// same on every read. An undone tick is gone from the next read.
func (s *Service) readJobsDone(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, errors.New("chores: read jobs done: range too long")
	}
	rows, err := listDoneByDay(ctx, s.deps.DB, ask.People, ask.From, ask.To)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("chores: read jobs done: %w", err)
	}
	answer := home.GoalAnswer{State: home.GoalSourceState{State: home.GoalSourceOK}}
	for _, r := range rows {
		answer.Readings = append(answer.Readings, home.GoalReading{
			Ref: fmt.Sprintf("day:%s:%d", r.Day, r.PersonID), On: r.Day, Value: quantity.Whole(r.Jobs), PersonID: r.PersonID,
		})
	}
	return answer, nil
}

var _ home.GoalOfferer = (*Service)(nil)
