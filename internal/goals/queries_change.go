package goals

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The one write step P5.5 needs that queries.go has not: a person's note on a
// goal. Their part (owner or support) never changes in place.

// setGoalPersonNote changes the line about a person's part on a goal.
// store.ErrNotFound when they are not on it.
func setGoalPersonNote(ctx context.Context, q store.Querier, goalID, personID int64, note string, at time.Time) (goalPersonRow, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("set note of person %d on goal %d", personID, goalID), scanGoalPerson, `
		UPDATE goal_people SET note = $3, updated_at = $4
		WHERE goal_id = $1 AND person_id = $2
		RETURNING `+goalPersonColumns, goalID, personID, note, at)
}
