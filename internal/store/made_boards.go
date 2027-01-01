package store

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MadeBoard is a board a parent made.
type MadeBoard struct {
	Key    string
	Name   string
	MadeBy int64 // 0 when nobody is recorded
	MadeAt time.Time
	// ArchivedAt is when it was put away: gone from the list of made boards
	// and arranged by nobody, still read by its key. Nil while it is out.
	ArchivedAt *time.Time
	// Module is the module that holds it, "" for a board a parent made on
	// the made-board routes, which neither rename nor remove a held one.
	Module string
	// Under is the module's thing a held board sits under ("projects.7"),
	// "" for none: who sees the board is who sees that thing, and the board
	// has no rule of its own.
	Under string
}

func scanMadeBoard(row Row) (MadeBoard, error) {
	var b MadeBoard
	var by *int64
	var module, under *string
	if err := row.Scan(&b.Key, &b.Name, &by, &b.MadeAt, &b.ArchivedAt, &module, &under); err != nil {
		return MadeBoard{}, err
	}
	if by != nil {
		b.MadeBy = *by
	}
	if module != nil {
		b.Module = *module
	}
	if under != nil {
		b.Under = *under
	}
	return b, nil
}

const madeBoardCols = `key, name, made_by_id, made_at, archived_at, module, under_thing`

// MadeBoardsList returns every made board in the order they were made, put
// away ones included (MadeBoard.ArchivedAt).
func (db *DB) MadeBoardsList(ctx context.Context) ([]MadeBoard, error) {
	return QueryAll(ctx, db, "list made boards", scanMadeBoard,
		`SELECT `+madeBoardCols+` FROM made_boards ORDER BY id`)
}

// MadeBoardGet returns one made board, or ErrNotFound.
func (db *DB) MadeBoardGet(ctx context.Context, key string) (MadeBoard, error) {
	return QueryOne(ctx, db, "get made board", scanMadeBoard,
		`SELECT `+madeBoardCols+` FROM made_boards WHERE key = $1`, key)
}

// MadeBoardGetTx is MadeBoardGet inside tx.
func MadeBoardGetTx(ctx context.Context, tx Tx, key string) (MadeBoard, error) {
	return QueryOne(ctx, tx, "get made board", scanMadeBoard,
		`SELECT `+madeBoardCols+` FROM made_boards WHERE key = $1`, key)
}

// madeBoardNameLock serializes every write of a made board's name, so two
// makers of the same name cannot both pass the check. The unique index on
// the lowercased name is the backstop.
func madeBoardNameLock(ctx context.Context, tx Tx) error {
	return Exec(ctx, tx, "lock made board names", `SELECT pg_advisory_xact_lock(hashtext('made-board-name'))`)
}

// madeBoardNameTaken says whether another made board than key has a name
// that is name apart from its case.
func madeBoardNameTaken(ctx context.Context, tx Tx, key, name string) (bool, error) {
	return QueryOne(ctx, tx, "check made board name", func(row Row) (bool, error) {
		var taken bool
		err := row.Scan(&taken)
		return taken, err
	}, `SELECT EXISTS (SELECT 1 FROM made_boards WHERE key <> $1 AND lower(name) = lower($2))`, key, name)
}

