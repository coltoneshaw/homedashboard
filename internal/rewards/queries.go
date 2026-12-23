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

// getReward returns an active reward. ErrNotFound when there is none.
func getReward(ctx context.Context, q store.Querier, id int64) (reward, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get reward %d", id), scanReward, `
		SELECT `+rewardColumns+` FROM rewards
		WHERE id = $1 AND archived_at IS NULL`, id)
}

// listWheel returns the active rewards the spin can give, in order.
func listWheel(ctx context.Context, q store.Querier) ([]reward, error) {
	return store.QueryAll(ctx, q, "list wheel", scanReward, `
		SELECT `+rewardColumns+` FROM rewards
		WHERE archived_at IS NULL AND is_on_wheel
		ORDER BY sort_order, id`)
}

// redemption is one row of reward_redemptions with its reward's title.
type redemption struct {
	ID            int64
	Kind          string
	RewardID      int64
	Title         string
	PersonID      *int64
	Cost          int
	StarEntryID   int64
	RefundEntryID *int64
	CreatedAt     time.Time
	// BareDeviceID is the screen it was bought on with nobody signed in.
	BareDeviceID *int64
	// DoneByID is the parent who chose for PersonID, nil when they chose
	// for themselves.
	DoneByID *int64
}

const redemptionSelect = `
	SELECT d.id, d.kind, d.reward_id, r.title, d.person_id, d.cost, d.star_entry_id, d.refund_entry_id, d.created_at, d.bare_device_id, d.done_by_id
	FROM reward_redemptions d JOIN rewards r ON r.id = d.reward_id`

func scanRedemption(row store.Row) (redemption, error) {
	var d redemption
	err := row.Scan(&d.ID, &d.Kind, &d.RewardID, &d.Title, &d.PersonID, &d.Cost, &d.StarEntryID, &d.RefundEntryID, &d.CreatedAt, &d.BareDeviceID, &d.DoneByID)
	return d, err
}

// nextRedemptionID reserves the id a redemption will have, so the ledger
// entry that pays for it can name it before the redemption row exists.
func nextRedemptionID(ctx context.Context, q store.Querier) (int64, error) {
	return store.QueryOne(ctx, q, "reserve redemption id", store.Value[int64],
		`SELECT nextval(pg_get_serial_sequence('reward_redemptions', 'id'))`)
}

// insertRedemption writes a redemption under an id from nextRedemptionID.
func insertRedemption(ctx context.Context, q store.Querier, d redemption) (redemption, error) {
	err := store.Exec(ctx, q, "insert redemption", `
		INSERT INTO reward_redemptions (id, kind, reward_id, person_id, cost, star_entry_id, created_at, bare_device_id, done_by_id)
		OVERRIDING SYSTEM VALUE
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		d.ID, d.Kind, d.RewardID, d.PersonID, d.Cost, d.StarEntryID, d.CreatedAt, d.BareDeviceID, d.DoneByID)
	if err != nil {
		return redemption{}, err
	}
	return getRedemption(ctx, q, d.ID)
}

// getRedemption returns one redemption. ErrNotFound when there is none.
func getRedemption(ctx context.Context, q store.Querier, id int64) (redemption, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get redemption %d", id), scanRedemption,
		redemptionSelect+` WHERE d.id = $1`, id)
}

// lockRedemption returns a redemption and holds its row until the
// transaction ends, so two refunds of it take turns.
func lockRedemption(ctx context.Context, q store.Querier, id int64) (redemption, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("lock redemption %d", id), scanRedemption,
		redemptionSelect+` WHERE d.id = $1 FOR UPDATE OF d`, id)
}

// markRefunded records the entry that gave a redemption back. ErrNotFound
// when it was already given back.
func markRefunded(ctx context.Context, q store.Querier, id, entryID int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("refund redemption %d", id), `
		UPDATE reward_redemptions SET refund_entry_id = $2
		WHERE id = $1 AND refund_entry_id IS NULL`, id, entryID)
}

// listRedemptions returns the newest redemptions, newest first.
func listRedemptions(ctx context.Context, q store.Querier, limit int) ([]redemption, error) {
	return store.QueryAll(ctx, q, "list redemptions", scanRedemption,
		redemptionSelect+` ORDER BY d.created_at DESC, d.id DESC LIMIT $1`, limit)
}

// got is the last time a reward was chosen and not given back.
type got struct {
	RewardID int64
	At       time.Time
	PersonID *int64
}

// lastGot returns, for each reward that has been chosen and kept, when.
func lastGot(ctx context.Context, q store.Querier) ([]got, error) {
	return store.QueryAll(ctx, q, "last got", func(row store.Row) (got, error) {
		var g got
		err := row.Scan(&g.RewardID, &g.At, &g.PersonID)
		return g, err
	}, `
		SELECT DISTINCT ON (reward_id) reward_id, created_at, person_id
		FROM reward_redemptions
		WHERE refund_entry_id IS NULL
		ORDER BY reward_id, created_at DESC, id DESC`)
}

// lastSpin returns the newest spin that was not given back, or nil.
func lastSpin(ctx context.Context, q store.Querier) (*got, error) {
	rows, err := store.QueryAll(ctx, q, "last spin", func(row store.Row) (got, error) {
		var g got
		err := row.Scan(&g.RewardID, &g.At, &g.PersonID)
		return g, err
	}, `
		SELECT reward_id, created_at, person_id
		FROM reward_redemptions
		WHERE kind = 'spin' AND refund_entry_id IS NULL
		ORDER BY created_at DESC, id DESC LIMIT 1`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
