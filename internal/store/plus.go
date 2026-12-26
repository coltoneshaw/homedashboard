package store

import "context"

// PlusAction is one entry of the household's plus button: an action a
// screen knows by its id, and whether it is offered.
type PlusAction struct {
	ID   string
	IsOn bool
}

func scanPlusAction(row Row) (PlusAction, error) {
	var a PlusAction
	err := row.Scan(&a.ID, &a.IsOn)
	return a, err
}

// PlusActions returns the plus button's list in the household's order. It is
// empty until a parent sets one.
func (db *DB) PlusActions(ctx context.Context) ([]PlusAction, error) {
	return QueryAll(ctx, db, "list plus actions", scanPlusAction,
		`SELECT action_id, is_on FROM plus_actions ORDER BY position`)
}

// PlusActionsSet replaces the whole list, in the order given. The lock makes
// two replaces at once take turns, so the later list is kept whole.
func (db *DB) PlusActionsSet(ctx context.Context, actions []PlusAction) error {
	return db.InTx(ctx, func(tx Tx) error {
		if err := Exec(ctx, tx, "lock plus actions", `SELECT pg_advisory_xact_lock(hashtext('plus-actions'))`); err != nil {
			return err
		}
		if err := Exec(ctx, tx, "clear plus actions", `DELETE FROM plus_actions`); err != nil {
			return err
		}
		for position, a := range actions {
			if err := Exec(ctx, tx, "keep plus action",
				`INSERT INTO plus_actions (action_id, position, is_on) VALUES ($1, $2, $3)`, a.ID, position, a.IsOn); err != nil {
				return err
			}
		}
		return nil
	})
}
