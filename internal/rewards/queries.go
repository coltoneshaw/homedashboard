package rewards

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// reward is one row of rewards.
type reward struct {
	ID         int64
	Title      string
	Detail     string
	Cost       int
	IsOnWheel  bool
	SortOrder  int
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

const rewardColumns = `id, title, detail, cost, is_on_wheel, sort_order, archived_at, created_at, updated_at`

func scanReward(row store.Row) (reward, error) {
	var r reward
	err := row.Scan(&r.ID, &r.Title, &r.Detail, &r.Cost, &r.IsOnWheel, &r.SortOrder, &r.ArchivedAt, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// listRewards returns the active rewards in order.
func listRewards(ctx context.Context, q store.Querier) ([]reward, error) {
	return store.QueryAll(ctx, q, "list rewards", scanReward, `
		SELECT `+rewardColumns+` FROM rewards
		WHERE archived_at IS NULL
		ORDER BY sort_order, id`)
}

// createReward adds a reward at the end of the order.
func createReward(ctx context.Context, q store.Querier, r reward, at time.Time) (reward, error) {
	return store.QueryOne(ctx, q, "create reward", scanReward, `
		INSERT INTO rewards (title, detail, cost, is_on_wheel, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4,
		        (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM rewards WHERE archived_at IS NULL), $5, $5)
		RETURNING `+rewardColumns,
		r.Title, r.Detail, r.Cost, r.IsOnWheel, at)
}

// updateReward changes an active reward. ErrNotFound when there is none.
func updateReward(ctx context.Context, q store.Querier, id int64, r reward, at time.Time) (reward, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update reward %d", id), scanReward, `
		UPDATE rewards
		SET title = $2, detail = $3, cost = $4, is_on_wheel = $5, updated_at = $6
		WHERE id = $1 AND archived_at IS NULL
		RETURNING `+rewardColumns,
		id, r.Title, r.Detail, r.Cost, r.IsOnWheel, at)
}

// archiveReward retires an active reward. ErrNotFound when there is none.
func archiveReward(ctx context.Context, q store.Querier, id int64, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("archive reward %d", id), `
		UPDATE rewards SET archived_at = $2, updated_at = $2
		WHERE id = $1 AND archived_at IS NULL`, id, at)
}

// setRewardOrder gives a reward its place in the order.
func setRewardOrder(ctx context.Context, q store.Querier, id int64, order int, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("order reward %d", id), `
		UPDATE rewards SET sort_order = $2, updated_at = $3
		WHERE id = $1 AND archived_at IS NULL`, id, order, at)
}
