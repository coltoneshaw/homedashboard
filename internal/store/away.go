package store

import (
	"context"
	"time"
)

// Away is whether the household is away, since when and who said so.
type Away struct {
	// Since is when it was turned on, nil while the household is home.
	Since *time.Time
	// ByID and ByName are the parent who turned it on. Both are nil while
	// home, for a household sign-in linked to nobody, and once that person
	// has been removed.
	ByID   *int64
	ByName *string
}

// On reports whether the household is away.
func (a Away) On() bool { return a.Since != nil }

func scanAway(row Row) (Away, error) {
	var a Away
	err := row.Scan(&a.Since, &a.ByID, &a.ByName)
	return a, err
}

// AwayGet reads whether the household is away. Nothing keeps a copy of the
// answer, so every copy of the server says the same from the moment a change
// commits.
func (db *DB) AwayGet(ctx context.Context) (Away, error) { return awayGet(ctx, db) }

func awayGet(ctx context.Context, q Querier) (Away, error) {
	return QueryOne(ctx, q, "get away", scanAway, `
		SELECT h.away_at, h.away_by_id, p.name
		FROM household_settings h LEFT JOIN people p ON p.id = h.away_by_id
		WHERE h.id = 1`)
}

// AwayParams is one write of away mode.
type AwayParams struct {
	Away bool
	// ByID is the parent who asks, zero for one linked to nobody.
	ByID int64
	// DeviceID is the device that asks, zero for none.
	DeviceID int64
}

// AwaySet turns away mode on or off and returns it as it now is. A change
// ends every PIN session on every wall, on as well as off, so nobody is left
// signed in on one. Asking for what already holds keeps since and by as they
// were, and ends only the session on the wall that asked: the PIN typed for
// the write may just have opened it. A phone (a browser device) keeps its
// session either way.
//
// It takes the person's row, the settings row, the device rows and then
// pin_sessions: the lock order at the top of auth/pinsession.go.
func (db *DB) AwaySet(ctx context.Context, p AwayParams) (Away, error) {
	var out Away
	err := db.InTx(ctx, func(tx Tx) error {
		if p.ByID != 0 {
			// The key share away_by_id's foreign key takes anyway, taken before
			// the settings row: removing a person holds theirs first.
			if err := ExecOne(ctx, tx, "hold who turns away on or off",
				`SELECT 1 FROM people WHERE id = $1 FOR KEY SHARE`, p.ByID); err != nil {
				return err
			}
		}
		if err := ExecOne(ctx, tx, "lock settings",
			`SELECT 1 FROM household_settings WHERE id = 1 FOR UPDATE`); err != nil {
			return err
		}
		cur, err := awayGet(ctx, tx)
		if err != nil {
			return err
		}
		if cur.On() == p.Away {
			out = cur
			if p.DeviceID == 0 {
				return nil
			}
			return db.wallSessionsEndTx(ctx, tx, &p.DeviceID)
		}
		if err := db.awayWriteTx(ctx, tx, p); err != nil {
			return err
		}
		if err := db.wallSessionsEndTx(ctx, tx, nil); err != nil {
			return err
		}
		out, err = awayGet(ctx, tx)
		return err
	})
	return out, err
}

func (db *DB) awayWriteTx(ctx context.Context, tx Tx, p AwayParams) error {
	var since *time.Time
	var by *int64
	now := db.Now()
	if p.Away {
		since = &now
		if p.ByID != 0 {
			by = &p.ByID
		}
	}
	return ExecOne(ctx, tx, "set away", `
		UPDATE household_settings SET away_at = $1, away_by_id = $2, updated_at = $3 WHERE id = 1`, since, by, now)
}

// wallSessionsEndTx ends every open PIN session on every wall, or on the one
// device given when that is a wall. The device rows are locked first, in id
// order, so a sign-in in progress finishes before and is ended too.
func (db *DB) wallSessionsEndTx(ctx context.Context, tx Tx, only *int64) error {
	if err := Exec(ctx, tx, "lock the walls", `
		SELECT 1 FROM devices WHERE kind = 'wall' AND ($1::bigint IS NULL OR id = $1)
		ORDER BY id FOR UPDATE`, only); err != nil {
		return err
	}
	return Exec(ctx, tx, "end pin sessions on the walls", `
		UPDATE pin_sessions s SET ended_at = $2
		FROM devices d
		WHERE d.id = s.device_id AND d.kind = 'wall' AND ($1::bigint IS NULL OR d.id = $1) AND s.ended_at IS NULL`,
		only, db.Now())
}