// MadeBoardCreate keeps a new made board. ErrNameTaken when another made
// board has the name, whatever its case, and ErrConflict when the key is taken.
// madeBy 0 records nobody. When everyone is true the everyone rule is written
// in the same transaction, through VisibilityPut's own statements.
func (db *DB) MadeBoardCreate(ctx context.Context, key, name string, madeBy int64, thing string, everyone bool) (MadeBoard, error) {
	var by *int64
	if madeBy > 0 {
		by = &madeBy
	}
	var out MadeBoard
	err := db.InTx(ctx, func(tx Tx) error {
		if err := madeBoardNameLock(ctx, tx); err != nil {
			return err
		}
		if taken, err := madeBoardNameTaken(ctx, tx, key, name); err != nil || taken {
			return cmp.Or(err, fmt.Errorf("store: create made board: %w", ErrNameTaken))
		}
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

// HeldBoard is a made board a module makes for one of its own things.
type HeldBoard struct {
	// Module holds it.
	Module string
	// KeyBase is the key it would like; "-2", "-3" ... follow when it is
	// taken. It must leave room for them under the key's 64 characters.
	KeyBase string
	// Name is the name it would like, at most 40 characters; " 2", " 3" ...
	// follow, the name cut to fit, when another made board has it.
	Name   string
	MadeBy int64 // 0 records nobody
	// Thing is the board's visibility thing ("board.<key>" for the key it
	// gets), and Everyone writes the everyone rule on it.
	Thing    func(key string) string
	Everyone bool
	// Under is the module's thing it sits under, "" for none. With one, no
	// rule is written, Everyone or not: the thing's chain decides.
	Under string
}

// MadeBoardCreateHeldTx keeps a new held board inside a transaction the
// caller holds, picking a free key and name under the name lock rather than
// failing on a taken one: a unique violation would end the caller's
// transaction.
func MadeBoardCreateHeldTx(ctx context.Context, tx Tx, h *HeldBoard) (MadeBoard, error) {
	if err := madeBoardNameLock(ctx, tx); err != nil {
		return MadeBoard{}, err
	}
	key, err := freeMadeBoard(ctx, tx, h.KeyBase, "-", 64, `SELECT EXISTS (SELECT 1 FROM made_boards WHERE key = $1)`)
	if err != nil {
		return MadeBoard{}, err
	}
	name, err := freeMadeBoard(ctx, tx, h.Name, " ", 40, `SELECT EXISTS (SELECT 1 FROM made_boards WHERE lower(name) = lower($1))`)
	if err != nil {
		return MadeBoard{}, err
	}
	out, err := QueryOne(ctx, tx, "create held board", scanMadeBoard, `
		INSERT INTO made_boards (key, name, made_by_id, made_at, module, under_thing) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		RETURNING `+madeBoardCols, key, name, orNull(h.MadeBy), tx.Now(), h.Module, h.Under)
	if err != nil || !h.Everyone || h.Under != "" {
		return out, err
	}
	return out, putRule(ctx, tx, tx.Now(), VisibilityRule{Thing: h.Thing(key), Audience: AudienceEveryone})
}

// freeMadeBoard is base, or base with sep and the first number from 2 that
// taken says is free, base cut so the whole stays within most characters.
func freeMadeBoard(ctx context.Context, tx Tx, base, sep string, most int, taken string, args ...any) (string, error) {
	for n := 1; n < 1000; n++ {
		try := base
		if n > 1 {
			suffix := sep + strconv.Itoa(n)
			r := []rune(base)
			if len(r)+len([]rune(suffix)) > most {
				r = r[:most-len([]rune(suffix))]
			}
			try = strings.TrimRight(string(r), " -") + suffix
		}
		used, err := QueryOne(ctx, tx, "check made board", func(row Row) (bool, error) {
			var b bool
			err := row.Scan(&b)
			return b, err
		}, taken, append([]any{try}, args...)...)
		if err != nil {
			return "", err
		}
		if !used {
			return try, nil
		}
	}
	return "", fmt.Errorf("store: create held board %q: %w", base, ErrConflict)
}

// MadeBoardRenameHeldTx renames a board module holds inside a transaction
// the caller holds, under the name lock, to name or, when another board has
// it, name with the first free number from 2, as a new held board is named.
// ErrNotFound when module holds no board of that key.
func MadeBoardRenameHeldTx(ctx context.Context, tx Tx, module, key, name string) (MadeBoard, error) {
	if err := madeBoardNameLock(ctx, tx); err != nil {
		return MadeBoard{}, err
	}
	free, err := freeMadeBoard(ctx, tx, name, " ", 40,
		`SELECT EXISTS (SELECT 1 FROM made_boards WHERE lower(name) = lower($1) AND key <> $2)`, key)
	if err != nil {
		return MadeBoard{}, err
	}
	return QueryOne(ctx, tx, "rename held board", scanMadeBoard,
		`UPDATE made_boards SET name = $3 WHERE key = $1 AND module = $2 RETURNING `+madeBoardCols, key, module, free)
}

// MadeBoardArchiveTx puts away or brings back (at nil) a board module holds.
// Putting away one already away keeps its time. ErrNotFound when module
// holds no board of that key.
func MadeBoardArchiveTx(ctx context.Context, tx Tx, module, key string, at *time.Time) error {
	return ExecOne(ctx, tx, "archive held board", `
		UPDATE made_boards SET archived_at = CASE WHEN $3::timestamptz IS NULL THEN NULL ELSE COALESCE(archived_at, $3) END
		WHERE key = $1 AND module = $2`, key, module, at)
}

// MadeBoardRename changes a made board's name. ErrNotFound when there is
// none, and ErrNameTaken when another made board has the name, whatever its
// case; its own name, in any case, is allowed.
func (db *DB) MadeBoardRename(ctx context.Context, key, name string) (MadeBoard, error) {
	var out MadeBoard
	err := db.InTx(ctx, func(tx Tx) error {
		if err := madeBoardNameLock(ctx, tx); err != nil {
			return err
		}
		if taken, err := madeBoardNameTaken(ctx, tx, key, name); err != nil || taken {
			return cmp.Or(err, fmt.Errorf("store: rename made board: %w", ErrNameTaken))
		}
		var err error
		out, err = QueryOne(ctx, tx, "rename made board", scanMadeBoard,
			`UPDATE made_boards SET name = $2 WHERE key = $1 RETURNING `+madeBoardCols, key, name)
		return err
	})
	return out, err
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

// ThingFollows says whether thing is a made board ("board.<key>") or a list
// ("lists.<id>") that sits under another thing (under_thing): such a thing
// has no rule of its own, so Visibility refuses one on it.
func (db *DB) ThingFollows(ctx context.Context, thing string) (bool, error) {
	return QueryOne(ctx, db, "does the thing follow another", Value[bool],
		`SELECT EXISTS (SELECT 1 FROM made_boards WHERE 'board.' || key = $1 AND under_thing IS NOT NULL)
		     OR EXISTS (SELECT 1 FROM lists WHERE 'lists.' || id = $1 AND under_thing IS NOT NULL)`, thing)
}
