package store

import (
	"context"
	"time"
)

// MadeBoard is a board a parent made.
type MadeBoard struct {
	Key    string
	Name   string
	MadeBy int64 // 0 when nobody is recorded
	MadeAt time.Time
}

func scanMadeBoard(row Row) (MadeBoard, error) {
	var b MadeBoard
	var by *int64
	if err := row.Scan(&b.Key, &b.Name, &by, &b.MadeAt); err != nil {
		return MadeBoard{}, err
	}
	if by != nil {
		b.MadeBy = *by
	}
	return b, nil
}

const madeBoardCols = `key, name, made_by_id, made_at`

// MadeBoardsList returns every made board in the order they were made.
func (db *DB) MadeBoardsList(ctx context.Context) ([]MadeBoard, error) {
	return QueryAll(ctx, db, "list made boards", scanMadeBoard,
		`SELECT `+madeBoardCols+` FROM made_boards ORDER BY id`)
}

// MadeBoardGet returns one made board, or ErrNotFound.
func (db *DB) MadeBoardGet(ctx context.Context, key string) (MadeBoard, error) {
	return QueryOne(ctx, db, "get made board", scanMadeBoard,
		`SELECT `+madeBoardCols+` FROM made_boards WHERE key = $1`, key)
}

// MadeBoardCreate keeps a new made board. ErrConflict when the key is taken.
// madeBy 0 records nobody. When everyone is true the everyone rule is written
// in the same transaction, through VisibilityPut's own statements.
func (db *DB) MadeBoardCreate(ctx context.Context, key, name string, madeBy int64, thing string, everyone bool) (MadeBoard, error) {
	var by *int64
	if madeBy > 0 {
		by = &madeBy
	}
	var out MadeBoard
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		out, err = QueryOne(ctx, tx, "create made board", scanMadeBoard, `
			INSERT INTO made_boards (key, name, made_by_id, made_at) VALUES ($1, $2, $3, $4)
			RETURNING `+madeBoardCols, key, name, by, db.Now())
		if err != nil || !everyone {
			return err
		}
		return putRule(ctx, tx, db.Now(), VisibilityRule{Thing: thing, Audience: AudienceEveryone})
	})
	return out, err
}

// MadeBoardRename changes a made board's name. ErrNotFound when there is none.
func (db *DB) MadeBoardRename(ctx context.Context, key, name string) (MadeBoard, error) {
	return QueryOne(ctx, db, "rename made board", scanMadeBoard,
		`UPDATE made_boards SET name = $2 WHERE key = $1 RETURNING `+madeBoardCols, key, name)
}

// MadeBoardDelete removes a made board, its arrangement and its tiles, and
// the rule that said who sees it (thing). What the tiles showed is not
// touched. ErrNotFound when there is no such board.
func (db *DB) MadeBoardDelete(ctx context.Context, key, thing string) error {
	return db.InTx(ctx, func(tx Tx) error {
		if err := ExecOne(ctx, tx, "delete made board", `DELETE FROM made_boards WHERE key = $1`, key); err != nil {
			return err
		}
		if err := Exec(ctx, tx, "delete made board arrangement", `DELETE FROM boards WHERE key = $1`, key); err != nil {
			return err
		}
		return dropRule(ctx, tx, thing)
	})
}
